package rcon

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
)

type command func(context.Context, string) (string, error)

func resume(d *os.File, marker string, run command) error {
	reply, err := run(context.Background(), "save-on")
	if err != nil || reply != "Automatic saving is now enabled" && reply != "Saving is already turned on" {
		return errors.New("save-on sem confirmação, verifique o servidor e execute backup-resume")
	}
	if err = os.Remove(marker); err != nil {
		return err
	}
	return d.Sync()
}

func paused(ctx context.Context, d *os.File, marker string, run command, copyWorld func(context.Context) error) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = os.Mkdir(marker, 0700); err != nil {
		return err
	}
	if err = d.Sync(); err != nil {
		return err
	}
	reply, e := run(ctx, "save-off")
	if e == nil && reply == "Saving is already turned off" {
		return errors.Join(errors.New("salvamento já estava desativado, estado preservado"), os.Remove(marker), d.Sync())
	}
	// Even a lost reply can mean the command was executed.
	defer func() { err = errors.Join(err, resume(d, marker, run)) }()
	if e != nil || reply != "Automatic saving is now disabled" {
		return errors.Join(errors.New("save-off sem confirmação"), e)
	}
	reply, e = run(ctx, "save-all flush")
	if e != nil || !strings.HasSuffix(reply, "Saved the game") {
		return errors.Join(errors.New("gravação não confirmada"), e)
	}
	return copyWorld(ctx)
}

type Backup struct {
	Dir, Output string
	Port, Keep  int
}

func (b Backup) Run(ctx context.Context, recoverOnly bool) (string, error) {
	if !filepath.IsAbs(b.Dir) || b.Dir == "/" {
		return "", errors.New("use diretório absoluto do servidor")
	}
	if err := safefs.SafeDir(b.Dir, false); err != nil {
		return "", err
	}
	d, err := os.Open(b.Dir)
	if err != nil {
		return "", err
	}
	defer d.Close()
	if err = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", err
	}
	c, err := lockedConfig(d, b.Port, false)
	if err != nil {
		return "", err
	}
	marker := filepath.Join(b.Dir, fmt.Sprintf(".crias-save-off-%d", b.Port))
	if st, e := os.Lstat(marker); e == nil {
		if !st.IsDir() {
			return "", errors.New("marcador inválido")
		}
		if err = resume(d, marker, c.execute); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(e) {
		return "", e
	}
	if recoverOnly {
		return "sem retomada pendente", nil
	}
	if b.Keep < 1 || b.Keep > 365 || !filepath.IsAbs(b.Output) || strings.HasPrefix(b.Output+"/", b.Dir+"/") || strings.HasPrefix(b.Dir+"/", b.Output+"/") {
		return "", errors.New("use destino externo absoluto e retenção de 1 a 365")
	}
	if err = safefs.SafeDir(b.Output, false); err != nil {
		return "", err
	}
	st, err := os.Stat(b.Output)
	if err != nil || st.Mode().Perm()&0077 != 0 {
		return "", errors.New("destino exige pasta privada 0700")
	}
	if !worldzip.WorldName.MatchString(c.world) {
		return "", errors.New("nome de mundo incompatível")
	}
	tmp, err := os.CreateTemp(b.Output, ".crias-part-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	limited, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	err = paused(limited, d, marker, c.execute, func(ctx context.Context) error { return writeWorld(ctx, b.Dir, c.world, tmp) })
	if err != nil {
		return "", err
	}
	if err = tmp.Sync(); err != nil {
		return "", err
	}
	if err = tmp.Close(); err != nil {
		return "", err
	}
	return b.publish(ctx, tmp.Name(), c.world)
}
