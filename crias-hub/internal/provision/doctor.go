package provision

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

// Inspect just the managed paths. Never traverse worlds or backup contents.
func permissions(root string, servers []instances.Server, files []string, pending bool) ([]string, error) {
	paths := map[string]bool{".": true, catalogFile: false}
	if pending {
		paths[syncFile] = false
	}
	for _, name := range files {
		paths[name] = false
	}
	for _, s := range servers {
		paths[strings.TrimPrefix(s.Backup(), "/")] = true
	}
	for name := range paths {
		for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
			paths[dir] = true
		}
	}
	var issues []string
	for name, dir := range paths {
		if err := fleetParent(root, name); err != nil {
			return nil, err
		}
		path := filepath.Join(root, name)
		st, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("link recusado: %s", name)
		}
		want := os.FileMode(0600)
		if dir {
			want = os.ModeDir | 0700
		}
		stat := st.Sys().(*syscall.Stat_t)
		if stat.Uid != uint32(os.Getuid()) || (!dir && stat.Nlink != 1) || st.Mode() != want {
			issues = append(issues, fmt.Sprintf("%s (esperado %04o, proprietário local e sem links)", name, want.Perm()))
		}
	}
	slices.Sort(issues)
	return issues, nil
}

type Port struct {
	Instance, Role, Protocol string
	Number                   int
	Status                   string
}
type Runtime struct {
	Instance, Path     string
	Expected, Detected int
}
type Diagnostics struct {
	Runtimes []Runtime
	Report
	JavaMajor, ExpectedJava int
	Ports                   []Port
	Errors, Warnings        []string
}

func (d *Diagnostics) probe(s instances.Server) {
	for _, p := range []Port{
		{s.ID, "jogo", "TCP", s.Game, ""},
		{s.ID, "voz", "UDP", s.Voice, ""},
		{s.ID, "RCON", "TCP", s.RCON, "desativada"},
		{s.ID, "Query", "UDP", s.Query, "desativada"},
	} {
		if p.Status == "" {
			var err error
			if p.Protocol == "TCP" {
				err = instances.ProbeGame(s.Game)
			} else {
				var conn *net.UDPConn
				conn, err = net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: p.Number})
				if err == nil {
					err = conn.Close()
				}
			}
			switch {
			case err == nil:
				p.Status = "livre"
			case errors.Is(err, syscall.EADDRINUSE):
				p.Status = "ocupada"
			default:
				p.Status = "indisponível"
			}
			if err != nil {
				msg := fmt.Sprintf("%s %s %s/%d %s", s.ID, p.Role, p.Protocol, p.Number, p.Status)
				if p.Role == "voz" {
					d.Warnings = append(d.Warnings, msg)
				} else {
					d.Errors = append(d.Errors, msg)
				}
			}
		}
		d.Ports = append(d.Ports, p)
	}
}

// Doctor checks a snapshot of the registered plan. A successful bind is not
// a reservation. Java metadata is read without launching any supplied program.
func Doctor(root string, expected int) (Diagnostics, error) {
	d := Diagnostics{ExpectedJava: expected}
	r, err := Sync(root, nil, instances.Budget{}, "")
	if err != nil {
		return d, err
	}
	d.Report = r
	if r.Changed() || len(r.Conflicts) > 0 || len(r.Unsafe) > 0 {
		d.Errors = append(d.Errors, "revise os arquivos provisionados")
	}
	for i, s := range r.checked {
		path, err := s.JavaPath()
		if err != nil {
			return d, err
		}
		want := s.JavaMajor
		if want == 0 {
			want = expected
		}
		n, e := instances.JavaVersion(path)
		if i == 0 {
			d.JavaMajor = n
		} else if n != d.JavaMajor {
			d.JavaMajor = 0
		}
		d.Runtimes = append(d.Runtimes, Runtime{s.ID, path, want, n})
		if e != nil {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: Java indisponível em %s", s.ID, path))
		} else if want != 0 && want != n {
			d.Errors = append(d.Errors, fmt.Sprintf("%s: perfil requer Java %d, unidade usa Java %d", s.ID, want, n))
		}
	}
	if _, e := exec.LookPath("mrpack-install"); e != nil {
		d.Warnings = append(d.Warnings, "mrpack-install ausente no PATH (importação de modpacks)")
	}
	for _, s := range r.checked {
		d.probe(s)
		dir := filepath.Join(root, s.Root())
		if err = fleetParent(root, filepath.Join(strings.TrimPrefix(s.Root(), "/"), "server.jar")); err != nil {
			return d, err
		}
		if st, e := os.Lstat(filepath.Join(dir, "server.jar")); e != nil || !st.Mode().IsRegular() || st.Size() == 0 || instances.CheckJar(dir) != nil {
			d.Warnings = append(d.Warnings, s.ID+": server.jar ausente ou inválido na área privada")
		}
	}
	return d, nil
}
