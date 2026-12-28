package instances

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
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

type Archive struct {
	Name     string    `json:"name"`
	SHA256   string    `json:"sha256"`
	Bytes    int64     `json:"bytes"`
	Exported time.Time `json:"exported"`
}

const archiveSuffix = ".crias.zip"

func packTree(ctx context.Context, root string, w io.Writer) error {
	return packPrefix(ctx, root, w, "")
}
func packPrefix(ctx context.Context, root string, w io.Writer, prefix string) error {
	z := zip.NewWriter(w)
	if prefix != "" {
		if _, err := z.Create(prefix); err != nil {
			return err
		}
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if path == root {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() && !info.IsDir() {
			return errors.New("arquivo especial")
		}
		h, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		h.Name, err = filepath.Rel(root, path)
		if err != nil {
			return err
		}
		h.Name = prefix + h.Name
		if d.IsDir() {
			h.Name += "/"
		} else {
			h.Method = zip.Deflate
		}
		dest, err := z.CreateHeader(h)
		if err != nil || d.IsDir() {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(dest, interruptible{ctx, in})
		return err
	})
	return errors.Join(err, z.Close())
}

func unpack(ctx context.Context, z *zip.Reader, dir string) error {
	if len(z.File) > 1000000 {
		return errors.New("arquivos em excesso")
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return err
	}
	free := uint64(st.Bavail) * uint64(st.Bsize)
	for _, f := range z.File {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := strings.TrimSuffix(f.Name, "/")
		content := name == "data" || strings.HasPrefix(name, "data/")
		manifest := name == "manifest.json" && f.UncompressedSize64 <= maxManifest && f.Mode().IsRegular()
		if !safe(name) || (!content && !manifest) || f.UncompressedSize64 > free {
			return errors.New("entrada inválida ou espaço insuficiente")
		}
		free -= f.UncompressedSize64
		path := filepath.Join(dir, name)
		if f.Mode().IsDir() && f.UncompressedSize64 == 0 {
			if err := os.Mkdir(path, 0700); err != nil {
				return err
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return errors.New("link ou arquivo especial")
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		mode := fs.FileMode(0600)
		if f.Mode()&0100 != 0 {
			mode = 0700
		}
		out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(out, interruptible{ctx, r})
		if err = errors.Join(err, out.Close(), r.Close()); err != nil {
			return err
		}
	}
	return nil
}

// Work only on a private temporary tree and validate the full archive first.
func withArchive(ctx context.Context, path, expected string, use func(string, string, Manifest) error) error {
	file, err := canonical(path)
	if err != nil {
		return err
	}
	st, err := os.Stat(file)
	if err != nil || !st.Mode().IsRegular() {
		return errors.New("arquivo ZIP inválido")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, interruptible{ctx, f}); err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != expected {
		return errors.New("SHA-256 do ZIP não confere")
	}
	z, err := zip.NewReader(f, st.Size())
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "crias-unpack-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	return verifiedTree(ctx, z, dir, use)
}

func verifiedTree(ctx context.Context, z *zip.Reader, dir string, use func(string, string, Manifest) error) error {
	if err := unpack(ctx, z, dir); err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return err
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(b))
	m, err := VerifyExport(ctx, dir, sum)
	if err != nil {
		return err
	}
	return use(dir, sum, m)
}
func VerifyArchive(ctx context.Context, path, sum string) (m Manifest, err error) {
	err = withArchive(ctx, path, sum, func(_, _ string, v Manifest) error { m = v; return nil })
	return
}
func RecoverArchive(ctx context.Context, area, path, sum string) (key string, err error) {
	err = withArchive(ctx, path, sum, func(dir, digest string, _ Manifest) error {
		var e error
		key, e = RecoverInto(ctx, area, dir, digest)
		return e
	})
	return
}

func lockVault(path string) (*os.File, error) {
	p, err := canonical(path)
	if err != nil {
		return nil, err
	}
	if err = directory(p); err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
func (s *Store) Archive(ctx context.Context, id, vault, token string) (Archive, error) {
	var a Archive
	lock, err := lockVault(vault)
	if err != nil {
		return a, err
	}
	defer lock.Close()
	if !disjoint(s.root, lock.Name()) {
		return a, errors.New("destino dentro da área")
	}
	tmp, err := os.MkdirTemp(lock.Name(), ".pack-")
	if err != nil {
		return a, err
	}
	defer os.RemoveAll(tmp)
	tree := filepath.Join(tmp, "copy")
	if _, err = s.Export(ctx, id, tree, token); err != nil {
		return a, err
	}
	path := filepath.Join(tmp, "out.zip")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return a, err
	}
	h := sha256.New()
	err = packTree(ctx, tree, io.MultiWriter(f, h))
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return a, err
	}
	sum := fmt.Sprintf("%x", h.Sum(nil))
	if err = os.RemoveAll(tree); err != nil {
		return a, err
	}
	m, err := VerifyArchive(ctx, path, sum)
	if err != nil {
		return a, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return a, err
	}
	a = Archive{id + "-" + sum + archiveSuffix, sum, info.Size(), m.Exported}
	if err = ctx.Err(); err != nil {
		return Archive{}, err
	}
	if err = unix.Renameat2(unix.AT_FDCWD, path, unix.AT_FDCWD, filepath.Join(lock.Name(), a.Name), unix.RENAME_NOREPLACE); err != nil {
		return Archive{}, err
	}
	return a, lock.Sync()
}
