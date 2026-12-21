// Package rcon implements the local Minecraft administrative console.
package rcon

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

type config struct {
	world    string
	password string
	port     int
	enabled  bool
	keep     []string
}

func parse(raw []byte, port int) (config, error) {
	var c config
	values := map[string]string{"level-name": "world", "server-port": "25565", "server-ip": "", "enable-rcon": "false", "rcon.password": "", "rcon.port": "25575"}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n"), "\n") {
		t := strings.TrimLeft(line, " \t\f")
		if strings.ContainsAny(line, "\r\x00") {
			return c, errors.New("propriedades inválidas")
		}
		if t == "" || t[0] == '#' || t[0] == '!' {
			c.keep = append(c.keep, line)
			continue
		}
		k := t
		if i := strings.IndexAny(t, "= :\t\f"); i >= 0 {
			k = t[:i]
		}
		if strings.Contains(k, "\\") || strings.HasSuffix(line, "\\") {
			return c, errors.New("propriedade ambígua")
		}
		if _, ok := values[k]; ok {
			if seen[k] || !strings.HasPrefix(line, k+"=") {
				return c, errors.New("propriedade repetida ou ambígua")
			}
			seen[k] = true
			values[k] = line[len(k)+1:]
			if k == "enable-rcon" || strings.HasPrefix(k, "rcon.") {
				continue
			}
		}
		c.keep = append(c.keep, line)
	}
	if values["server-ip"] != "127.0.0.1" {
		return c, errors.New("console local exige server-ip=127.0.0.1")
	}
	game, e := strconv.Atoi(values["server-port"])
	if e != nil || game < 1 || game > 65535 || port < 1024 || port > 65535 || game == port || values["rcon.port"] != strconv.Itoa(port) {
		return c, errors.New("confira porta RCON e porta do jogo")
	}
	c.world = values["level-name"]
	c.port = port
	c.enabled = values["enable-rcon"] == "true"
	c.password = values["rcon.password"]
	if len(c.password) > 512 || strings.Contains(c.password, "\\") {
		return c, errors.New("formato de senha incompatível")
	}
	for _, r := range c.password {
		if r < 33 || r > 126 {
			return c, errors.New("senha exige ASCII sem espaços")
		}
	}
	return c, nil
}

func load(dir string, port int, setup bool) (config, error) {
	var empty config
	if !filepath.IsAbs(dir) {
		return empty, errors.New("use caminho absoluto")
	}
	if e := safefs.SafeDir(dir, false); e != nil {
		return empty, e
	}
	d, e := os.Open(dir)
	if e != nil {
		return empty, e
	}
	defer d.Close()
	if e = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return empty, e
	}
	return lockedConfig(d, port, setup)
}
func lockedConfig(d *os.File, port int, setup bool) (config, error) {
	var empty config
	dir := d.Name()
	path := filepath.Join(dir, "server.properties")
	st, e := os.Lstat(path)
	if e != nil {
		return empty, e
	}
	if !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) || st.Sys().(*syscall.Stat_t).Nlink != 1 {
		return empty, errors.New("arquivo de configuração inseguro")
	}
	raw, e := safefs.Local(path, 1<<20)
	if e != nil {
		return empty, e
	}
	c, e := parse(raw, port)
	if e != nil {
		return empty, e
	}
	if st.Mode().Perm()&0077 != 0 && c.password != "" {
		return empty, errors.New("proteja server.properties com modo 0600 antes de usar a senha")
	}
	if c.enabled && c.password != "" {
		return c, nil
	}
	if !setup {
		return empty, errors.New("RCON desativado ou sem senha")
	}
	if c.password == "" {
		var b [32]byte
		if _, e = rand.Read(b[:]); e != nil {
			return empty, e
		}
		c.password = hex.EncodeToString(b[:])
	}
	tmp, e := os.CreateTemp(dir, ".console-*")
	if e != nil {
		return empty, e
	}
	defer os.Remove(tmp.Name())
	data := strings.Join(c.keep, "\n") + fmt.Sprintf("\nenable-rcon=true\nrcon.port=%d\nrcon.password=%s\n", port, c.password)
	if len(data) > 1<<20 {
		tmp.Close()
		return empty, errors.New("configuração grande demais")
	}
	if _, e = tmp.WriteString(data); e == nil {
		e = tmp.Sync()
	}
	closeErr := tmp.Close()
	if e != nil || closeErr != nil {
		return empty, errors.Join(e, closeErr)
	}
	now, e := safefs.Local(path, 1<<20)
	if e != nil || !bytes.Equal(raw, now) {
		return empty, errors.New("configuração mudou durante a preparação")
	}
	if e = os.Rename(tmp.Name(), path); e != nil {
		return empty, e
	}
	c.enabled = true
	return c, d.Sync()
}

func Setup(dir string, port int) error { _, e := load(dir, port, true); return e }
