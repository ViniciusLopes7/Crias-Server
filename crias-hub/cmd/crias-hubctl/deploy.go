package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Serialize administrative writes and the first start across Hub processes.
func lockHost() (*os.File, error) {
	f, err := os.Open("/etc/systemd/system")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("operação administrativa concorrente ou bloqueio indisponível: %w", err)
	}
	return f, nil
}

func serviceIDs(s instances.Server) (int, int, error) {
	u, err := user.Lookup(s.User())
	if err != nil {
		return 0, 0, err
	}
	g, err := user.LookupGroup(s.User())
	if err != nil {
		return 0, 0, err
	}
	uid, e1 := strconv.Atoi(u.Uid)
	gid, e2 := strconv.Atoi(g.Gid)
	if e1 != nil || e2 != nil || uid <= 0 || gid <= 0 || u.Gid != g.Gid || u.HomeDir != s.Root() || u.Username != s.User() {
		return 0, 0, errors.New("conta de serviço divergente")
	}
	return uid, gid, nil
}

func ownedDir(path string, uid, gid int) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	st := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm() != 0700 || int(st.Uid) != uid || int(st.Gid) != gid {
		return fmt.Errorf("diretório ou proprietário incorreto: %s", path)
	}
	return nil
}

func checkDefinition(root, path, want string) error {
	if err := trustedParents(root, path); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return errors.New("definição insegura")
	}
	raw, err := safefs.Local(path, 64<<10)
	if err != nil {
		return err
	}
	if string(raw) != want {
		return fmt.Errorf("definição divergente: %s", path)
	}
	return nil
}

func stoppedService(ctx context.Context, p unitPlan) (int, int, error) {
	s := p.Profile
	if _, err := os.Lstat("/etc/systemd/system/.crias-" + s.ID + ".pending"); !os.IsNotExist(err) {
		return 0, 0, errors.New("conclua host-unit antes de transferir ou iniciar")
	}
	for path, body := range p.Files {
		if err := checkDefinition("/", path, body); err != nil {
			return 0, 0, err
		}
	}
	uid, gid, err := serviceIDs(s)
	if err != nil {
		return 0, 0, err
	}
	if err = trustedParents("/", s.Root()); err != nil {
		return 0, 0, err
	}
	if err = ownedDir(s.Root(), uid, gid); err != nil {
		return 0, 0, err
	}
	if err = instances.CheckService(ctx, s); err != nil {
		return 0, 0, err
	}
	rows, err := instances.Units(ctx, []instances.Server{s})
	if err != nil {
		return 0, 0, err
	}
	if len(rows) != 1 || rows[0].Load != "loaded" || rows[0].Active != "inactive" {
		return 0, 0, errors.New("serviço precisa estar carregado e inativo")
	}
	return uid, gid, nil
}

// The source is behind a private administrator-owned parent until rename.
// Linux rename of a directory cannot replace a non-empty destination.
func publishServer(ctx context.Context, src, dst string, uid, gid int, check func() error) error {
	if err := ownedDir(dst, uid, gid); err != nil {
		return err
	}
	dir, err := os.Open(dst)
	if err != nil {
		return err
	}
	defer dir.Close()
	if _, err = dir.Readdirnames(1); err != io.EOF {
		return errors.New("destino ocupado ou ilegível, nenhum mundo substituído")
	}
	var dirs []string
	syncOwner := func(path string) error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if err = f.Chown(uid, gid); err != nil {
			return err
		}
		return f.Sync()
	}
	err = filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			dirs = append(dirs, path)
			return nil
		}
		if !d.Type().IsRegular() {
			return errors.New("entrada especial recusada")
		}
		return syncOwner(path)
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err = syncOwner(dirs[i]); err != nil {
			return err
		}
	}
	if err = check(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = syscall.Rename(src, dst); err != nil {
		return err
	}
	if err = safefs.SyncDir(filepath.Dir(dst)); err != nil {
		return fmt.Errorf("dados publicados, confirme persistência antes de iniciar: %w", err)
	}
	return nil
}

func hostDeploy(action string, args []string) error {
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	confirm := f.String("confirm", "", "código de host-unit")
	var digest string
	if action == "host-deploy" {
		f.StringVar(&digest, "sha256", "", "SHA-256 do ZIP do Hub")
	}
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || !shaRE.MatchString(*confirm) || action == "host-deploy" && !shaRE.MatchString(digest) {
		return errors.New("confira a confirmação e a origem na entrada padrão")
	}
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		return errors.New("requer administrador")
	}
	if _, err := os.Stat("/etc/arch-release"); err != nil {
		return errors.New("requer Arch Linux")
	}
	lock, err := lockHost()
	if err != nil {
		return err
	}
	defer lock.Close()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if action == "host-start" {
		p, err := readUnitPlan(os.Stdin)
		if err != nil {
			return err
		}
		if p.Confirm != *confirm {
			return errors.New("perfil divergente")
		}
		s := p.Profile
		if _, _, err = stoppedService(ctx, p); err != nil {
			return err
		}
		dir, err := os.Open(s.Root())
		if err != nil {
			return err
		}
		_, err = dir.Readdirnames(1)
		dir.Close()
		if err != nil {
			return errors.New("pasta vazia ou inacessível, confira host-deploy")
		}
		r, err := instances.Resources()
		if err != nil {
			return err
		}
		if err = r.CheckStart(s.Limit, s.CPU); err != nil {
			return err
		}
		if err = instances.ProbeGame(s.Game); err != nil {
			return err
		}
		if err = instances.CheckVoice(s.Root(), s); err != nil {
			return err
		}
		if _, err = instances.ControlService(ctx, s, "start", s.Unit()); err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if err = waitMinecraft(ctx, s, time.Second, instances.Units, minecraftStatus); err != nil {
			return fmt.Errorf("partida não confirmada, confira %s e os logs antes de repetir: %w", s.Unit(), err)
		}
		fmt.Printf("%s ativo, Minecraft respondeu em 127.0.0.1:%d\n", s.Unit(), s.Game)
		return nil
	}
	const parent = "/srv/crias/minecraft"
	if err := trustedParents("/", parent); err != nil {
		return err
	}
	if err := safefs.SafeDir(parent, false); err != nil {
		return err
	}
	return instances.StageService(ctx, parent, os.Stdin, digest, func(data string, s instances.Server) error {
		p, err := buildUnitPlan(s)
		if err != nil {
			return err
		}
		if p.Confirm != *confirm {
			return errors.New("perfil do ZIP divergente da unidade revisada")
		}
		uid, gid, err := stoppedService(ctx, p)
		if err != nil {
			return err
		}
		err = publishServer(ctx, data, s.Root(), uid, gid, func() error {
			u, g, e := stoppedService(ctx, p)
			if e != nil {
				return e
			}
			if u != uid || g != gid {
				return errors.New("identidade alterada")
			}
			return nil
		})
		if err == nil {
			fmt.Println("Cópia instalada em", s.Root(), "com o serviço parado.")
		}
		return err
	})
}
