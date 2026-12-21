package rcon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var order = binary.LittleEndian

func exchange(conn io.ReadWriter, id, kind, want uint32, text string) (string, error) {
	packet := make([]byte, 14+len(text))
	order.PutUint32(packet, uint32(len(packet)-4))
	order.PutUint32(packet[4:], id)
	order.PutUint32(packet[8:], kind)
	copy(packet[12:], text)
	if n, e := conn.Write(packet); e != nil {
		return "", e
	} else if n != len(packet) {
		return "", io.ErrShortWrite
	}
	var header [4]byte
	if _, e := io.ReadFull(conn, header[:]); e != nil {
		return "", e
	}
	n := order.Uint32(header[:])
	if n < 10 || n > 65536 {
		return "", errors.New("tamanho RCON inválido")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(conn, b); e != nil {
		return "", e
	}
	if order.Uint32(b) != id || order.Uint32(b[4:]) != want || b[n-1] != 0 || b[n-2] != 0 || bytes.IndexByte(b[8:n-2], 0) >= 0 {
		return "", errors.New("resposta RCON inválida")
	}
	return string(b[8 : n-2]), nil
}

func (c config) execute(ctx context.Context, line string) (string, error) {
	if len(line) == 0 || len(line) > 1446 || strings.IndexFunc(line, unicode.IsControl) >= 0 {
		return "", errors.New("comando inválido ou longo demais")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, e := (&net.Dialer{}).DialContext(ctx, "tcp4", "127.0.0.1:"+strconv.Itoa(c.port))
	if e != nil {
		return "", e
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if e = conn.SetDeadline(deadline); e != nil {
		return "", e
	}
	if _, e = exchange(conn, 1, 3, 2, c.password); e != nil {
		return "", errors.New("falha na autenticação RCON")
	}
	reply, e := exchange(conn, 2, 2, 0, line)
	if e != nil {
		return "", errors.New("resultado incerto, confira os logs antes de repetir")
	}
	clean := strings.Map(func(r rune) rune {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Cf, r)) {
			return ' '
		}
		return r
	}, strings.ReplaceAll(reply, c.password, "[oculto]"))
	if len(reply) >= 4096 {
		clean += "\n[Resposta possivelmente parcial. Consulte os logs.]"
	}
	return clean, nil
}

func Console(ctx context.Context, dir string, port int, in io.Reader, out io.Writer) error {
	c, e := load(dir, port, false)
	if e != nil {
		return e
	}
	scanner := bufio.NewScanner(in)
	fmt.Fprintf(out, "Minecraft local | %s | porta %d | sair para encerrar\n", strconv.Quote(dir), port)
	failures := 0
	for {
		fmt.Fprint(out, "minecraft> ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		switch line {
		case "sair", "exit", "quit", "q":
			return nil
		case "":
			continue
		}
		current, e := load(dir, port, false)
		if e != nil {
			return e
		}
		if current.password != c.password {
			return errors.New("configuração alterada, reabra o console")
		}
		result, e := c.execute(ctx, strings.TrimPrefix(line, "/"))
		if e != nil {
			failures++
			fmt.Fprintln(out, e)
			if failures >= 3 {
				return errors.New("console encerrado após três falhas")
			}
			continue
		}
		failures = 0
		fmt.Fprintln(out, result)
	}
}
