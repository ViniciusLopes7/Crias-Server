package gameadmin

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

// Launch describes the exact argv passed to exec, without shell expansion.
type Launch struct {
	Mode, Directory string
	Args            []string
	Port            int
}

func TerrariaLaunch(dir string, proc fs.FS) (Launch, error) {
	var l Launch
	root, e := open(dir, "terraria")
	if e != nil {
		return l, e
	}
	defer root.Close()
	if e = safefs.SafeDir(filepath.Join(dir, "config"), false); e != nil {
		return l, e
	}
	mode, _, e := terrariaRuntime(root)
	if e != nil {
		return l, e
	}
	const config = "config/serverconfig.txt"
	v := map[string]string{"worldpath": "", "world": "", "port": "", "maxplayers": ""}
	if e = readSettings(root, config, v, false); e != nil {
		return l, e
	}
	if e = (Edit{Target: "terraria", Key: "maxplayers", Value: v["maxplayers"]}).validate(); e != nil {
		return l, errors.New("maxplayers deve estar entre 1 e 255")
	}
	port, e := strconv.Atoi(v["port"])
	if e != nil || port < 1 || port > 65535 || strconv.Itoa(port) != v["port"] {
		return l, errors.New("porta de jogo inválida")
	}
	// The tML caller changes directory. Require unambiguous paths in both modes.
	worlds := v["worldpath"]
	if worlds != filepath.Join(dir, "worlds") && (mode != "tml" || worlds != filepath.Join(dir, "Worlds")) {
		return l, errors.New("worldpath deve apontar para a pasta absoluta de mundos da instância")
	}
	if e = safefs.SafeDir(worlds, false); e != nil {
		return l, e
	}
	if e = unix.Access(worlds, unix.W_OK|unix.X_OK); e != nil {
		return l, e
	}
	if w := v["world"]; w != "" {
		if filepath.Dir(w) != worlds || filepath.Clean(w) != w || !strings.HasSuffix(w, ".wld") {
			return l, errors.New("world deve ser um arquivo .wld em worldpath")
		}
		st, err := os.Lstat(w)
		if err != nil && !os.IsNotExist(err) {
			return l, err
		}
		if err == nil && !st.Mode().IsRegular() {
			return l, errors.New("arquivo de mundo indireto ou inválido")
		}
	}
	l = Launch{Mode: mode, Directory: dir, Port: port}
	cfg := filepath.Join(dir, config)
	l.Args = []string{filepath.Join(dir, "TerrariaServer.bin.x86_64"), "-config", cfg}
	if l.Mode == "tml" {
		l.Directory = filepath.Join(dir, "server")
		dll := filepath.Join(l.Directory, "tModLoader.dll")
		if err := safefs.SafeDir(l.Directory, false); err != nil {
			return l, err
		}
		st, err := os.Lstat(dll)
		if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 {
			return l, errors.New("tModLoader.dll ausente ou insegura")
		}
		dotnet := filepath.Join(l.Directory, "dotnet/dotnet")
		if _, err = os.Lstat(dotnet); os.IsNotExist(err) {
			dotnet = "/usr/share/dotnet/dotnet"
		}
		l.Args = []string{dotnet, dll, "-server", "-config", cfg, "-steamworkshopfolder", filepath.Join(dir, "steamapps/workshop"), "-tmlsavedirectory", dir}
	}
	exe := l.Args[0]
	real, e := filepath.EvalSymlinks(exe)
	if e != nil {
		return l, e
	}
	st, e := os.Lstat(exe)
	if e != nil {
		return l, e
	}
	if real != exe || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 || unix.Access(exe, unix.X_OK) != nil {
		return l, errors.New("inicializador inseguro ou sem permissão de execução")
	}
	busy, e := Listening(proc, port)
	if e != nil {
		return l, e
	}
	if busy {
		return l, fmt.Errorf("porta TCP %d em uso", port)
	}
	return l, nil
}
