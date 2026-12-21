// Package gameadmin reads game configuration and local Linux socket tables.
// It neither starts services nor opens network connections.
package gameadmin

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

func open(dir, game string) (*os.Root, error) {
	if game != "minecraft" && game != "terraria" {
		return nil, errors.New("jogo inválido")
	}
	if !filepath.IsAbs(dir) || dir == "/" {
		return nil, errors.New("use diretório absoluto do servidor")
	}
	if e := safefs.SafeDir(dir, false); e != nil {
		return nil, e
	}
	return os.OpenRoot(dir)
}

func setting(root *os.Root, game, key, fallback string) (string, error) {
	name := "server.properties"
	if game == "terraria" {
		name = "config/serverconfig.txt"
	}
	values := map[string]string{key: fallback}
	err := readSettings(root, name, values, game == "minecraft")
	return values[key], err
}

func readSettings(root *os.Root, name string, values map[string]string, java bool) error {
	st, e := root.Lstat(name)
	if e != nil {
		return e
	}
	if !st.Mode().IsRegular() {
		return errors.New("configuração inválida")
	}
	f, e := root.Open(name)
	if e != nil {
		return e
	}
	defer f.Close()
	data, e := safefs.Bounded(f, 1<<20)
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	for _, s := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(s)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if java && (strings.Contains(k, "\\") || strings.HasSuffix(line, "\\") || strings.Contains(line, "\r")) {
			return errors.New("propriedade ambígua")
		}
		if _, wanted := values[k]; !wanted {
			if i := strings.IndexAny(k, " :\t\f"); i >= 0 {
				if _, wanted = values[k[:i]]; wanted {
					return errors.New("use chave=valor")
				}
			}
			continue
		}
		if !ok || seen[k] {
			return fmt.Errorf("confira %s", k)
		}
		values[k] = strings.TrimSpace(v)
		seen[k] = true
	}
	return nil
}

func Port(dir, game string) (int, error) {
	root, e := open(dir, game)
	if e != nil {
		return 0, e
	}
	defer root.Close()
	key, fallback := "server-port", "25565"
	if game == "terraria" {
		key, fallback = "port", "7777"
	}
	v, e := setting(root, game, key, fallback)
	if e != nil {
		return 0, e
	}
	n, e := strconv.Atoi(v)
	if e != nil || n < 1 || n > 65535 || strconv.Itoa(n) != v {
		return 0, errors.New("porta de jogo inválida")
	}
	return n, nil
}

func Listening(proc fs.FS, port int) (bool, error) {
	return socket(proc, port, "tcp", "0A")
}
func socket(proc fs.FS, port int, proto, state string) (bool, error) {
	for _, name := range []string{"net/" + proto, "net/" + proto + "6"} {
		f, e := proc.Open(name)
		if strings.HasSuffix(name, "6") && errors.Is(e, fs.ErrNotExist) {
			continue
		}
		if e != nil {
			return false, e
		}
		ok, e := listening(f, port, state)
		f.Close()
		if e != nil || ok {
			return ok, e
		}
	}
	return false, nil
}

func listening(r io.Reader, port int, state string) (bool, error) {
	s := bufio.NewScanner(r)
	if !s.Scan() || !strings.Contains(s.Text(), "local_address") {
		return false, errors.New("tabela de sockets indisponível")
	}
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) < 4 || fields[3] != state {
			continue
		}
		_, raw, ok := strings.Cut(fields[1], ":")
		n, e := strconv.ParseUint(raw, 16, 16)
		if ok && e == nil && int(n) == port {
			return true, nil
		}
	}
	return false, s.Err()
}

type Entry struct {
	Name      string
	Directory bool
	Bytes     int64
}

func Files(dir, game, area string) ([]Entry, error) {
	root, e := open(dir, game)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	name, e := areaName(root, dir, game, area)
	if e != nil {
		return nil, e
	}
	d, e := root.Open(name)
	if e != nil {
		return nil, e
	}
	defer d.Close()
	entries, e := d.ReadDir(10001)
	if e != nil && e != io.EOF {
		return nil, e
	}
	if len(entries) > 10000 {
		return nil, errors.New("área excede 10000 entradas")
	}
	result := make([]Entry, 0, len(entries))
	for _, item := range entries {
		info, e := item.Info()
		if e != nil {
			return nil, e
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		result = append(result, Entry{info.Name(), info.IsDir(), info.Size()})
	}
	slices.SortFunc(result, func(a, b Entry) int { return strings.Compare(a.Name, b.Name) })
	return result, nil
}

type VoiceReport struct {
	Port            int
	BoundUDP        bool
	JarDetected     bool
	BindAddress     string
	VoiceHost       string
	MaxDistance     string
	WhisperDistance string
}

func Voice(dir string, proc fs.FS) (VoiceReport, error) {
	var r VoiceReport
	root, e := open(dir, "minecraft")
	if e != nil {
		return r, e
	}
	defer root.Close()
	for _, path := range []string{"config", "config/voicechat"} {
		st, e := root.Lstat(path)
		if e != nil {
			return r, e
		}
		if !st.IsDir() {
			return r, errors.New("diretório de voz inválido")
		}
	}
	const conf = "config/voicechat/voicechat-server.properties"
	values := map[string]string{"port": "24454", "bind_address": "", "voice_host": "", "max_voice_distance": "48", "whisper_distance": "24"}
	e = readSettings(root, conf, values, true)
	v := values["port"]
	if e != nil {
		return r, e
	}
	if v == "-1" {
		r.Port, e = Port(dir, "minecraft")
	} else {
		r.Port, e = strconv.Atoi(v)
	}
	if e != nil || r.Port < 1 || r.Port > 65535 {
		return r, errors.New("porta de voz inválida")
	}
	r.BindAddress = values["bind_address"]
	r.VoiceHost = values["voice_host"]
	r.MaxDistance = values["max_voice_distance"]
	r.WhisperDistance = values["whisper_distance"]
	entries, e := Files(dir, "minecraft", "mods")
	if e != nil && !os.IsNotExist(e) {
		return r, e
	}
	for _, entry := range entries {
		n := strings.ToLower(entry.Name)
		if !entry.Directory && strings.HasSuffix(n, ".jar") && strings.Contains(n, "voicechat") {
			r.JarDetected = true
			break
		}
	}
	r.BoundUDP, e = socket(proc, r.Port, "udp", "07")
	return r, e
}

func areaName(root *os.Root, dir, game, area string) (string, error) {
	var e error
	name := area
	switch area {
	case "root":
		name = "."
	case "mods":
		if game == "terraria" {
			name = "Mods"
		}
	case "world":
		if game == "terraria" {
			name, e = TerrariaWorldDir(root, dir)
			if e != nil {
				return "", e
			}
		} else {
			name, e = setting(root, game, "level-name", "world")
			if e != nil {
				return "", e
			}
			if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
				return "", errors.New("nome de mundo inválido")
			}
		}
	case "logs", "config", "backups":
	default:
		return "", errors.New("área desconhecida")
	}
	st, e := root.Lstat(name)
	if e != nil {
		return "", e
	}
	if !st.IsDir() {
		return "", errors.New("área não é diretório ou é link")
	}
	return name, nil
}
func Area(dir, game, area string) (string, error) {
	root, e := open(dir, game)
	if e != nil {
		return "", e
	}
	defer root.Close()
	name, e := areaName(root, dir, game, area)
	if e != nil {
		return "", e
	}
	path := filepath.Join(dir, name)
	return path, safefs.SafeDir(path, false)
}
