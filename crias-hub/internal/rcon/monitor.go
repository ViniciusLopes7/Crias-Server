package rcon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// Probe uses a fixed read-only command. Never print the player list.
func Probe(ctx context.Context, dir string, port int) error {
	c, e := load(dir, port, false)
	if e != nil {
		return e
	}
	reply, e := c.execute(ctx, "list")
	if e != nil {
		return e
	}
	if reply == "" {
		return errors.New("RCON sem resposta ao comando list")
	}
	return nil
}

func Chunky(ctx context.Context, dir string, port, seconds int, out io.Writer) error {
	switch seconds {
	case 0, 5, 10, 15, 20, 30, 60:
	default:
		return errors.New("intervalo inválido, use 5, 10, 15, 20, 30 ou 60 segundos")
	}
	c, e := load(dir, port, false)
	if e != nil {
		return e
	}
	return monitor(ctx, time.Duration(seconds)*time.Second, out, func() (string, error) {
		current, e := load(dir, port, false)
		if e != nil {
			return "", e
		}
		if current.password != c.password {
			return "", errors.New("configuração RCON alterada")
		}
		return current.execute(ctx, "chunky progress")
	})
}
func monitor(ctx context.Context, delay time.Duration, out io.Writer, query func() (string, error)) error {
	failures := 0
	for ctx.Err() == nil {
		result, e := query()
		if ctx.Err() != nil {
			return nil
		}
		if e != nil {
			if delay == 0 {
				return e
			}
			failures++
			if failures == 3 {
				return fmt.Errorf("monitor encerrado após três falhas: %w", e)
			}
			result = fmt.Sprintf("Consulta RCON falhou (%d/3)", failures)
		} else {
			failures = 0
		}
		if _, e = fmt.Fprintln(out, result); e != nil {
			return e
		}
		if delay == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
	}
	return nil
}
