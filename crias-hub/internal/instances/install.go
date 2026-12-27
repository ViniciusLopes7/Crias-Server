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
	"path/filepath"
	"strings"
	"syscall"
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
	ConfigDefaults map[string]string `json:"configDefaults"`
	Native         bool              `json:"native,omitempty"`
	Files          []PackFile        `json:"-"`
	Name           string            `json:"name,omitempty"`
	VersionID      string            `json:"versionId,omitempty"`
	Dependencies   map[string]string `json:"dependencies"`
	SHA256         string            `json:"sha256"`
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

type Proposal struct {
	InstallerVersion                  string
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

// Do not follow replacements or block on a FIFO between review and apply.
func openPack(file string) (*os.File, os.FileInfo, error) {
	in, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	info, err := in.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 256<<20 {
		in.Close()
		return nil, nil, errors.New("selecione um arquivo MRPack regular de até 256 MiB")
	}
	return in, info, nil
}
func Review(spec Server, file, current string, accept bool) (*Proposal, error) {
	in, info, err := openPack(file)
	if err != nil {
		return nil, err
	}
	defer in.Close()
	reader, err := zip.NewReader(in, info.Size())
	if err != nil {
		return nil, err
	}
	idx, err := ReadPackIndex(reader)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err = io.CopyN(h, in, info.Size()); err != nil {
		return nil, err
	}
	after, err := in.Stat()
	if err != nil || after.Sys().(*syscall.Stat_t).Ctim != info.Sys().(*syscall.Stat_t).Ctim {
		return nil, errors.New("pacote mudou durante a revisão")
	}
	p := &Proposal{Spec: spec, File: file, Current: current, Accept: accept, Name: idx.Name, Version: idx.VersionID, Minecraft: idx.Dependencies["minecraft"], Hash: fmt.Sprintf("%x", h.Sum(nil))}
	if _, ok := idx.Dependencies["fabric-loader"]; ok {
		p.InstallerVersion = "1.0.3"
	}
	if _, ok := idx.Dependencies["quilt-loader"]; ok {
		p.InstallerVersion = "0.9.2"
	}
	p.Java = PlanJava(p.Minecraft)
	return p, nil
}

func (s *Store) install(ctx context.Context, spec Server, file string, expected string, build PackBuilder, fresh bool) (string, error) {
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
	in, _, e := openPack(file)
	if e != nil {
		return "", e
	}
	defer in.Close()
	out, e := os.Create(pack)
	if e != nil {
		return "", e
	}
	h := sha256.New()
	size, e := io.Copy(io.MultiWriter(out, h), io.LimitReader(interruptible{ctx, in}, (256<<20)+1))
	c := out.Close()
	if e != nil || c != nil {
		return "", errors.Join(e, c)
	}
	if size > 256<<20 {
		return "", errors.New("MRPack acima de 256 MiB")
	}
	if expected != fmt.Sprintf("%x", h.Sum(nil)) {
		return "", errors.New("MRPack alterado após revisão")
	}
	idx, e := checkPack(pack)
	if e != nil {
		return "", e
	}
	if err := build(ctx, pack, dest, idx); err != nil {
		return "", err
	}
	if fresh {
		if _, err := voicePort(dest, spec, true); err != nil {
			return "", err
		}
	}
	idx.SHA256 = expected
	return s.publishGame(ctx, spec, dest, idx)
}

// ApplyBase registers a clean official distribution using the same publication
// and rollback boundaries as a modpack. No existing generation is replaced.
func (s *Store) ApplyBase(ctx context.Context, p Proposal, loader, version string, build func(context.Context, string) error) (string, error) {
	if !p.Accept || p.Current != "" || p.File != "" || build == nil || len(p.Hash) != 64 || strings.Trim(p.Hash, "0123456789abcdef") != "" {
		return "", errors.New("revise a distribuição e aceite a EULA")
	}
	if _, err := RecommendedJava(p.Minecraft); err != nil {
		return "", err
	}
	f := s.Fleet(0)
	f.Servers = append(f.Servers, p.Spec)
	if err := f.Validate(); err != nil {
		return "", err
	}
	deps := map[string]string{"minecraft": p.Minecraft}
	switch loader {
	case "":
		if version != "" {
			return "", errors.New("versão sem loader")
		}
	case "fabric", "quilt", "forge", "neoforge":
		if !ValidLoaderVersion(version) {
			return "", errors.New("versão de loader inválida")
		}
		if loader == "fabric" || loader == "quilt" {
			loader += "-loader"
		}
		deps[loader] = version
	default:
		return "", errors.New("loader inválido")
	}
	tmp, err := os.MkdirTemp("", "hub-base-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	dest := filepath.Join(tmp, "mc")
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	if err = build(ctx, dest); err != nil {
		return "", err
	}
	return s.publishGame(ctx, p.Spec, dest, &PackIndex{Name: p.Name, VersionID: p.Version, Dependencies: deps, SHA256: p.Hash})
}

func (s *Store) publishGame(ctx context.Context, spec Server, dest string, idx *PackIndex) (string, error) {
	var e error
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if _, e = canonical(dest); e != nil {
		return "", e
	}
	idx.Native = true
	idx.ConfigDefaults, e = configFiles(ctx, dest, spec.World)
	if e != nil {
		return "", e
	}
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
	for n, v := range map[string]string{"server.properties": strings.Join(keep, "\n") + "\n", "eula.txt": "eula=true\n"} {
		path := filepath.Join(dest, n)
		if e = os.Remove(path); e != nil && !os.IsNotExist(e) {
			return "", e
		}
		if e = os.WriteFile(path, []byte(v), 0600); e != nil {
			return "", e
		}
	}

	meta, _ := json.Marshal(idx)
	entry := &Entry{Server: spec, Pack: meta}
	if idx.localLoader() != "" {
		if _, e = entry.localArgs(dest); e != nil {
			return "", e
		}
	}
	return s.snapshot(ctx, "import", spec.ID, dest, "", entry, "")
}
