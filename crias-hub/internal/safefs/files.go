package safefs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

func SafeDir(path string, create bool) error {
	if create {
		// Reject symlink ancestors before creating any missing directories.
		for parent := path; ; parent = filepath.Dir(parent) {
			_, err := os.Lstat(parent)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			real, err := filepath.EvalSymlinks(parent)
			if err != nil || real != parent {
				return fmt.Errorf("caminho indireto: %s", parent)
			}
			break
		}
		if err := os.MkdirAll(path, 0700); err != nil {
			return err
		}
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if real != path || !st.IsDir() || st.Mode().Perm()&0022 != 0 || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return fmt.Errorf("diretório inseguro: %s", path)
	}
	return nil
}
func SyncDir(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}
func Bounded(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("arquivo excede o limite")
	}
	return b, nil
}
func Local(path string, limit int64) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, errors.New("arquivo inválido ou grande demais")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Bounded(f, limit)
}
