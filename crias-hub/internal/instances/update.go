package instances

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Profile reserves nothing. Revalidate the generated profile at installation.
func (s *Store) Profile(id string) (Server, error) {
	used := map[int]bool{}
	for _, v := range s.Entries {
		x := v.Server
		for _, port := range []int{x.Game, x.Query, x.RCON, x.Voice} {
			used[port] = true
		}
	}
	next := func(p int) int {
		for used[p] {
			p++
		}
		used[p] = true
		return p
	}
	game := next(25565)
	spec := Server{ID: id, Name: id, World: "world", Game: game, Query: game, RCON: next(25575), Voice: next(24454), Heap: 1024, Limit: 2048, CPU: 150}
	f := s.Fleet(0)
	f.Servers = append(f.Servers, spec)
	return spec, f.Validate()
}

func preserve(ctx context.Context, src, dst, world string) error {
	for _, name := range []string{world, "ops.json", "whitelist.json", "banned-ips.json", "banned-players.json", "server.properties"} {
		from, to := filepath.Join(src, name), filepath.Join(dst, name)
		info, err := os.Lstat(from)
		if os.IsNotExist(err) && name != "server.properties" {
			if name != world {
				if err = os.Remove(to); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
			continue
		}
		if err != nil {
			return err
		}
		if name == world {
			if !info.IsDir() {
				return errors.New("mundo inválido")
			}
			if err = os.Mkdir(to, 0700); err != nil {
				return fmt.Errorf("destino do mundo ocupado: %w", err)
			}
			if _, err = treeContext(ctx, from, to); err != nil {
				return err
			}
		} else {
			if err = os.Remove(to); err != nil && !os.IsNotExist(err) {
				return err
			}
			if _, err = copyFile(ctx, from, to, info); err != nil {
				return err
			}
		}
	}
	return nil
}

// PackBuilder receives a private verified archive and an unused destination.
type PackBuilder func(context.Context, string, string, *PackIndex) error

func (s *Store) ApplyNative(ctx context.Context, p Proposal, build PackBuilder) (string, error) {
	if build == nil || !p.Accept || len(p.Hash) != 64 {
		return "", errors.New("confirme pacote e EULA")
	}
	if p.Current == "" {
		return s.install(ctx, p.Spec, p.File, p.Hash, build, true)
	}
	if old := s.Entries[p.Spec.ID]; old == nil || old.Server != p.Spec {
		return "", errors.New("perfil alterado após revisão")
	}
	return s.update(ctx, p.Spec.ID, p.File, p.Current, p.Hash, build)
}

func (s *Store) update(ctx context.Context, id, file, expected, hash string, build PackBuilder) (string, error) {
	old := s.Entries[id]
	if old == nil || old.Current != expected {
		return "", errors.New("confira a geração ativa")
	}
	spec := old.Server
	root, err := os.MkdirTemp("", "hub-update-")
	if err != nil {
		return "", err
	}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(root)
		}
	}()
	stage, err := Open(root)
	if err != nil {
		return "", err
	}
	defer stage.Close()
	_, err = stage.install(ctx, spec, file, hash, build, false)
	if err != nil {
		return "", err
	}
	dst, err := stage.Path(id)
	if err != nil {
		return "", err
	}
	token, err := s.snapshot(ctx, "backup", id, "", "", nil, "")
	if err != nil {
		return "", err
	}
	backup := filepath.Join(s.root, id, "backups", token)
	if err = mergeConfigs(ctx, backup, dst, spec.World, old.Pack, stage.Entries[id].Pack); err != nil {
		return "", fmt.Errorf("configurações de %s (backup %s): %w", id, token, err)
	}
	if err = preserve(ctx, backup, dst, spec.World); err != nil {
		return "", err
	}
	if _, err = voicePort(dst, spec, true); err != nil {
		return "", err
	}
	j := &Java{Ctx: ctx, Store: stage}
	test := spec
	if spec.Bind != "" {
		test.Bind = ""
		if err = WriteNetwork(dst, test); err != nil {
			return "", err
		}
		stage.Entries[id].Server = test
	}
	err = j.StartReady(test)
	if err == nil {
		err = j.SaveStop(test)
	}
	if active, _ := j.Active(); len(active) > 0 {
		cleanup = false
		return "", fmt.Errorf("confira JVM temporária em %s: %w", root, err)
	}
	if err != nil {
		if text, e := j.Logs(id); e == nil && text != "" {
			if f, e := os.CreateTemp(filepath.Join(s.root, id), "update-*.log"); e == nil {
				_, w := f.WriteString(text)
				if c := f.Close(); w == nil && c == nil {
					return "", fmt.Errorf("teste falhou, geração mantida, log %s: %w", f.Name(), err)
				}
			}
		}
		return "", fmt.Errorf("teste falhou, geração original mantida: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	level, e := os.Lstat(filepath.Join(dst, spec.World, "level.dat"))
	if e != nil || !level.Mode().IsRegular() || level.Size() == 0 {
		return "", errors.New("mundo sem level.dat válido após teste")
	}
	if spec.Bind != "" {
		if err = WriteNetwork(dst, spec); err != nil {
			return "", err
		}
		stage.Entries[id].Server = spec
	}
	if err = properties(dst, spec, true); err != nil {
		return "", err
	}
	return s.snapshot(ctx, "update", id, dst, token, stage.Entries[id], "")
}

func (s *Store) Rollback(id, expected string) (string, error) {
	v := s.Entries[id]
	if v == nil || v.Current != expected || v.Rollback == "" {
		return "", errors.New("sem retorno para essa geração")
	}
	return s.Snapshot("restore", id, "", v.Rollback, nil)
}
