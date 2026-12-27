package instances

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// StageService receives the archive via stdin. Keep a private immutable copy
// under the destination's parent so validation and publication use the same bytes.
func StageService(ctx context.Context, parent string, input io.Reader, expected string, publish func(string, Server) error) error {
	if _, err := hex.DecodeString(expected); err != nil || len(expected) != 64 {
		return errors.New("SHA-256 do arquivo inválido")
	}
	tmp, err := os.MkdirTemp(parent, ".crias-deploy-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	f, err := os.CreateTemp(tmp, "source-")
	if err != nil {
		return err
	}
	defer f.Close()
	if err = os.Remove(f.Name()); err != nil {
		return err
	}
	var st syscall.Statfs_t
	if err = syscall.Statfs(tmp, &st); err != nil {
		return err
	}
	limit := int64(st.Bavail)*st.Bsize - (1 << 30)
	if limit <= 0 {
		return errors.New("reserve 1 GiB além dos dados do servidor")
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(interruptible{ctx, input}, limit+1))
	if err != nil {
		return err
	}
	if n > limit || fmt.Sprintf("%x", h.Sum(nil)) != expected {
		return errors.New("espaço insuficiente ou SHA-256 divergente")
	}
	z, err := zip.NewReader(f, n)
	if err != nil {
		return err
	}
	if err = syscall.Statfs(tmp, &st); err != nil {
		return err
	}
	free := uint64(st.Bavail) * uint64(st.Bsize)
	for _, item := range z.File {
		if item.UncompressedSize64 > free || free-item.UncompressedSize64 < 1<<30 {
			return errors.New("espaço insuficiente para extrair o servidor")
		}
		free -= item.UncompressedSize64
	}
	return verifiedTree(ctx, z, tmp, func(dir, _ string, m Manifest) error {
		data := filepath.Join(dir, "data")
		s := m.Server
		store := Store{Entries: map[string]*Entry{s.ID: {Server: s, Pack: m.Pack}}}
		profile, err := store.UnitProfile(s.ID)
		if err != nil {
			return err
		}
		if _, err = voicePort(data, s, false); err != nil {
			return err
		}
		if err = properties(data, s, true); err != nil {
			return err
		}
		if err = checkEULA(data); err != nil {
			return err
		}
		if err = profile.CheckUnitFiles(data); err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		return publish(data, profile)
	})
}
