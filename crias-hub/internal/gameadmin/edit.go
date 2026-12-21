package gameadmin

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

type Edit struct {
	Dir, Target, Key, Value, Undo, Confirm string
	Fields                                 map[string]string
}
type Review struct {
	File, Key, Value, Confirm, Undo string
	Applied                         bool
	Fields                          map[string]string
}

var configFiles = map[string]string{"minecraft": "server.properties", "voice": "config/voicechat/voicechat-server.properties", "terraria": "config/serverconfig.txt"}
var ranges = map[string][2]int{
	"minecraft/max-players": {1, 1000}, "minecraft/view-distance": {3, 32}, "minecraft/simulation-distance": {3, 32},
	"terraria/maxplayers": {1, 255}, "terraria/npcstream": {0, 100},
	"voice/port": {1024, 65535}, "voice/max_voice_distance": {1, 1024}, "voice/whisper_distance": {1, 1024},
}

func (q Edit) validate() error {
	if q.Target == "minecraft" && q.Key == "difficulty" {
		switch q.Value {
		case "peaceful", "easy", "normal", "hard":
			return nil
		}
	}
	limits, ok := ranges[q.Target+"/"+q.Key]
	n, e := strconv.Atoi(q.Value)
	if !ok || e != nil || strconv.Itoa(n) != q.Value || n < limits[0] || n > limits[1] {
		return errors.New("campo ou valor não permitido")
	}
	if q.Target == "voice" && q.Key == "port" {
		game, e := Port(q.Dir, "minecraft")
		if e != nil {
			return e
		}
		if n == game {
			return errors.New("porta de voz coincide com o jogo")
		}
		root, e := open(q.Dir, "minecraft")
		if e != nil {
			return e
		}
		defer root.Close()
		values := map[string]string{"enable-query": "false", "query.port": "25565"}
		if e = readSettings(root, "server.properties", values, true); e != nil {
			return e
		}
		if strings.EqualFold(values["enable-query"], "true") {
			query, err := strconv.Atoi(values["query.port"])
			if err != nil || query < 1 || query > 65535 {
				return errors.New("confira a porta Query")
			}
			if query == n {
				return errors.New("porta de voz coincide com Query")
			}
		}
		busy, err := socket(os.DirFS("/proc"), n, "udp", "07")
		if err != nil {
			return err
		}
		if busy {
			return errors.New("porta UDP já em uso")
		}
	}
	return nil
}

// Only change a single unambiguous assignment. Never echo neighboring secrets.
func patch(data []byte, key, value string) ([]byte, error) {
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, errors.New("arquivo de texto inválido")
	}
	nl := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		nl = "\r\n"
	}
	text := strings.ReplaceAll(string(data), nl, "\n")
	if strings.Contains(text, "\r") || nl == "\r\n" && bytes.Contains(bytes.ReplaceAll(data, []byte(nl), nil), []byte("\n")) {
		return nil, errors.New("quebras de linha ambíguas")
	}
	lines := strings.Split(text, "\n")
	found := false
	for i, s := range lines {
		line := strings.TrimSpace(s)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		k, _, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if strings.Contains(k, "\\") || strings.HasSuffix(line, "\\") {
			return nil, errors.New("propriedade ambígua")
		}
		if i := strings.IndexAny(k, " :\t\f"); i >= 0 && k[:i] == key {
			return nil, errors.New("use chave=valor")
		}
		if k != key {
			continue
		}
		if !ok || found {
			return nil, errors.New("campo duplicado ou inválido")
		}
		lines[i] = key + "=" + value
		found = true
	}
	if !found {
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		lines = append(lines, key+"="+value, "")
	}
	out := []byte(strings.Join(lines, nl))
	if len(out) > 1<<20 {
		return nil, errors.New("arquivo grande demais")
	}
	return out, nil
}

func privateWrite(dir string, data []byte) (string, error) {
	f, e := os.CreateTemp(dir, ".crias-edit-*")
	if e != nil {
		return "", e
	}
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}

func (q Edit) Run() (Review, error) {
	var r Review
	name, ok := configFiles[q.Target]
	if !ok || !filepath.IsAbs(q.Dir) || q.Dir == "/" || filepath.Clean(q.Dir) != q.Dir {
		return r, errors.New("alvo inválido")
	}
	if e := safefs.SafeDir(q.Dir, false); e != nil {
		return r, e
	}
	d, e := os.Open(q.Dir)
	if e != nil {
		return r, e
	}
	defer d.Close()
	if e = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return r, e
	}
	path := filepath.Join(q.Dir, name)
	parent := filepath.Dir(path)
	if e = safefs.SafeDir(parent, false); e != nil {
		return r, e
	}
	st, e := os.Lstat(path)
	if e != nil {
		return r, e
	}
	if !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) || st.Sys().(*syscall.Stat_t).Nlink != 1 || st.Mode().Perm()&0022 != 0 {
		return r, errors.New("arquivo inseguro")
	}
	before, e := safefs.Local(path, 1<<20)
	if e != nil {
		return r, e
	}
	vault := filepath.Join(q.Dir, ".crias-config")
	fingerprint := func(old, new []byte) string {
		return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%q/%x/%x", path, sha256.Sum256(old), sha256.Sum256(new)))))
	}
	var after []byte
	if q.Undo != "" {
		if len(q.Fields) != 0 || q.Key != "" || q.Value != "" || len(q.Undo) != 64 || strings.Trim(q.Undo, "0123456789abcdef") != "" {
			return r, errors.New("referência inválida")
		}
		if e = safefs.SafeDir(vault, false); e != nil {
			return r, e
		}
		after, e = safefs.Local(filepath.Join(vault, q.Undo), 1<<20)
		if e != nil || fingerprint(after, before) != q.Undo {
			return r, errors.New("cópia ou arquivo atual divergente")
		}
	} else {
		fields := q.Fields
		if len(fields) == 0 {
			fields = map[string]string{q.Key: q.Value}
		} else if q.Key != "" || q.Value != "" {
			return r, errors.New("edição ambígua")
		}
		keys := make([]string, 0, len(fields))
		for key := range fields {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		after = before
		for _, key := range keys {
			edit := Edit{Dir: q.Dir, Target: q.Target, Key: key, Value: fields[key]}
			if e = edit.validate(); e != nil {
				return r, e
			}
			after, e = patch(after, key, edit.Value)
			if e != nil {
				return r, e
			}
		}
	}
	if bytes.Equal(before, after) {
		return r, errors.New("sem alterações")
	}
	r = Review{File: name, Fields: q.Fields, Key: q.Key, Value: q.Value, Confirm: fingerprint(before, after)}
	if q.Confirm == "" {
		return r, nil
	}
	if q.Confirm != r.Confirm {
		return r, errors.New("revisão desatualizada")
	}
	if e = safefs.SafeDir(vault, true); e != nil {
		return r, e
	}
	if v, err := os.Stat(vault); err != nil || v.Mode().Perm()&0077 != 0 {
		return r, errors.New("a pasta de cópias deve ser privada")
	}
	backup := filepath.Join(vault, r.Confirm)
	tmp, e := privateWrite(vault, before)
	if e != nil {
		return r, e
	}
	defer os.Remove(tmp)
	if e = os.Link(tmp, backup); e != nil {
		if !os.IsExist(e) {
			return r, e
		}
		saved, err := safefs.Local(backup, 1<<20)
		if err != nil || !bytes.Equal(saved, before) {
			return r, errors.New("cópia anterior inválida")
		}
	}
	if e = safefs.SyncDir(vault); e != nil {
		return r, e
	}
	if e = d.Sync(); e != nil {
		return r, e
	}
	next, e := privateWrite(parent, after)
	if e != nil {
		return r, e
	}
	defer os.Remove(next)
	now, e := safefs.Local(path, 1<<20)
	if e != nil || !bytes.Equal(before, now) {
		return r, errors.New("arquivo mudou durante a edição")
	}
	if e = os.Rename(next, path); e != nil {
		return r, e
	}
	r.Applied = true
	r.Undo = r.Confirm
	r.Confirm = ""
	return r, safefs.SyncDir(parent)
}
