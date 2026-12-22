package instances

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func safe(n string) bool { return fs.ValidPath(n) && n != "." && !strings.ContainsAny(n, "\\:") }

type PackFile struct {
	Path      string
	Downloads []string
	Hashes    map[string]string
	Env       map[string]string
	FileSize  int64
}
type PackIndex struct {
	Native       bool              `json:"native,omitempty"`
	Files        []PackFile        `json:"-"`
	Name         string            `json:"name,omitempty"`
	VersionID    string            `json:"versionId,omitempty"`
	Dependencies map[string]string `json:"dependencies"`
	SHA256       string            `json:"sha256"`
}

func checkPack(file string) (*PackIndex, error) {
	st, err := os.Stat(file)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("selecione um arquivo MRPack regular")
	}
	z, e := zip.OpenReader(file)
	if e != nil {
		return nil, e
	}
	defer z.Close()
	return ReadPackIndex(&z.Reader)
}
func ReadPackIndex(z *zip.Reader) (*PackIndex, error) {
	seen := map[string]bool{}
	var size uint64
	var index *zip.File
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if !safe(n) || seen[n] || f.Mode()&fs.ModeSymlink != 0 || f.UncompressedSize64 > 8<<30-size || len(seen) >= 50000 {
			return nil, errors.New("entrada inválida")
		}
		size += f.UncompressedSize64
		seen[n] = true
		if n == "modrinth.index.json" {
			index = f
		}
	}
	if index == nil || index.UncompressedSize64 > 16<<20 {
		return nil, errors.New("índice inválido")
	}
	r, e := index.Open()
	if e != nil {
		return nil, e
	}
	defer r.Close()
	var m struct {
		Name, VersionID string
		FormatVersion   int
		Game            string
		Dependencies    map[string]string
		Files           []PackFile
	}
	b, e := io.ReadAll(io.LimitReader(r, 16<<20+1))
	if e != nil || json.Unmarshal(b, &m) != nil || m.Game != "minecraft" || m.FormatVersion != 1 || m.Dependencies["minecraft"] == "" {
		return nil, errors.New("formato MRPack inválido")
	}
	for _, f := range m.Files {
		if !safe(f.Path) {
			return nil, errors.New("caminho inválido")
		}
		for _, u := range f.Downloads {
			if !strings.HasPrefix(u, "https://") {
				return nil, errors.New("URL inválida")
			}
		}
	}
	return &PackIndex{Files: m.Files, Name: m.Name, VersionID: m.VersionID, Dependencies: m.Dependencies}, nil
}
func (s *Store) Install(ctx context.Context, spec Server, file string, accept bool) (string, error) {
	return s.install(ctx, spec, file, accept, os.Stderr, "", nil)
}

type Proposal struct {
	Java                              JavaPlan
	Name, Version, Minecraft, Current string
	Spec                              Server
	File, Hash                        string
	Accept                            bool
}

func (s *Store) Propose(profile, file string, accept bool) (*Proposal, error) {
	b, err := os.ReadFile(profile)
	if err != nil {
		return nil, err
	}
	p := &Proposal{File: file, Accept: accept}
	if err = json.Unmarshal(b, &p.Spec); err != nil {
		return nil, err
	}
	f := s.Fleet(0)
	f.Servers = append(f.Servers, p.Spec)
	if err = f.Validate(); err != nil {
		return nil, err
	}
	return Review(p.Spec, file, "", accept)
}
func Review(spec Server, file, current string, accept bool) (*Proposal, error) {
	st, err := os.Stat(file)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("selecione um arquivo MRPack regular")
	}
	in, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil || !os.SameFile(st, info) {
		return nil, errors.New("pacote mudou durante a revisão")
	}
	reader, err := zip.NewReader(in, info.Size())
	if err != nil {
		return nil, err
	}
	idx, err := ReadPackIndex(reader)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err = io.Copy(h, in); err != nil {
		return nil, err
	}
	p := &Proposal{Spec: spec, File: file, Current: current, Accept: accept, Name: idx.Name, Version: idx.VersionID, Minecraft: idx.Dependencies["minecraft"], Hash: fmt.Sprintf("%x", h.Sum(nil))}
	p.Java = PlanJava(p.Minecraft)
	return p, nil
}

// Keep a bounded tail for classification. Installer URLs can contain secrets.
type installTail string

func (t *installTail) Write(b []byte) (int, error) {
	n := len(b)
	if n > 4096 {
		b = b[n-4096:]
	}
	v := string(*t) + string(b)
	*t = installTail(v[max(0, len(v)-4096):])
	return n, nil
}

func (s *Store) AcceptProposal(ctx context.Context, p Proposal) error {
	var tail installTail
	_, err := s.install(ctx, p.Spec, p.File, p.Accept, &tail, p.Hash, nil)
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		msg := strings.ToLower(string(tail))
		switch {
		case strings.Contains(msg, "x509"):
			return fmt.Errorf("verifique os certificados TLS (%w)", err)
		case strings.Contains(msg, "dial tcp"), strings.Contains(msg, "network is unreachable"), strings.Contains(msg, "proxyconnect"):
			return fmt.Errorf("verifique rede, DNS e proxy (%w)", err)
		default:
			return fmt.Errorf("mrpack-install falhou (%w)", err)
		}
	}
	return err
}
func (s *Store) install(ctx context.Context, spec Server, file string, accept bool, output io.Writer, expected string, build PackBuilder) (string, error) {
	if s.Entries[spec.ID] != nil {
		return "", errors.New("ID ocupado")
	}
	f := s.Fleet(0)
	f.Servers = append(f.Servers, spec)
	if e := f.Validate(); e != nil {
		return "", e
	}
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	tmp, e := os.MkdirTemp("", "hub-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	pack := filepath.Join(tmp, "source.mrpack")
	dest := filepath.Join(tmp, "mc")
	in, e := os.Open(file)
	if e != nil {
		return "", e
	}
	defer in.Close()
	out, e := os.Create(pack)
	if e != nil {
		return "", e
	}
	h := sha256.New()
	_, e = io.Copy(io.MultiWriter(out, h), in)
	c := out.Close()
	if e != nil || c != nil {
		return "", errors.Join(e, c)
	}
	if expected != "" && expected != fmt.Sprintf("%x", h.Sum(nil)) {
		return "", errors.New("MRPack alterado após revisão")
	}
	idx, e := checkPack(pack)
	if e != nil {
		return "", e
	}
	if build != nil {
		e = build(ctx, pack, dest, idx)
	} else {
		e = legacyPack(ctx, spec, pack, dest, output)
	}
	if e != nil {
		return "", e
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, e = canonical(dest); e != nil {
		return "", e
	}
	idx.Native = build != nil
	if idx.localLoader() == "" {
		_, e = canonical(filepath.Join(dest, "server.jar"))
	}
	if e != nil {
		return "", e
	}
	lines, e := props(dest)
	if e != nil && !os.IsNotExist(e) {
		return "", e
	}
	values := fields(spec)
	var keep []string
	for _, l := range lines {
		if _, ok := values[propKey(l)]; !ok {
			keep = append(keep, l)
		}
	}
	for k, v := range values {
		keep = append(keep, k+"="+v)
	}
	for n, v := range map[string]string{"server.properties": strings.Join(keep, "\n") + "\n", "eula.txt": fmt.Sprintf("eula=%t\n", accept)} {
		path := filepath.Join(dest, n)
		if e = os.Remove(path); e != nil && !os.IsNotExist(e) {
			return "", e
		}
		if e = os.WriteFile(path, []byte(v), 0600); e != nil {
			return "", e
		}
	}
	idx.SHA256 = fmt.Sprintf("%x", h.Sum(nil))
	meta, _ := json.Marshal(idx)
	entry := &Entry{Server: spec, Pack: meta}
	if idx.localLoader() != "" {
		if _, e = entry.localArgs(dest); e != nil {
			return "", e
		}
	}
	return s.Snapshot("import", spec.ID, dest, "", entry)
}

func legacyPack(ctx context.Context, spec Server, pack, dest string, output io.Writer) error {
	tool, e := exec.LookPath("mrpack-install")
	if e != nil {
		return e
	}
	tool, e = filepath.Abs(tool)
	if e != nil {
		return e
	}
	ver, e := exec.CommandContext(ctx, tool, "--version").Output()
	if e != nil || strings.TrimPrefix(strings.Split(string(ver), "\n")[0], "v") != "0.23.0" {
		return errors.New("requer mrpack-install 0.23.0")
	}
	cmd := exec.CommandContext(ctx, tool, pack, "--server-dir", dest, "--server-file", "server.jar")
	if spec.JavaMajor != 0 {
		binary, err := spec.localJava()
		if err != nil {
			return err
		}
		spec.javaEnv(cmd, binary)
	}
	cmd.Dir = filepath.Dir(pack)
	cmd.Stderr = output
	cmd.Stdout = output
	return cmd.Run()
}
