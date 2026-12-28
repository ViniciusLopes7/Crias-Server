package instances

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Run as the account that owns the game, never as root.
func StreamGame(ctx context.Context, src string, w io.Writer) error {
	if os.Geteuid() == 0 {
		return errors.New("use a conta do jogo")
	}
	dir, err := canonical(src)
	if err != nil {
		return err
	}
	return packPrefix(ctx, dir, w, "data/")
}

func ExtractGame(ctx context.Context, path, dir string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	return unpack(ctx, &z.Reader, dir)
}

// Legacy inspects data only. It never interprets shell scripts or environment files.
func (st *Store) Legacy(src, id, loader string) (Entry, error) {
	s, err := st.Profile(id)
	if err != nil {
		return Entry{}, err
	}
	if _, err = canonical(src); err != nil {
		return Entry{}, err
	}
	lines, err := props(src)
	if err != nil {
		return Entry{}, err
	}
	s.Game, s.Query, s.RCON = 25565, 25565, 25575
	for _, l := range lines {
		_, v, _ := strings.Cut(l, "=")
		switch propKey(l) {
		case "level-name":
			s.World = v
		case "server-port":
			s.Game, _ = strconv.Atoi(v)
		case "rcon.port":
			s.RCON, _ = strconv.Atoi(v)
		case "query.port":
			s.Query, _ = strconv.Atoi(v)
		}
	}
	if n, err := canonical(filepath.Join(src, voiceConfig)); err == nil {
		b, err := os.ReadFile(n)
		if err != nil {
			return Entry{}, err
		}
		for _, l := range strings.Split(string(b), "\n") {
			if v, ok := strings.CutPrefix(strings.TrimSpace(l), "port="); ok {
				s.Voice, _ = strconv.Atoi(v)
			}
		}
	}
	if err = (Fleet{Servers: []Server{s}}).Validate(); err != nil {
		return Entry{}, err
	}
	if err = properties(src, s, false); err != nil {
		return Entry{}, err
	}
	if err = checkEULA(src); err != nil {
		return Entry{}, err
	}
	if _, err = voicePort(src, s, false); err != nil {
		return Entry{}, err
	}
	unit := s
	unit.UnitLoader = loader
	c, err := unit.unitLaunch()
	if err != nil {
		return Entry{}, err
	}
	if err = unit.CheckUnitFiles(src); err != nil {
		return Entry{}, err
	}
	e := Entry{Server: s}
	if loader != "" {
		parts := strings.Split(loader, ":")
		e.Server.JavaMajor = c.major
		e.Pack, err = json.Marshal(PackIndex{Native: true, Dependencies: map[string]string{"minecraft": parts[1], parts[0]: parts[2]}})
	}
	return e, err
}

func (st *Store) Migrate(ctx context.Context, src string, e Entry) (string, error) {
	return st.copySnapshot(ctx, "import", e.Server.ID, src, "", &e, "", func(ctx context.Context, from, to string) (string, error) {
		digest, err := treeContext(ctx, from, to)
		if err != nil {
			return "", err
		}
		again, err := treeContext(ctx, from, "")
		if err != nil || digest != again {
			return "", errors.New("origem alterada durante a cópia")
		}
		if err = WriteNetwork(to, e.Server); err != nil {
			return "", err
		}
		if err = properties(to, e.Server, true); err != nil {
			return "", err
		}
		if err = checkEULA(to); err != nil {
			return "", err
		}
		plan, err := (&Store{Entries: map[string]*Entry{e.Server.ID: &e}}).UnitProfile(e.Server.ID)
		if err != nil {
			return "", err
		}
		if err = plan.CheckUnitFiles(to); err != nil {
			return "", fmt.Errorf("inicialização: %w", err)
		}
		return digest, nil
	})
}
