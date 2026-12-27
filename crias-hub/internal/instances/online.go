package instances

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

var alreadyOff = errors.New("salvamento já estava desativado, confira o console")
var serverLine = regexp.MustCompile(`^\[[0-9]{2}:[0-9]{2}:[0-9]{2}\] \[Server thread/INFO\](?: \[minecraft/(?:MinecraftServer|DedicatedServer)\])?: (.*)$`)

// Only accept complete server responses written after the command boundary.
func (p *child) command(ctx context.Context, log *os.File, cmd string, want ...string) error {
	offset, err := log.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	if _, err = io.WriteString(p.in, cmd+"\n"); err != nil {
		return err
	}
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	buf := make([]byte, 32768)
	var pending string
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s sem confirmação: %w", cmd, ctx.Err())
		case <-p.done:
			return errors.New("JVM encerrada durante backup")
		case <-tick.C:
			n, err := log.ReadAt(buf, offset)
			if err != nil && err != io.EOF {
				return err
			}
			offset += int64(n)
			pending += string(buf[:n])
			for {
				line, rest, ok := strings.Cut(pending, "\n")
				if !ok {
					break
				}
				pending = rest
				match := serverLine.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
				if match == nil {
					continue
				}
				if cmd == "save-off" && match[1] == "Saving is already turned off" {
					return alreadyOff
				}
				for _, w := range want {
					if match[1] == w {
						return nil
					}
				}
			}
			if len(pending) > 65536 {
				return errors.New("linha de log excessiva")
			}
		}
	}
}

// Resume even when the caller was cancelled. Never publish before save-on.
func (p *child) online(ctx context.Context, log *os.File, src, dst string) (digest string, err error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	defer func() {
		if errors.Is(err, alreadyOff) {
			return
		}
		resume, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if e := p.command(resume, log, "save-on", "Automatic saving is now enabled", "Saving is already turned on"); e != nil {
			err = errors.Join(fmt.Errorf("VERIFIQUE save-on no console: %w", e), err)
		}
	}()
	off, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err = p.command(off, log, "save-off", "Automatic saving is now disabled"); err != nil {
		return "", err
	}
	if err = p.command(ctx, log, "save-all flush", "Saved the game"); err != nil {
		return "", err
	}
	return copyTreeContext(ctx, src, dst, p.limits.World != "logs")
}

func (j *Java) Backup(id string) (string, error) {
	if j.Store.Entries[id] == nil {
		return "", errors.New("instância ausente")
	}
	p := j.children[id]
	if p == nil {
		return j.Store.snapshot(j.Ctx, "backup", id, "", "", nil, "")
	}
	log, err := j.log(id, os.O_RDONLY)
	if err != nil {
		return "", err
	}
	defer log.Close()
	ctx, cancel := context.WithTimeout(j.Ctx, 3*time.Minute)
	defer cancel()
	return j.Store.copySnapshot(ctx, "backup", id, "", "", nil, "", func(ctx context.Context, src, dst string) (string, error) {
		return p.online(ctx, log, src, dst)
	})
}
