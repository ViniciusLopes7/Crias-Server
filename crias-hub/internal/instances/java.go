package instances

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func fields(s Server) map[string]string {
	return map[string]string{"server-port": strconv.Itoa(s.Game), "rcon.port": strconv.Itoa(s.RCON), "query.port": strconv.Itoa(s.Query), "level-name": s.World, "server-ip": s.IP(), "enable-rcon": "false", "enable-query": "false"}
}
func props(p string) ([]string, error) {
	file, e := canonical(filepath.Join(p, "server.properties"))
	if e != nil {
		return nil, e
	}
	data, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	return strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), nil
}
func propKey(line string) string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
		return ""
	}
	if i := strings.IndexAny(line, "\t :=\f"); i >= 0 {
		return line[:i]
	}
	return line
}
func properties(p string, s Server, live bool) error {
	lines, e := props(p)
	if e != nil {
		return e
	}
	want := fields(s)
	if !live {
		delete(want, "server-ip")
		delete(want, "enable-query")
		delete(want, "enable-rcon")
	}
	vals := map[string]string{"level-name": "world", "server-port": "25565", "rcon.port": "25575", "query.port": "25565"}
	seen := map[string]bool{}
	for _, l := range lines {
		k := propKey(l)
		if strings.Contains(k, "\\") || strings.HasSuffix(l, "\\") || strings.Contains(l, "\r") {
			return errors.New("propriedade ambígua")
		}
		if _, ok := want[k]; ok {
			if seen[k] || !strings.HasPrefix(l, k+"=") {
				return fmt.Errorf("confira %s", k)
			}
			seen[k] = true
			vals[k] = strings.TrimPrefix(l, k+"=")
		}
	}
	for k, v := range want {
		if vals[k] != v {
			return fmt.Errorf("confira %s", k)
		}
	}
	return nil
}

type child struct {
	schedule *Schedule
	history  timeline
	limits   Server
	pid      int
	sample   processSample
	in       io.WriteCloser
	done     chan struct{}
	err      error
}
type Java struct {
	Store    *Store
	Ctx      context.Context
	children map[string]*child
}

func (j *Java) Active() (map[string]bool, error) {
	m := map[string]bool{}
	for k, p := range j.children {
		select {
		case <-p.done:
			delete(j.children, k)
		default:
			m[k] = true
		}
	}
	return m, nil
}
func ProbeGame(port int) error {
	l, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if e != nil {
		return e
	}
	return l.Close()
}
func (j *Java) Preflight(s Server) error {
	if e := j.Ctx.Err(); e != nil {
		return e
	}
	if _, err := os.Stat("/run/systemd/system"); err == nil {
		rows, err := Units(j.Ctx, []Server{s})
		if err != nil {
			return err
		}
		u := rows[0]
		if u.Load == "loaded" {
			return fmt.Errorf("%s já existe no host. Use s para evitar duas versões do mundo", s.Unit())
		}
		if u.Load != "not-found" && u.Active != "inactive" && u.Active != "failed" {
			return fmt.Errorf("confira %s no painel systemd antes de iniciar localmente", s.Unit())
		}
	}
	dir, e := j.Store.Path(s.ID)
	if e != nil {
		return e
	}
	if e = properties(dir, s, true); e != nil {
		return e
	}
	if e = checkEULA(dir); e != nil {
		return e
	}
	if _, e = j.Store.Entries[s.ID].localArgs(dir); e != nil {
		return e
	}
	if _, e = s.localJava(); e != nil {
		return e
	}
	voice, err := voicePort(dir, s, false)
	if err != nil {
		return err
	}
	if voice {
		occupied := false
		for _, child := range j.children {
			if child.limits.Voice == s.Voice {
				occupied = true
			}
		}
		if !occupied {
			if err = probeVoice(s.Voice); err != nil {
				return err
			}
		}
	}
	for id := range j.children {
		if j.Store.Entries[id].Server.Game == s.Game {
			return nil
		}
	}
	return s.Probe()
}
func (j *Java) Send(id, cmd string) error {
	p := j.children[id]
	if p == nil {
		return errors.New("processo ausente")
	}
	if strings.ContainsAny(cmd, "\r\n") || cmd == "" {
		return errors.New("comando inválido")
	}
	_, e := io.WriteString(p.in, cmd+"\n")
	return e
}
func (j *Java) SaveStop(s Server) error {
	p := j.children[s.ID]
	if p == nil {
		return errors.New("processo ausente")
	}
	_, _ = io.WriteString(p.in, "save-all flush\nstop\n")
	select {
	case <-p.done:
		delete(j.children, s.ID)
		return p.err
	case <-time.After(120 * time.Second):
		return errors.New("parada não confirmada")
	}
}
func (j *Java) Close() error {
	var e error
	for k := range j.children {
		e = errors.Join(e, j.SaveStop(j.Store.Entries[k].Server))
	}
	return e
}
func (j *Java) log(id string, flags int) (*os.File, error) {
	if j.Store.Entries[id] == nil {
		return nil, errors.New("ID ausente")
	}
	base, e := canonical(filepath.Join(j.Store.root, id))
	if e != nil {
		return nil, e
	}
	return os.OpenFile(filepath.Join(base, "session.log"), flags|syscall.O_NOFOLLOW, 0600)
}
func (j *Java) Logs(id string) (string, error) {
	l, e := j.log(id, os.O_RDONLY)
	if e != nil {
		return "", e
	}
	defer l.Close()
	st, e := l.Stat()
	if e != nil {
		return "", e
	}
	buf := make([]byte, min(st.Size(), 8192))
	_, e = l.ReadAt(buf, st.Size()-int64(len(buf)))
	return string(buf), e
}
func (j *Java) StartReady(s Server) error {
	resources, err := Resources()
	if err != nil {
		return err
	}
	cpu, memory := s.CPU, s.Limit
	active, err := j.Active()
	if err != nil {
		return err
	}
	for id := range active {
		other := j.Store.Entries[id].Server
		cpu += other.CPU
		memory += other.Limit
	}
	if memory > resources.GameBudgetMiB {
		return errors.New("orçamento de RAM do host excedido")
	}
	if err = resources.CheckStart(s.Limit, cpu); err != nil {
		return err
	}
	if e := j.Preflight(s); e != nil {
		return e
	}
	dir, e := j.Store.Path(s.ID)
	if e != nil {
		return e
	}
	log, e := j.log(s.ID, os.O_RDWR|os.O_APPEND|os.O_CREATE)
	if e != nil {
		return e
	}
	defer log.Close()
	offset, e := log.Seek(0, io.SeekEnd)
	if e != nil {
		return e
	}
	binary, e := s.localJava()
	if e != nil {
		return e
	}
	args, e := j.Store.Entries[s.ID].localArgs(dir)
	if e != nil {
		return e
	}
	cmd := exec.Command(binary, args...)
	s.javaEnv(cmd, binary)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.ExtraFiles = []*os.File{j.Store.lock}
	in, e := cmd.StdinPipe()
	if e != nil {
		return e
	}
	if e = cmd.Start(); e != nil {
		in.Close()
		return e
	}
	p := &child{limits: s, pid: cmd.Process.Pid, in: in, done: make(chan struct{})}
	if j.children == nil {
		j.children = map[string]*child{}
	}
	j.children[s.ID] = p
	go func() { p.err = cmd.Wait(); close(p.done) }()
	timer := time.NewTimer(5 * time.Minute)
	defer timer.Stop()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	buf := make([]byte, 65536)
	tail := ""
	ready := false
	for {
		select {
		case <-p.done:
			delete(j.children, s.ID)
			return errors.New("Java encerrou antes de iniciar, veja logs")
		case <-j.Ctx.Done():
			return errors.Join(j.Ctx.Err(), j.SaveStop(s))
		case <-timer.C:
			return errors.Join(errors.New("tempo esgotado"), j.SaveStop(s))
		case <-tick.C:
			n, _ := log.ReadAt(buf, offset)
			offset += int64(n)
			tail += string(buf[:n])
			ready = ready || strings.Contains(tail, "Done (")
			tail = tail[max(0, len(tail)-32):]
			if ready {
				c, e := net.DialTimeout("tcp4", s.Endpoint(), time.Second)
				if e == nil {
					c.Close()
					p.activatePolicy(j.Store.Entries[s.ID].Policy)
					return nil
				}
			}
		}
	}
}

func checkEULA(dir string) error {
	path, e := canonical(filepath.Join(dir, "eula.txt"))
	if e != nil {
		return e
	}
	b, e := os.ReadFile(path)
	if e == nil {
		var found bool
		for _, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "!") {
				continue
			}
			if l != "eula=true" || found {
				return errors.New("confira EULA")
			}
			found = true
		}
		if found {
			return nil
		}
	}
	return errors.New("confira EULA")
}
func CheckJar(dir string) error {
	jar, e := canonical(filepath.Join(dir, "server.jar"))
	if e != nil {
		return e
	}
	z, e := zip.OpenReader(jar)
	if e != nil {
		return e
	}
	z.Close()
	return nil
}
