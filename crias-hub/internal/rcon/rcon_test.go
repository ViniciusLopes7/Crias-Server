package rcon

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const base = "server-ip=127.0.0.1\nrcon.port=25575\nenable-rcon=false\nlevel-name=alpha\n"

func TestSetup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "server.properties")
	if e := os.WriteFile(path, []byte(base), 0644); e != nil {
		t.Fatal(e)
	}
	if _, e := load(dir, 25575, false); e == nil {
		t.Fatal("disabled")
	}
	if e := Setup(dir, 25575); e != nil {
		t.Fatal(e)
	}
	c, e := load(dir, 25575, false)
	if e != nil || len(c.password) != 64 {
		t.Fatal(e)
	}
	a, _ := os.ReadFile(path)
	st, _ := os.Stat(path)
	if !strings.Contains(string(a), "level-name=alpha") || st.Mode().Perm() != 0600 {
		t.Fatal("permissions or lost data")
	}
	if e = Setup(dir, 25575); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(path)
	if !bytes.Equal(a, b) {
		t.Fatal("changed")
	}
	if e = os.Chmod(path, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = load(dir, 25575, false); e == nil {
		t.Fatal("public password")
	}
	if e = os.Rename(path, path+".orig"); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(path+".orig", path); e != nil {
		t.Fatal(e)
	}
	if Setup(dir, 25575) == nil {
		t.Fatal("symlink")
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{strings.Replace(base, "127.0.0.1", "0.0.0.0", 1), base + "rcon.port=25575", base + "server-port=25575", base + "rcon.password=secret x", base + "server\\-ip=localhost", base + "key=x\\\nmore=1"} {
		if _, e := parse([]byte(s), 25575); e == nil || strings.Contains(e.Error(), "secret") {
			t.Fatal("unsafe config")
		}
	}
	if _, e := parse([]byte(base), 25576); e == nil {
		t.Fatal("different port")
	}
}
func frame(id, kind uint32, s string) []byte {
	b := make([]byte, len(s)+14)
	order.PutUint32(b, uint32(len(s)+10))
	order.PutUint32(b[4:], id)
	order.PutUint32(b[8:], kind)
	copy(b[12:], s)
	return b
}
func TestLocalConsole(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	port := l.Addr().(*net.TCPAddr).Port
	dir := t.TempDir()
	raw := fmt.Sprintf("server-ip=127.0.0.1\nenable-rcon=true\nrcon.port=%d\nrcon.password=secret\n", port)
	if e = os.WriteFile(filepath.Join(dir, "server.properties"), []byte(raw), 0600); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 2; i++ {
			l.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second))
			conn, e := l.Accept()
			if e != nil {
				done <- e
				return
			}
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			for j, want := range [][]byte{frame(1, 3, "secret"), frame(2, 2, []string{"save-all", "list"}[i])} {
				buf := make([]byte, len(want))
				if _, e = io.ReadFull(conn, buf); e != nil || !bytes.Equal(buf, want) {
					done <- fmt.Errorf("unexpected request %d %d", i, j)
					return
				}
				if j == 1 && i == 0 {
					conn.Close()
					break
				}
				reply := frame(1, 2, "")
				if j == 1 {
					reply = frame(2, 0, "ok\x1b[31msecret")
				}
				for _, b := range reply {
					if _, e = conn.Write([]byte{b}); e != nil {
						done <- e
						return
					}
				}
			}
		}
		done <- nil
	}()
	var out bytes.Buffer
	e = Console(context.Background(), dir, port, strings.NewReader("/save-all\nlist\nsair\n"), &out)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if e != nil || !strings.Contains(out.String(), "incerto") || !strings.Contains(out.String(), "ok") || strings.Contains(out.String(), "secret") || strings.Contains(out.String(), "\x1b") {
		t.Fatal("console", e)
	}
}

type wire struct {
	io.Reader
	io.Writer
}

func TestInvalidReplies(t *testing.T) {
	for _, b := range [][]byte{{255, 255, 255, 255}, {9, 0, 0, 0}, frame(3, 0, ""), frame(2, 2, ""), frame(2, 0, "a\x00b"), frame(2, 0, "")[:12]} {
		if _, e := exchange(wire{bytes.NewReader(b), io.Discard}, 2, 2, 0, "list"); e == nil {
			t.Fatal("invalid reply")
		}
	}
}
