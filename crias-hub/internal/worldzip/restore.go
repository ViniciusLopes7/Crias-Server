package worldzip

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

type RestoreReport struct {
	Files     int
	Bytes     uint64
	Published bool
}

// Restore only publishes a new directory. Work from a private snapshot so the
// bytes consumed by the ZIP reader are exactly those checked against the digest.
func (l Layout) Restore(ctx context.Context, src, hash, dest string, apply bool) (RestoreReport, error) {
	var report RestoreReport
	if (!l.Terraria && !WorldName.MatchString(l.World)) || len(hash) != 64 || !filepath.IsAbs(dest) || filepath.Clean(dest) != dest || dest == "/" {
		return report, errors.New("confira mundo, SHA-256 e destino absoluto")
	}
	parent := filepath.Dir(dest)
	if e := safefs.SafeDir(parent, false); e != nil {
		return report, e
	}
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return report, errors.New("o destino deve ser novo")
	}
	in, e := os.OpenFile(src, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if e != nil {
		return report, e
	}
	defer in.Close()
	st, e := in.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return report, errors.New("ZIP inválido")
	}
	tmp, e := os.CreateTemp(parent, ".restore-zip-*")
	if e != nil {
		return report, e
	}
	defer tmp.Close()
	if e = os.Remove(tmp.Name()); e != nil {
		return report, e
	}
	h := sha256.New()
	size, e := io.Copy(io.MultiWriter(tmp, h), boundedReader{ctx, io.LimitReader(in, st.Size())})
	if e != nil {
		return report, e
	}
	if size != st.Size() || fmt.Sprintf("%x", h.Sum(nil)) != hash {
		return report, errors.New("SHA-256 divergente")
	}
	z, e := zip.NewReader(tmp, size)
	if e != nil {
		return report, e
	}
	if len(z.File) > 500000 {
		return report, errors.New("excesso de arquivos")
	}
	stage, e := os.MkdirTemp(parent, ".restore-world-*")
	if e != nil {
		return report, e
	}
	defer os.RemoveAll(stage)
	seen := map[string]bool{}
	files := map[string]uint64{}
	bases := l.bases()
	dirs := map[string]bool{}
	for _, f := range z.File {
		if e = ctx.Err(); e != nil {
			return report, e
		}
		base, _, ok := strings.Cut(f.Name, "/")
		validWorld := slices.Contains(bases, base)
		if !ok || !validWorld || dirs[f.Name] || !fs.ValidPath(f.Name) || strings.ContainsAny(f.Name, "\\\x00") || !f.Mode().IsRegular() || f.Method != zip.Store || seen[f.Name] || filepath.Base(f.Name) == "session.lock" || f.UncompressedSize64 > uint64(size)-report.Bytes {
			return report, errors.New("entrada incompatível com o backup do mundo")
		}
		for dir := filepath.Dir(f.Name); dir != "." && !dirs[dir]; dir = filepath.Dir(dir) {
			if seen[dir] {
				return report, errors.New("conflito entre arquivo e diretório")
			}
			dirs[dir] = true
		}
		seen[f.Name] = true
		files[f.Name] = f.UncompressedSize64
		if e = extractWorldFile(ctx, f, stage, apply); e != nil {
			return report, e
		}
		report.Files++
		report.Bytes += f.UncompressedSize64
	}
	if err := l.valid(files); err != nil {
		return report, err
	}
	if !apply {
		return report, nil
	}
	if e = ctx.Err(); e != nil {
		return report, e
	}
	if e = unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE); e != nil {
		return report, e
	}
	report.Published = true
	return report, safefs.SyncDir(parent)
}

func extractWorldFile(ctx context.Context, f *zip.File, stage string, apply bool) error {
	if filepath.Base(f.Name) == "level.dat" && f.UncompressedSize64 == 0 {
		return errors.New("level.dat vazio")
	}
	src, e := f.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	reader := boundedReader{ctx, src}
	if !apply {
		_, e = io.Copy(io.Discard, reader)
		return e
	}
	path := filepath.Join(stage, f.Name)
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	out, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, reader)
	if e == nil {
		e = out.Sync()
	}
	return errors.Join(e, out.Close())
}
