package main

import (
	"bufio"
	"bytes"
	"context"
	wire "encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

func TestMinecraftStatus(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	done := make(chan error, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			done <- e
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second))
		req := make([]byte, 22)
		if _, e = io.ReadFull(c, req); e != nil {
			done <- e
			return
		}
		if req[0] != 19 || string(req[8:17]) != "127.0.0.1" || int(wire.BigEndian.Uint16(req[17:19])) != port || !bytes.Equal(req[19:], []byte{1, 1, 0}) {
			done <- errors.New("handshake")
			return
		}
		body := []byte(`{"version":{"name":"1.21.1","protocol":767}}`)
		_, e = c.Write(append([]byte{byte(len(body) + 2), 0, byte(len(body))}, body...))
		done <- e
	}()
	if err = minecraftStatus(t.Context(), port); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{{}, {1}, {3, 0, 1, 0}, {4, 0, 2, '{', '}'}, {255, 255, 255, 1}, {3, 1, 1, 0}} {
		if parseStatus(bufio.NewReader(bytes.NewReader(raw))) == nil {
			t.Fatal(raw)
		}
	}
}

func TestReadiness(t *testing.T) {
	s := instances.Server{ID: "lab", Game: 25565}
	row := systembus.UnitReport{Unit: s.Unit(), Load: "loaded", Active: "active", Sub: "running"}
	units := func(context.Context, []instances.Server) ([]systembus.UnitReport, error) {
		return []systembus.UnitReport{row}, nil
	}
	attempts := 0
	probe := func(context.Context, int) error {
		attempts++
		if attempts == 1 {
			return errors.New("starting")
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := waitMinecraft(ctx, s, time.Millisecond, units, probe); err != nil || attempts != 2 {
		t.Fatal(err, attempts)
	}
	row.Active = "failed"
	if waitMinecraft(ctx, s, time.Millisecond, units, probe) == nil || attempts != 2 {
		t.Fatal("false positive")
	}
	cancel()
	if !errors.Is(waitMinecraft(ctx, s, time.Second, units, probe), context.Canceled) {
		t.Fatal("cancellation")
	}
}
