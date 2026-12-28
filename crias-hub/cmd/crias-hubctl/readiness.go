package main

import (
	"bufio"
	"bytes"
	"context"
	wire "encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

// Java Edition server list handshake, protocol -1, next state Status.
// Require a framed status response, not just a successful TCP connection.
func minecraftStatus(ctx context.Context, port int) error {
	return statusAt(ctx, instances.Loopback, port)
}
func statusAt(ctx context.Context, ip string, port int) error {
	addr := fmt.Sprintf("%s:%d", ip, port)
	c, err := (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "tcp4", addr)
	if err != nil {
		return err
	}
	defer c.Close()
	deadline := time.Now().Add(2 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	if err = c.SetDeadline(deadline); err != nil {
		return err
	}
	packet := []byte{byte(10 + len(ip)), 0, 255, 255, 255, 255, 15, byte(len(ip))}
	packet = append(packet, ip...)
	packet = append(packet, byte(port>>8), byte(port), 1, 1, 0)
	if _, err = c.Write(packet); err != nil {
		return err
	}
	return parseStatus(bufio.NewReader(c))
}

func parseStatus(in *bufio.Reader) error {
	size, err := wire.ReadUvarint(in)
	if err != nil || size < 3 || size > 128<<10 {
		return errors.New("tamanho de resposta inválido")
	}
	data := make([]byte, size)
	if _, err = io.ReadFull(in, data); err != nil {
		return err
	}
	r := bytes.NewReader(data[1:])
	n, err := wire.ReadUvarint(r)
	if err != nil || data[0] != 0 || n != uint64(r.Len()) {
		return errors.New("pacote de status inválido")
	}
	var status struct {
		Version struct {
			Name     string
			Protocol *int
		}
	}
	if json.Unmarshal(data[len(data)-r.Len():], &status) != nil || status.Version.Name == "" || status.Version.Protocol == nil {
		return errors.New("status Minecraft ausente")
	}
	return nil
}

func waitMinecraft(ctx context.Context, s instances.Server, interval time.Duration, units func(context.Context, []instances.Server) ([]systembus.UnitReport, error), probe func(context.Context, int) error) error {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
			rows, err := units(ctx, []instances.Server{s})
			if err != nil {
				return err
			}
			if len(rows) != 1 || rows[0].Unit != s.Unit() || rows[0].Load != "loaded" {
				return errors.New("unidade indisponível")
			}
			row := rows[0]
			if row.Active == "activating" {
				continue
			}
			if row.Active != "active" || row.Sub != "running" {
				return fmt.Errorf("estado %s/%s", row.Active, row.Sub)
			}
			if probe(ctx, s.Game) == nil {
				return ctx.Err()
			}
		}
	}
}
