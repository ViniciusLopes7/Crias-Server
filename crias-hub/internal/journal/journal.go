// Package journal reads game service logs without a shell or pager.
package journal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var alert = regexp.MustCompile("(?i)WARN|ERROR|Exception|OutOfMemory|oom-kill|Killed process|timed out|Cannot start")
var game = regexp.MustCompile("^(minecraft(@[a-z][a-z0-9-]{0,23})?|terraria)[.]service$")

func GameUnit(unit string) bool { return game.MatchString(unit) }

func arguments(unit, mode string) ([]string, error) {
	if !GameUnit(unit) {
		return nil, errors.New("serviço de jogo inválido")
	}
	args := []string{"--no-pager", "-o", "short-iso", "-u", unit, "-n"}
	switch mode {
	case "recent":
		return append(args, "150"), nil
	case "boot":
		return append(args, "200", "-b"), nil
	case "alerts":
		return append(args, "400"), nil
	case "follow":
		return append(args, "80", "-f"), nil
	default:
		return nil, errors.New("use recent, boot, alerts ou follow")
	}
}

// Filter incrementally. Even a long follow session retains at most one line.
func copyLines(dst io.Writer, src io.Reader, alerts bool) (int, error) {
	scan := bufio.NewScanner(src)
	scan.Buffer(make([]byte, 4096), 1024*1024)
	count := 0
	for scan.Scan() {
		line := strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
				return ' '
			}
			return r
		}, scan.Text())
		if alerts && !alert.MatchString(line) {
			continue
		}
		if _, err := fmt.Fprintln(dst, line); err != nil {
			return count, err
		}
		count++
	}
	return count, scan.Err()
}

func Read(ctx context.Context, unit, mode string, out, diag io.Writer) error {
	args, err := arguments(unit, mode)
	if err != nil {
		return err
	}
	var cancel context.CancelFunc
	if mode != "follow" {
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/journalctl", args...)
	cmd.Env = []string{"LC_ALL=C.UTF-8", "SYSTEMD_COLORS=0"}
	cmd.Stderr = diag
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	count, readErr := copyLines(out, pipe, mode == "alerts")
	if readErr != nil {
		_ = cmd.Process.Kill()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		if mode == "follow" && errors.Is(ctx.Err(), context.Canceled) {
			return nil
		}
		return ctx.Err()
	}
	if readErr != nil {
		return readErr
	}
	if err != nil {
		return fmt.Errorf("journalctl %s: %w", unit, err)
	}
	if mode == "alerts" && count == 0 {
		_, err = fmt.Fprintln(out, "Nenhum alerta nas mensagens acessíveis desta unidade.")
	}
	return err
}
