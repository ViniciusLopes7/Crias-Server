package instances

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/sys/unix"
)

type Entry struct {
	Policy      *Policy                    `json:"backupPolicy,omitempty"`
	BackupOrder []string                   `json:"backupOrder,omitempty"`
	BackupPacks map[string]json.RawMessage `json:"backupPacks,omitempty"`
	Rollback    string                     `json:"rollback,omitempty"`
	Server      Server                     `json:"server"`
	Current     string                     `json:"current"`
	History     []string                   `json:"history"`
	Backups     map[string]string          `json:"backups"`
	Pack        json.RawMessage            `json:"pack,omitempty"`
}
type Store struct {
	Schema  int               `json:"schema"`
	Entries map[string]*Entry `json:"instances"`
	root    string
	lock    *os.File
}

var tokenRE = regexp.MustCompile("^[a-f0-9]{32}$")

func canonical(p string) (string, error) {
	a, e := filepath.Abs(p)
	if e != nil {
		return "", e
	}
	b, e := filepath.EvalSymlinks(a)
	if e != nil {
		return "", e
	}
	if a != b {
		return "", errors.New("link recusado")
	}
	return a, nil
}
func directory(p string) error {
	if e := os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
		return e
	}
	if _, e := canonical(p); e != nil {
		return e
	}
	st, e := os.Stat(p)
	if e != nil {
		return e
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return errors.New("use pasta própria 0700")
	}
	return nil
}
func syncDir(p string) error {
	d, e := os.Open(p)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func Open(p string) (*Store, error) {
	if e := directory(p); e != nil {
		return nil, e
	}
	root, e := canonical(p)
	if e != nil {
		return nil, e
	}
	lock, e := os.OpenFile(filepath.Join(root, ".lock"), os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	ok := false
	defer func() {
		if !ok {
			lock.Close()
		}
	}()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return nil, ErrBusy
	}
	st := &Store{1, map[string]*Entry{}, root, lock}
	file := filepath.Join(root, "registry.json")
	if _, e = os.Lstat(file); os.IsNotExist(e) {
		ls, err := os.ReadDir(root)
		if err != nil || len(ls) != 1 {
			return nil, errors.New("registro ausente em pasta ocupada")
		}
		if e = st.commit(); e != nil {
			return nil, e
		}
	} else {
		if _, e = canonical(file); e != nil {
			return nil, e
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		if d.Decode(st) != nil || d.Decode(new(any)) != io.EOF || st.Schema != 1 || st.Entries == nil {
			return nil, errors.New("registro inválido")
		}
		for id, v := range st.Entries {
			if v == nil || v.Server.ID != id || !tokenRE.MatchString(v.Current) || v.Backups == nil {
				return nil, errors.New("registro inconsistente")
			}
			if v.Policy != nil {
				if _, err := Interval(v.Policy.Interval); err != nil {
					return nil, err
				}
			}
		}
		if len(st.Entries) > 0 {
			if e = st.Fleet(0).Validate(); e != nil {
				return nil, e
			}
		}
	}
	ok = true
	return st, nil
}
func (s *Store) Close() { s.lock.Close() }
func (s *Store) Fleet(mem int) Fleet {
	f := Fleet{Budget: Budget{Memory: mem, CPU: runtime.NumCPU() * 100}, Running: map[string]bool{}}
	var stat syscall.Statfs_t
	if syscall.Statfs(s.root, &stat) == nil {
		f.Budget.FreeDisk = int(stat.Bavail * uint64(stat.Bsize) >> 20)
	}
	for _, v := range s.Entries {
		f.Servers = append(f.Servers, v.Server)
	}
	sort.Slice(f.Servers, func(i, j int) bool { return f.Servers[i].ID < f.Servers[j].ID })
	return f
}
func (s *Store) commit() error {
	return s.saveJSON("registry.json", s)
}
func (s *Store) saveJSON(name string, value any) error {
	t, e := os.CreateTemp(s.root, ".registry-")
	if e != nil {
		return e
	}
	defer os.Remove(t.Name())
	e = json.NewEncoder(t).Encode(value)
	if e == nil {
		e = t.Sync()
	}
	if c := t.Close(); e == nil {
		e = c
	}
	if e != nil {
		return e
	}
	if e = os.Rename(t.Name(), filepath.Join(s.root, name)); e != nil {
		return e
	}
	return syncDir(s.root)
}
func (s *Store) Path(id string) (string, error) {
	v := s.Entries[id]
	if v == nil {
		return "", errors.New("ID ausente")
	}
	return canonical(filepath.Join(s.root, id, "data", v.Current))
}

// Preserve the schema-1 digest including JSON escaping and sorted path names.
func quote(name string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range name {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r >= 32 && r < 127 {
				b.WriteRune(r)
			} else {
				for _, u := range utf16.Encode([]rune{r}) {
					fmt.Fprintf(&b, `\u%04x`, u)
				}
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

type interruptible struct {
	ctx context.Context
	r   io.Reader
}

func (i interruptible) Read(b []byte) (int, error) {
	if err := i.ctx.Err(); err != nil {
		return 0, err
	}
	return i.r.Read(b)
}
func copyOne(p, dest string, info fs.FileInfo) (string, error) {
	return copyFile(context.Background(), p, dest, info)
}
func copyFile(ctx context.Context, p, dest string, info fs.FileInfo) (string, error) {
	return copyBuffered(ctx, p, dest, info, nil)
}

// Large files can share physical extents on CoW filesystems. The clone is
// an independent inode. Hash its contents and still verify the source below.
func cloneSnapshot(out, in *os.File, size int64) (bool, error) {
	if size < 128<<10 {
		return false, nil
	}
	err := unix.IoctlFileClone(int(out.Fd()), int(in.Fd()))
	switch err {
	case nil:
		return true, nil
	case unix.ENOTTY, unix.EOPNOTSUPP, unix.EXDEV, unix.EINVAL, unix.ENOSYS, unix.EPERM:
		return false, out.Truncate(0)
	default:
		return false, err
	}
}

func copyBuffered(ctx context.Context, p, dest string, info fs.FileInfo, buf []byte) (string, error) {
	if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return "", errors.New("arquivo especial ou link recusado")
	}
	in, e := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return "", e
	}
	defer in.Close()
	mode, flag := fs.FileMode(0600), "false"
	if info.Mode()&0100 != 0 {
		mode, flag = 0700, "true"
	}
	h := sha256.New()
	if dest == "" {
		_, e = io.CopyBuffer(h, interruptible{ctx, in}, buf)
	} else {
		out, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_RDWR, mode)
		if e != nil {
			return "", e
		}

		cloned, e := cloneSnapshot(out, in, info.Size())
		if e == nil {
			if cloned {
				_, e = io.CopyBuffer(h, interruptible{ctx, out}, buf)
			} else {
				_, e = io.CopyBuffer(io.MultiWriter(out, h), interruptible{ctx, in}, buf)
			}
		}
		if e == nil {
			e = out.Sync()
		}
		if c := out.Close(); e == nil {
			e = c
		}
		if e != nil {
			return "", e
		}
	}
	if e != nil {
		return "", e
	}
	after, e := in.Stat()
	if e != nil || !os.SameFile(info, after) || after.Sys().(*syscall.Stat_t).Ctim != info.Sys().(*syscall.Stat_t).Ctim {
		return "", errors.New("origem alterada")
	}
	return fmt.Sprintf("[\"%x\", %s]", h.Sum(nil), flag), nil
}

// An empty destination computes the same manifest without writing files.
func tree(src, tmp string) (string, error) { return treeContext(context.Background(), src, tmp) }
func treeContext(ctx context.Context, src, tmp string) (string, error) {
	return copyTreeContext(ctx, src, tmp, false)
}
func copyTreeContext(ctx context.Context, src, tmp string, online bool) (string, error) {
	m := map[string]string{}
	var names []string
	dirs := []string{tmp}
	buf := make([]byte, 32<<10)
	e := filepath.WalkDir(src, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if p == src {
			if !d.IsDir() {
				return errors.New("origem não é uma pasta")
			}
			return nil
		}
		rel, e := filepath.Rel(src, p)
		if e != nil || !utf8.ValidString(rel) {
			return errors.New("nome inválido")
		}
		// save-off does not pause the log writers. Only skip active regular
		// log files during online snapshots, never directories or links.
		if online && (rel == "logs/debug.log" || rel == "logs/latest.log") && d.Type().IsRegular() {
			return nil
		}
		names = append(names, rel)
		dest := ""
		if tmp != "" {
			dest = filepath.Join(tmp, rel)
		}
		if d.IsDir() {
			dirs = append(dirs, dest)
			m[rel] = "null"
			if tmp == "" {
				return nil
			}
			return os.Mkdir(dest, 0700)
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		m[rel], e = copyBuffered(ctx, p, dest, info, buf)
		if e != nil {
			return fmt.Errorf("cópia de %q: %w", rel, e)
		}
		return nil
	})
	if e != nil {
		return "", e
	}
	for i := len(dirs) - 1; tmp != "" && i >= 0; i-- {
		if e = syncDir(dirs[i]); e != nil {
			return "", e
		}
	}
	sort.Strings(names)
	h := sha256.New()
	io.WriteString(h, "{")
	for i, n := range names {
		if i > 0 {
			io.WriteString(h, ", ")
		}
		io.WriteString(h, quote(n)+": "+m[n])
	}
	io.WriteString(h, "}")
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func (s *Store) Snapshot(op, id, src, token string, add *Entry) (string, error) {
	return s.snapshot(context.Background(), op, id, src, token, add, "")
}
func (s *Store) snapshot(ctx context.Context, op, id, src, token string, add *Entry, expected string) (string, error) {
	return s.copySnapshot(ctx, op, id, src, token, add, expected, treeContext)
}
func (s *Store) copySnapshot(ctx context.Context, op, id, src, token string, add *Entry, expected string, copyTree func(context.Context, string, string) (string, error)) (string, error) {
	v := s.Entries[id]
	if op == "import" {
		if add == nil || add.Server.ID != id || v != nil {
			return "", errors.New("ID inválido ou repetido")
		}
		f := s.Fleet(0)
		f.Servers = append(f.Servers, add.Server)
		if e := f.Validate(); e != nil {
			return "", e
		}
		v = &Entry{Server: add.Server, Pack: add.Pack, History: []string{}, Backups: map[string]string{}}
	} else if v == nil {
		return "", errors.New("ID ausente")
	}
	base := filepath.Join(s.root, id)
	dest := filepath.Join(base, "data")
	switch op {
	case "network":
		if add == nil {
			return "", errors.New("perfil ausente")
		}
		next := v.Server
		next.Bind = add.Server.Bind
		if next != add.Server || networkKind(next.IP()) == "" {
			return "", errors.New("perfil de rede inválido")
		}
		copy := *v
		copy.Server = next
		v = &copy
		src = filepath.Join(dest, v.Current)
	case "backup":
		src = filepath.Join(dest, v.Current)
		dest = filepath.Join(base, "backups")
	case "restore":
		if !tokenRE.MatchString(token) || v.Backups[token] == "" {
			return "", errors.New("backup desconhecido")
		}
		src = filepath.Join(base, "backups", token)
	case "update":
		if add == nil || add.Server != v.Server || !tokenRE.MatchString(token) || v.Backups[token] == "" {
			return "", errors.New("atualização sem backup")
		}
	case "import":
	default:
		return "", errors.New("operação inválida")
	}
	src, e := canonical(src)
	if e != nil {
		return "", e
	}
	if (op == "import" || op == "update") && (src == "/" || strings.HasPrefix(src+"/", s.root+"/") || strings.HasPrefix(s.root+"/", src+"/")) {
		return "", errors.New("pastas sobrepostas")
	}
	if e = directory(base); e != nil {
		return "", e
	}
	if e = directory(dest); e != nil {
		return "", e
	}
	if e = checkCopySpace(ctx, src, dest); e != nil {
		return "", e
	}
	tmp, e := os.MkdirTemp(dest, ".copy-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	hash, e := copyTree(ctx, src, tmp)
	if e != nil {
		return "", e
	}
	if e = properties(tmp, v.Server, false); e != nil {
		return "", e
	}
	if expected != "" && hash != expected || op == "restore" && hash != v.Backups[token] {
		return "", errors.New("backup corrompido")
	}
	if op == "network" || op == "restore" && changedBind(tmp, v.Server) {
		if e = WriteNetwork(tmp, v.Server); e != nil {
			return "", e
		}
		if e = properties(tmp, v.Server, true); e != nil {
			return "", e
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	// The JVM test and candidate copy may take minutes. Check the actual
	// rollback source and active data again before switching generations.
	if op == "update" {
		for _, check := range []struct{ dir, key, message string }{
			{"backups", token, "backup de retorno alterado"},
			{"data", v.Current, "geração ativa alterada após backup"},
		} {
			path, err := canonical(filepath.Join(base, check.dir, check.key))
			if err != nil {
				return "", err
			}
			digest, err := treeContext(ctx, path, "")
			if err != nil {
				return "", err
			}
			if digest != v.Backups[token] {
				return "", errors.New(check.message)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	var b [16]byte
	rand.Read(b[:])
	key := fmt.Sprintf("%x", b)
	if e = os.Rename(tmp, filepath.Join(dest, key)); e != nil {
		return "", e
	}
	for _, p := range []string{dest, base, s.root} {
		if e = syncDir(p); e != nil {
			return "", e
		}
	}
	copyEntry := *v
	copyEntry.Backups = maps.Clone(v.Backups)
	v = &copyEntry
	if op == "backup" {
		v.Backups[key] = hash
		v.BackupOrder = append(v.BackupOrder, key)
		v.BackupPacks = maps.Clone(v.BackupPacks)
		if v.BackupPacks == nil {
			v.BackupPacks = map[string]json.RawMessage{}
		}
		v.BackupPacks[key] = v.Pack
	} else {
		if v.Current != "" {
			v.History = append(v.History, v.Current)
		}
		v.Current = key
		if op == "update" {
			v.Pack = add.Pack
			v.Rollback = token
		} else if op == "restore" {
			v.Pack = v.BackupPacks[token]
			v.Rollback = ""
		}
	}
	candidate := *s
	candidate.Entries = maps.Clone(s.Entries)
	candidate.Entries[id] = v
	if e = candidate.commit(); e != nil {
		return "", e
	}
	s.Entries = candidate.Entries
	return key, nil
}

const UnitOpenFiles = 65536

// UnitText is a preview for a separately provisioned service account.
func (s Server) UnitText() string {
	java, err := s.JavaPath()
	if err != nil {
		return ""
	}
	c, err := s.unitLaunch()
	if err != nil {
		return ""
	}
	var conditions []string
	for _, name := range c.required {
		conditions = append(conditions, "ConditionPathExists="+s.Root()+"/"+name)
	}
	return fmt.Sprintf(`[Unit]
Description=Minecraft %[1]s
After=network.target
%[7]s

[Service]
Type=simple
User=%[3]s
Group=%[3]s
WorkingDirectory=%[2]s
ExecStart=%[6]s
KillSignal=SIGINT
SuccessExitStatus=130
TimeoutStopSec=120
Restart=no
LimitNOFILE=%[8]d
MemoryMax=%[4]dM
CPUQuota=%[5]d%%
NoNewPrivileges=yes
PrivateTmp=yes
ProtectSystem=strict
ProtectHome=yes
ReadWritePaths=%[2]s
UMask=0077
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictSUIDSGID=yes

[Install]
WantedBy=multi-user.target
`, s.ID, s.Root(), s.User(), s.Limit, s.CPU, java+" "+strings.Join(c.args, " "), strings.Join(conditions, "\n"), UnitOpenFiles)
}
