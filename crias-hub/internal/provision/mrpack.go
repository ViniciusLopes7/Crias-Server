package provision

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

type PackReport struct {
	Reused                                                  int               `json:",omitempty"`
	ReusedBytes                                             int64             `json:",omitempty"`
	Checksums                                               map[string]string `json:"-"`
	Selected, OverridePaths, SkippedClient, SkippedOptional []string
	Minecraft, Loader, LoaderVersion                        string
	Name, Version, SHA256                                   string
	Downloads, Overrides, ClientSkipped, OptionalSkipped    int
	Bytes                                                   int64
	IncludeOptional                                         bool
}
type serverPack struct {
	reuseDir  string
	report    PackReport
	files     []instances.PackFile
	overrides map[string]*zip.File
}

// InstallPack resolves the server and loader from the same immutable ZIP
// snapshot that supplies overrides. Only new destinations are eligible.
func InstallPack(ctx context.Context, s GameSpec, h instances.Hardware, file, expected string, optional, apply bool) (InstallReport, error) {
	if s.Game != "minecraft" || s.File != "" || s.Version != "" || s.Loader != "" || s.LoaderVersion != "" || s.Build != "" {
		return InstallReport{}, errors.New("o índice do MRPack deve definir Minecraft e o loader")
	}
	if apply && len(expected) != 64 {
		return InstallReport{}, errors.New("confirme -pack-sha256 antes de aplicar")
	}
	raw, e := safefs.Local(file, packageLimit)
	if e != nil {
		return InstallReport{}, e
	}
	p, e := planPack(&s, raw, expected, optional)
	if e != nil {
		return InstallReport{}, e
	}
	p.reuseDir = s.ReuseDir
	if !apply {
		p.report.Checksums = map[string]string{}
		for _, f := range p.files {
			p.report.Checksums[f.Path] = strings.ToLower(f.Hashes["sha512"])
		}
		buf := make([]byte, 32<<10)
		for n, f := range p.overrides {
			if !strings.HasPrefix(n, "mods/") && !instances.ConfigPath(n) {
				continue
			}
			if err := ctx.Err(); err != nil {
				return InstallReport{}, err
			}
			h := sha256.New()
			if strings.HasPrefix(n, "mods/") {
				h = sha512.New()
			}
			if err := streamOverride(ctx, f, h, buf); err != nil {
				return InstallReport{}, err
			}
			if strings.HasPrefix(n, "mods/") {
				p.report.Checksums[n] = fmt.Sprintf("%x", h.Sum(nil))
			} else {
				p.report.Checksums[n] = fmt.Sprintf("[\"%x\", false]", h.Sum(nil))
			}
		}
	}
	return installDistribution(ctx, s, h, apply, p)
}

// Bound expanded override memory independently of ZIP entry size. Read to
// EOF to verify the ZIP checksum before accepting even the preview.
func streamOverride(ctx context.Context, f *zip.File, dst io.Writer, buf []byte) error {
	if len(buf) == 0 {
		return io.ErrShortBuffer
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	var total uint64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, e := in.Read(buf)
		total += uint64(n)
		if total > f.UncompressedSize64 {
			return zip.ErrFormat
		}
		if n > 0 {
			wrote, err := dst.Write(buf[:n])
			if err != nil {
				return err
			}
			if wrote != n {
				return io.ErrShortWrite
			}
		}
		if e == io.EOF {
			if total != f.UncompressedSize64 {
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		if e != nil {
			return e
		}
	}
}

func packPath(n string) bool {
	if n == "icon.png" {
		return true
	}
	if !fs.ValidPath(n) || strings.ContainsAny(n, "\\:\x00\n\r") || len(n) > 1024 {
		return false
	}
	top, rest, ok := strings.Cut(n, "/")
	if !ok || rest == "" {
		return false
	}
	switch top {
	case "mods", "config", "defaultconfigs", "kubejs", "scripts", "datapacks", "resourcepacks", "shaderpacks", "global_packs", "globalpacks", "openloader", "patchouli_books", "resources", "data", "paxi", "crafttweaker", "serverconfig":
		return true
	}
	return false
}

func modURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Host == "cdn.modrinth.com" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && strings.HasPrefix(u.Path, "/data/") && path.Clean(u.Path) == u.Path && !strings.ContainsAny(u.Path, "\\\r\n\x00")
}

var forgeCDNPath = regexp.MustCompile(`^/files/[0-9]+/[0-9]+/[^/]+$`)

// Use the direct ForgeCDN mirror for edge URLs. Never follow arbitrary redirects.
func dependencyURL(raw string) (string, bool) {
	if modURL(raw) {
		return raw, true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || !forgeCDNPath.MatchString(u.Path) || path.Clean(u.Path) != u.Path || strings.ContainsAny(u.Path, "\\\r\n\x00") {
		return "", false
	}
	if u.Host != "edge.forgecdn.net" && u.Host != "mediafilez.forgecdn.net" {
		return "", false
	}
	if u.Host == "edge.forgecdn.net" {
		// Edge pads the last component of the numeric file ID to three digits.
		parts := strings.Split(u.Path, "/")
		parts[3] = strings.TrimLeft(parts[3], "0")
		if parts[3] == "" {
			parts[3] = "0"
		}
		u.Path = strings.Join(parts, "/")
		u.RawPath = ""
	}
	u.Host = "mediafilez.forgecdn.net"
	return u.String(), true
}

func planPack(s *GameSpec, raw []byte, expected string, optional bool) (*serverPack, error) {
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	if expected != "" && expected != digest {
		return nil, errors.New("MRPack alterado após revisão")
	}
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		return nil, e
	}
	idx, e := instances.ReadPackIndex(z)
	if e != nil {
		return nil, e
	}
	s.Version = idx.Dependencies["minecraft"]
	if _, e = instances.RecommendedJava(s.Version); e != nil {
		return nil, e
	}
	for key, v := range idx.Dependencies {
		if key == "minecraft" {
			continue
		}
		loader := map[string]string{"fabric-loader": "fabric", "quilt-loader": "quilt", "forge": "forge", "neoforge": "neoforge"}[key]
		if loader == "" || s.Loader != "" {
			return nil, errors.New("dependências desconhecidas ou múltiplos loaders")
		}
		s.Loader, s.LoaderVersion = loader, v
	}
	if s.Loader != "" {
		if _, e = loaderURL(*s); e != nil {
			return nil, e
		}
	} else if s.InstallerVersion != "" {
		return nil, errors.New("pacote sem loader")
	}
	p := &serverPack{report: PackReport{Minecraft: s.Version, Loader: s.Loader, LoaderVersion: s.LoaderVersion, Name: idx.Name, Version: idx.VersionID, SHA256: digest, IncludeOptional: optional}, overrides: map[string]*zip.File{}}
	names := map[string]bool{}
	skipped := map[string]bool{}
	dirs := map[string]bool{}
	reserve := func(n string, size int64) error {
		if !packPath(n) || skipped[n] || names[n] || dirs[n] || size < 0 || size > packageLimit || p.report.Bytes+size > 8<<30 {
			return fmt.Errorf("entrada inválida, duplicada ou excessiva: %q", n)
		}
		for d := path.Dir(n); d != "." && !dirs[d]; d = path.Dir(d) {
			if names[d] {
				return fmt.Errorf("conflito de diretório: %q", d)
			}
			dirs[d] = true
		}
		names[n] = true
		p.report.Bytes += size
		return nil
	}
	if len(idx.Files) > 10000 {
		return nil, errors.New("índice excessivo")
	}
	for _, f := range idx.Files {
		if names[f.Path] || skipped[f.Path] {
			return nil, fmt.Errorf("caminho repetido: %q", f.Path)
		}
		switch f.Env["server"] {
		case "unsupported":
			p.report.ClientSkipped++
			skipped[f.Path] = true
			p.report.SkippedClient = append(p.report.SkippedClient, f.Path)
			continue
		case "optional":
			if !optional {
				p.report.OptionalSkipped++
				skipped[f.Path] = true
				p.report.SkippedOptional = append(p.report.SkippedOptional, f.Path)
				continue
			}
		case "", "required":
		default:
			return nil, errors.New("ambiente de servidor inválido")
		}
		if e = reserve(f.Path, f.FileSize); e != nil {
			return nil, e
		}
		hash, err := hex.DecodeString(f.Hashes["sha512"])
		if err != nil || len(hash) != 64 || f.FileSize == 0 {
			return nil, fmt.Errorf("tamanho ou SHA-512 ausente em %q", f.Path)
		}
		var source string
		for _, raw := range f.Downloads {
			if u, ok := dependencyURL(raw); ok {
				source = u
				break
			}
		}
		if source == "" {
			return nil, fmt.Errorf("sem CDN permitida para %q", f.Path)
		}
		f.Downloads = []string{source}
		p.files = append(p.files, f)
		p.report.Selected = append(p.report.Selected, f.Path)
	}
	for _, prefix := range []string{"overrides/", "server-overrides/"} {
		for _, f := range z.File {
			n, ok := strings.CutPrefix(f.Name, prefix)
			if !ok || f.FileInfo().IsDir() {
				continue
			}
			if !f.Mode().IsRegular() || !packPath(n) {
				return nil, fmt.Errorf("override não permitido: %q", n)
			}
			p.overrides[n] = f
		}
	}
	for n, f := range p.overrides {
		p.report.OverridePaths = append(p.report.OverridePaths, n)
		if e = reserve(n, int64(f.UncompressedSize64)); e != nil {
			return nil, e
		}
	}
	slices.Sort(p.report.OverridePaths)
	p.report.Downloads = len(p.files)
	p.report.Overrides = len(p.overrides)
	return p, nil
}

// Retry transient gateway failures within the original per-file deadline.
// A bad digest, denied redirect or permanent error must never be retried.
func (src officialSource) getMod(ctx context.Context, raw string, limit int64) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		b, err := src.get(ctx, raw, limit)
		var status downloadStatus
		if attempt >= 2 || !errors.As(err, &status) || (status.code != 502 && status.code != 503 && status.code != 504) {
			return b, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second << attempt):
		}
	}
}

func (p *serverPack) write(ctx context.Context, stage string, src officialSource) error {
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	write := func(name string, fill func(io.Writer) error) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		target := filepath.Join(stage, name)
		if e := os.MkdirAll(filepath.Dir(target), 0700); e != nil {
			return e
		}
		f, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		e = fill(f)
		return errors.Join(e, f.Close())
	}
	writeBytes := func(name string, b []byte) error {
		return write(name, func(w io.Writer) error { _, err := w.Write(b); return err })
	}
	var reuse *os.Root
	if p.reuseDir != "" {
		reuse, _ = os.OpenRoot(p.reuseDir)
		if reuse != nil {
			defer reuse.Close()
		}
	}
	for _, item := range p.files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if b := verifiedLocalMod(reuse, item); b != nil {
			if e := writeBytes(item.Path, b); e != nil {
				return e
			}
			p.report.Reused++
			p.report.ReusedBytes += int64(len(b))
			continue
		}
		transfer, stop := context.WithTimeout(ctx, 3*time.Minute)
		b, e := src.getMod(transfer, item.Downloads[0], item.FileSize)
		stop()
		if e != nil {
			return fmt.Errorf("%q: %w", item.Path, e)
		}
		if int64(len(b)) != item.FileSize || !strings.EqualFold(fmt.Sprintf("%x", sha512.Sum512(b)), item.Hashes["sha512"]) {
			return fmt.Errorf("integridade divergente: %q", item.Path)
		}
		if e = writeBytes(item.Path, b); e != nil {
			return e
		}
	}
	buf := make([]byte, 32<<10)
	for name, f := range p.overrides {
		if err := write(name, func(w io.Writer) error { return streamOverride(ctx, f, w, buf) }); err != nil {
			return err
		}
	}
	data, e := json.Marshal(p.report)
	if e != nil {
		return e
	}
	return writeBytes(".crias-pack.json", data)
}

// Read the previous instance as an untrusted cache. Never link mutable files.
func verifiedLocalMod(root *os.Root, item instances.PackFile) []byte {
	if root == nil || !strings.HasPrefix(item.Path, "mods/") || !strings.HasSuffix(strings.ToLower(item.Path), ".jar") || path.Dir(item.Path) != "mods" {
		return nil
	}
	dir, err := root.Lstat("mods")
	if err != nil || !dir.IsDir() {
		return nil
	}
	st, err := root.Lstat(item.Path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != item.FileSize {
		return nil
	}
	f, err := root.OpenFile(item.Path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(st, opened) || !opened.Mode().IsRegular() {
		return nil
	}
	b, err := safefs.Bounded(f, item.FileSize)
	if err != nil || int64(len(b)) != item.FileSize || !strings.EqualFold(fmt.Sprintf("%x", sha512.Sum512(b)), item.Hashes["sha512"]) {
		return nil
	}
	return b
}
