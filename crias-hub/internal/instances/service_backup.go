package instances

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Archive persisted data without sending RCON commands or pausing the game.
// Reject a changing tree. Active logs are deliberately outside the snapshot.
func ServiceBackup(ctx context.Context, s Server, src, vault string, keep int) (Archive, error) {
	var zero Archive
	if keep < 1 || keep > 365 || !disjoint(src, vault) {
		return zero, errors.New("retenção ou destino inválido")
	}
	if err := (Fleet{Servers: []Server{s}}).Validate(); err != nil {
		return zero, err
	}
	if err := directory(vault); err != nil {
		return zero, err
	}
	tmp, err := os.MkdirTemp(vault, ".snapshot-")
	if err != nil {
		return zero, err
	}
	defer os.RemoveAll(tmp)
	vault = filepath.Join(vault, "archives")
	if err = directory(vault); err != nil {
		return zero, err
	}
	st, err := Open(filepath.Join(tmp, "catalog"))
	if err != nil {
		return zero, err
	}
	defer st.Close()
	entry := Entry{Server: s}
	if s.UnitLoader != "" {
		parts := strings.Split(s.UnitLoader, ":")
		entry.Server.UnitLoader = ""
		entry.Pack, err = json.Marshal(PackIndex{Native: true, Dependencies: map[string]string{"minecraft": parts[1], parts[0]: parts[2]}})
		if err != nil {
			return zero, err
		}
	}
	_, err = st.copySnapshot(ctx, "import", s.ID, src, "", &entry, "", func(ctx context.Context, src, dst string) (string, error) {
		hash, err := copyTreeContext(ctx, src, dst, s.World != "logs")
		if err != nil {
			return "", err
		}
		again, err := copyTreeContext(ctx, src, "", s.World != "logs")
		if err != nil {
			return "", err
		}
		if hash != again {
			return "", errors.New("arquivos alterados durante a cópia. Backup descartado")
		}
		if info, e := os.Lstat(filepath.Join(dst, s.World, "level.dat")); e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return "", errors.New("mundo sem level.dat, mantidas as cópias anteriores")
		}
		// Any recovered copy starts privately, even on a different host.
		if err = WriteNetwork(dst, Server{}); err != nil {
			return "", err
		}
		return hash, nil
	})
	if err != nil {
		return zero, err
	}
	st.Entries[s.ID].Server.Bind = ""
	a, err := st.Archive(ctx, s.ID, vault, "")
	if err != nil {
		return zero, err
	}
	plan, err := PruneVault(ctx, vault, s.ID, keep, "")
	if err == nil && plan.Confirmation != "" {
		_, err = PruneVault(ctx, vault, s.ID, keep, plan.Confirmation)
	}
	return a, err
}
