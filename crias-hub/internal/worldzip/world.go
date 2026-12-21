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
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

var WorldName = regexp.MustCompile("^[A-Za-z0-9_-][ A-Za-z0-9_.-]{0,99}$")

type boundedReader struct {
	ctx context.Context
	r   io.Reader
}

func (r boundedReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

type Layout struct {
	World       string
	Terraria    bool
	Modded      bool
	IncludeMods bool
}

func (l Layout) bases() []string {
	if !l.Terraria {
		return []string{l.World, l.World + "_nether", l.World + "_the_end"}
	}
	dirs := []string{"worlds", "config"}
	if l.Modded {
		dirs = append(dirs, "Worlds")
		if l.IncludeMods {
			dirs = append(dirs, "Mods")
		}
	}
	return dirs
}
func (l Layout) valid(files map[string]uint64) error {
	if !l.Terraria {
		if files[l.World+"/level.dat"] == 0 {
			return errors.New("level.dat ausente ou vazio")
		}
		return nil
	}
	if files["config/serverconfig.txt"] == 0 {
		return errors.New("config/serverconfig.txt ausente ou vazio")
	}
	base := "worlds/"
	if l.Modded {
		base = "Worlds/"
	}
	for name, n := range files {
		if strings.HasPrefix(name, base) && strings.HasSuffix(strings.ToLower(name), ".wld") && n > 0 {
			return nil
		}
	}
	return errors.New("mundo .wld ausente ou vazio em " + base)
}

func (l Layout) Write(ctx context.Context, dir string, dst io.Writer) error {
	if !l.Terraria && !WorldName.MatchString(l.World) {
		return errors.New("nome de mundo inválido")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	z := zip.NewWriter(dst)
	files := map[string]uint64{}
	stamps := map[string]fs.FileInfo{}
	for _, base := range l.bases() {
		st, err := root.Lstat(base)
		if base != l.World && os.IsNotExist(err) {
			continue
		}
		if err != nil || !st.IsDir() {
			return errors.New("diretório do mundo inválido")
		}
		err = fs.WalkDir(root.FS(), base, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if e = ctx.Err(); e != nil {
				return e
			}
			if strings.Contains(path, "\\") {
				return errors.New("caminho incompatível")
			}
			if l.Terraria {
				info, e := d.Info()
				if e != nil {
					return e
				}
				stamps[path] = info
			}
			if d.IsDir() {
				return nil
			}
			info, e := d.Info()
			if e != nil {
				return e
			}
			if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 || path == base {
				return errors.New("arquivo especial ou link no mundo")
			}
			if filepath.Base(path) == "session.lock" {
				return nil
			}
			f, e := root.Open(path)
			if e != nil {
				return e
			}
			defer f.Close()
			before, e := f.Stat()
			if e != nil || !os.SameFile(info, before) {
				return errors.New("arquivo substituído")
			}
			h, e := zip.FileInfoHeader(before)
			if e != nil {
				return e
			}
			h.Name = path
			// Store already compressed region files to minimize the save-off interval.
			w, e := z.CreateHeader(h)
			if e != nil {
				return e
			}
			n, e := io.Copy(w, boundedReader{ctx, f})
			if e != nil {
				return e
			}
			after, e := f.Stat()
			if e != nil || n != before.Size() || after.Size() != n || !before.ModTime().Equal(after.ModTime()) {
				return errors.New("arquivo mudou durante a cópia")
			}
			files[path] = uint64(n)
			if len(files) > 500000 {
				return errors.New("excesso de arquivos")
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	for path, old := range stamps {
		if err := ctx.Err(); err != nil {
			return err
		}
		now, e := root.Lstat(path)
		if e != nil || !os.SameFile(old, now) || !old.ModTime().Equal(now.ModTime()) || old.Size() != now.Size() {
			return errors.New("dados Terraria mudaram durante a cópia")
		}
	}
	if err := l.valid(files); err != nil {
		return err
	}
	return z.Close()
}

func digest(ctx context.Context, path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, boundedReader{ctx, f})
	return fmt.Sprintf("%x", h.Sum(nil)), e
}

type Vault struct {
	Dir, Output string
	Keep        int
}

func (b Vault) Publish(ctx context.Context, path, world string, terraria bool) (string, error) {
	r, e := zip.OpenReader(path)
	if e != nil {
		return "", e
	}
	defer r.Close()
	for _, file := range r.File {
		f, e := file.Open()
		if e != nil {
			return "", e
		}
		_, e = io.Copy(io.Discard, boundedReader{ctx, f})
		f.Close()
		if e != nil {
			return "", e
		}
	}
	hash, e := digest(ctx, path)
	if e != nil {
		return "", e
	}
	prefix := fmt.Sprintf("mc-%x-", sha256.Sum256([]byte(b.Dir+"\x00"+world)))
	if terraria {
		prefix = "tt-" + strings.TrimPrefix(prefix, "mc-")
	}
	name := prefix + time.Now().UTC().Format("20060102T150405.000000000Z") + "-" + hash + ".zip"
	target := filepath.Join(b.Output, name)
	if e = os.Link(path, target); e != nil {
		return "", e
	}
	if e = os.Remove(path); e != nil {
		return target, e
	}
	if e = safefs.SyncDir(b.Output); e != nil {
		return target, e
	}
	return target, b.prune(ctx, prefix, name)
}

func (b Vault) prune(ctx context.Context, prefix, current string) error {
	entries, e := os.ReadDir(b.Output)
	if e != nil {
		return e
	}
	pattern := regexp.MustCompile("^" + regexp.QuoteMeta(prefix) + "[0-9]{8}T[0-9]{6}[.][0-9]{9}Z-([a-f0-9]{64})[.]zip$")
	count := 1
	for i := len(entries) - 1; i >= 0; i-- {
		item := entries[i]
		match := pattern.FindStringSubmatch(item.Name())
		if match == nil || item.Name() == current || !item.Type().IsRegular() {
			continue
		}
		count++
		if count <= b.Keep {
			continue
		}
		path := filepath.Join(b.Output, item.Name())
		hash, e := digest(ctx, path)
		if e != nil {
			return e
		}
		if hash != match[1] {
			return errors.New("retenção interrompida, cópia antiga alterada")
		}
		if e = os.Remove(path); e != nil {
			return e
		}
	}
	return safefs.SyncDir(b.Output)
}
