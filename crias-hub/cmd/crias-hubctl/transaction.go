package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

// Bind paths, file types, permissions and content to one image identity.
func treeID(root string, flush bool) (string, error) {
	h := sha256.New()
	var dirs []string
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		st, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%q %o ", rel, st.Mode())
		if d.IsDir() {
			dirs = append(dirs, path)
			return nil
		}
		total += st.Size()
		if !st.Mode().IsRegular() || total > 2*maxAsset {
			return errors.New("imagem administrativa inválida")
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		fmt.Fprintf(h, "%d:", st.Size())
		if _, err = io.CopyN(h, f, st.Size()); err != nil {
			return err
		}
		if flush {
			return f.Sync()
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if flush {
		for i := len(dirs) - 1; i >= 0; i-- {
			if err = safefs.SyncDir(dirs[i]); err != nil {
				return "", err
			}
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func verifyTree(store, id string) error {
	actual, err := treeID(filepath.Join(store, id), false)
	if err != nil {
		return err
	}
	if actual != id {
		return errors.New("integridade da instalação administrativa comprometida")
	}
	return nil
}

func imageLink(storeName string) *regexp.Regexp {
	return regexp.MustCompile("^" + regexp.QuoteMeta(storeName) + "/([a-f0-9]{64})[.]([a-f0-9]{64}|none)$")
}

func imageTransaction(action, root, storeName, linkName string, apply bool, build func(string) error) error {
	var err error
	rollback := action == "native-rollback"
	adminLink := imageLink(storeName)
	base := filepath.Clean(root)
	store := filepath.Join(base, storeName)
	for _, dir := range []string{base, store} {
		if err = safefs.SafeDir(dir, apply && action != "native-update"); err != nil {
			return err
		}
	}
	lock, err := os.Open(store)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	dst := filepath.Join(base, linkName)
	active, previous := "none", "none"
	link, err := os.Readlink(dst)
	fresh := os.IsNotExist(err) && apply
	if fresh && action == "native-update" {
		return errors.New("use native-install primeiro")
	}
	if !fresh {
		if err != nil {
			return err
		}
		m := adminLink.FindStringSubmatch(link)
		if m == nil {
			return errors.New("destino não gerenciado")
		}
		active, previous = m[1], m[2]
		alias, e := os.Readlink(filepath.Join(base, link))
		if e != nil || alias != active {
			return errors.New("referência administrativa inválida")
		}
		if err = verifyTree(store, active); err != nil {
			if !rollback {
				return err
			}
			active = "none"
		}
	}
	if action == "native-detach" {
		if err = registerHub(root, true); err != nil {
			return err
		}
		if err = os.Remove(dst); err != nil {
			return err
		}
		fmt.Println("Hub local desativado. Reinstale na mesma pasta para reutilizar os dados.")
		return safefs.SyncDir(base)
	}
	if action == "native-verify" {
		return nil
	}
	if action == "native-status" {
		info, err := os.ReadFile(filepath.Join(store, active, "release"))
		if err != nil {
			return err
		}
		fmt.Printf("ativo=%s anterior=%s origem=%s", active, previous, info)
		return nil
	}
	stage, err := os.MkdirTemp(store, ".txn-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	id := previous
	if apply {
		image := filepath.Join(stage, "image")
		if err = build(image); err != nil {
			return err
		}
		id, err = treeID(image, true)
		if err != nil {
			return err
		}
		if id == active {
			fmt.Println("já ativo", id)
			return nil
		}
		if !fresh && action == "native-install" {
			return errors.New("use native-update para trocar a versão")
		}
		err = unix.Renameat2(unix.AT_FDCWD, image, unix.AT_FDCWD, filepath.Join(store, id), unix.RENAME_NOREPLACE)
		if os.IsExist(err) {
			// Only refresh a damaged, inactive image from the verified archive.
			cached := filepath.Join(store, id)
			if err = safefs.SafeDir(cached, false); err != nil {
				return err
			}
			if verifyTree(store, id) != nil {
				// Preserve the damaged directory for inspection.
				quarantine, e := os.MkdirTemp(store, ".damaged-")
				if e != nil {
					return e
				}
				if err = os.Rename(cached, filepath.Join(quarantine, "image")); err != nil {
					return err
				}
				if err = unix.Renameat2(unix.AT_FDCWD, image, unix.AT_FDCWD, cached, unix.RENAME_NOREPLACE); err != nil {
					return err
				}
			}
		} else if err != nil {
			return err
		}
	} else if id == "none" {
		return errors.New("sem imagem anterior")
	}
	if err = verifyTree(store, id); err != nil {
		return err
	}
	alias := id + "." + active
	ref := filepath.Join(store, alias)
	if err = os.Symlink(id, ref); err != nil {
		if value, e := os.Readlink(ref); e != nil || value != id {
			return err
		}
	}
	if err = safefs.SyncDir(store); err != nil {
		return err
	}
	next := filepath.Join(stage, "next")
	if err = os.Symlink(filepath.Join(storeName, alias), next); err != nil {
		return err
	}
	// Sole activation point. A killed writer can leave unused images, never
	// a partially activated collection of tools.
	if fresh {
		err = os.Link(next, dst)
	} else {
		err = os.Rename(next, dst)
	}
	if err != nil {
		return err
	}
	if err = safefs.SyncDir(base); err != nil {
		return err
	}
	fmt.Printf("ativo=%s anterior=%s caminho=%s\n", id, active, dst)
	return nil
}
