package instances

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type Manifest struct {
	Format   string          `json:"format"`
	Exported time.Time       `json:"exported"`
	Server   Server          `json:"server"`
	Pack     json.RawMessage `json:"pack,omitempty"`
	Source   string          `json:"source"`
	Digest   string          `json:"digest"`
}

const portableFormat = "crias-instance-v1"
const maxManifest = 32 << 20

func disjoint(a, b string) bool {
	return a != "/" && b != "/" && !strings.HasPrefix(a+"/", b+"/") && !strings.HasPrefix(b+"/", a+"/")
}

// Export publishes a new directory only after checking the copied tree.
// An empty token selects the active generation of a stopped local instance.
func (s *Store) Export(ctx context.Context, id, dest, token string) (string, error) {
	e := s.Entries[id]
	if e == nil {
		return "", errors.New("instância ausente")
	}
	dst, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	parent, err := canonical(filepath.Dir(dst))
	if err != nil {
		return "", err
	}
	if !disjoint(s.root, dst) {
		return "", errors.New("destino deve ficar fora da área")
	}
	if _, err = os.Lstat(dst); !os.IsNotExist(err) {
		return "", errors.New("destino ocupado ou inacessível")
	}
	m := Manifest{Format: portableFormat, Server: e.Server, Pack: e.Pack, Source: e.Current, Exported: time.Now().UTC()}
	src := filepath.Join(s.root, id, "data", e.Current)
	if token != "" {
		if !tokenRE.MatchString(token) || e.Backups[token] == "" {
			return "", errors.New("backup desconhecido")
		}
		src = filepath.Join(s.root, id, "backups", token)
		m.Source = token
		m.Pack = e.BackupPacks[token]
	}
	src, err = canonical(src)
	if err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(parent, ".crias-export-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	data := filepath.Join(tmp, "data")
	if err = os.Mkdir(data, 0700); err != nil {
		return "", err
	}
	m.Digest, err = treeContext(ctx, src, data)
	if err != nil {
		return "", err
	}
	if token != "" && m.Digest != e.Backups[token] {
		return "", errors.New("backup corrompido")
	}
	b, err := json.Marshal(m)
	if err != nil || len(b) > maxManifest {
		return "", errors.New("manifesto inválido")
	}
	f, err := os.OpenFile(filepath.Join(tmp, "manifest.json"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	if c := f.Close(); err == nil {
		err = c
	}
	if err != nil {
		return "", err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(b))
	if _, err = VerifyExport(ctx, tmp, digest); err != nil {
		return "", err
	}
	if err = syncDir(tmp); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = unix.Renameat2(unix.AT_FDCWD, tmp, unix.AT_FDCWD, dst, unix.RENAME_NOREPLACE); err != nil {
		return "", err
	}
	return digest, syncDir(parent)
}

func readManifest(folder, expected string) (Manifest, string, error) {
	var m Manifest
	root, err := canonical(folder)
	if err != nil {
		return m, "", err
	}
	file, err := canonical(filepath.Join(root, "manifest.json"))
	if err != nil {
		return m, "", err
	}
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxManifest {
		return m, "", errors.New("manifesto inválido")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return m, "", err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != expected {
		return m, "", errors.New("SHA-256 do manifesto não confere")
	}
	if json.Unmarshal(b, &m) != nil || m.Format != portableFormat || len(m.Digest) != 64 || !tokenRE.MatchString(m.Source) {
		return m, "", errors.New("formato inválido")
	}
	if err = (Fleet{Servers: []Server{m.Server}}).Validate(); err != nil {
		return m, "", err
	}
	src, err := canonical(filepath.Join(root, "data"))
	return m, src, err
}
func VerifyExport(ctx context.Context, folder, expected string) (Manifest, error) {
	m, src, err := readManifest(folder, expected)
	if err != nil {
		return Manifest{}, err
	}
	h, err := treeContext(ctx, src, "")
	if err != nil {
		return Manifest{}, err
	}
	if h != m.Digest {
		return Manifest{}, errors.New("conteúdo externo corrompido")
	}
	return m, properties(src, m.Server, false)
}
func (s *Store) Recover(ctx context.Context, folder, expected string) (string, error) {
	m, src, err := readManifest(folder, expected)
	if err != nil {
		return "", err
	}
	if !disjoint(s.root, filepath.Dir(src)) {
		return "", errors.New("pastas sobrepostas")
	}
	return s.snapshot(ctx, "import", m.Server.ID, src, "", &Entry{Server: m.Server, Pack: m.Pack}, m.Digest)
}

// RecoverInto checks both roots before Open can initialize the destination.
func RecoverInto(ctx context.Context, area, folder, expected string) (string, error) {
	root, err := canonical(folder)
	if err != nil {
		return "", err
	}
	dst, err := filepath.Abs(area)
	if err != nil {
		return "", err
	}
	if !disjoint(root, dst) {
		return "", errors.New("pastas sobrepostas")
	}
	if _, _, err = readManifest(root, expected); err != nil {
		return "", err
	}
	s, err := Open(dst)
	if err != nil {
		return "", err
	}
	defer s.Close()
	return s.Recover(ctx, root, expected)
}
