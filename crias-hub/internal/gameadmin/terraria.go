package gameadmin

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
)

type TerrariaPlan struct {
	Mode        string
	IncludeMods bool
	Output      string
	Keep        int
	Archive     string
}

// Read only recognized runtime flags. Never source runtime.env.
func terrariaRuntime(root *os.Root) (string, string, error) {
	v := map[string]string{"TERRARIA_USE_TMODLOADER": "", "BACKUP_INCLUDE_MODS": "true"}
	if err := readSettings(root, "runtime.env", v, false); err != nil && !os.IsNotExist(err) {
		return "", "", err
	}
	for key, value := range v {
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		v[key] = strings.ToLower(value)
	}
	mode := "vanilla"
	switch v["TERRARIA_USE_TMODLOADER"] {
	case "true":
		mode = "tml"
	case "false":
	case "":
		st, e := root.Lstat("server/tModLoader.dll")
		if e != nil && !os.IsNotExist(e) {
			return "", "", e
		}
		if e == nil && st.Mode().IsRegular() {
			mode = "tml"
		}
	default:
		return "", "", errors.New("TERRARIA_USE_TMODLOADER inválido")
	}
	return mode, v["BACKUP_INCLUDE_MODS"], nil
}

func terrariaPlan(root *os.Root, dir string, noMods bool) (TerrariaPlan, error) {
	mode, include, e := terrariaRuntime(root)
	if e != nil {
		return TerrariaPlan{}, e
	}
	plan := TerrariaPlan{Mode: mode}
	switch include {
	case "true", "yes", "1", "on":
		plan.IncludeMods = plan.Mode == "tml" && !noMods
	case "false", "no", "0", "off":
	default:
		return plan, errors.New("BACKUP_INCLUDE_MODS inválido")
	}
	props := map[string]string{"worldpath": "", "world": ""}
	if e := readSettings(root, "config/serverconfig.txt", props, false); e != nil {
		return plan, e
	}
	for key, value := range props {
		if value == "" {
			continue
		}
		if !filepath.IsAbs(value) {
			value = filepath.Join(dir, value)
		}
		value = filepath.Clean(value)
		if key == "world" {
			value = filepath.Dir(value)
		}
		if value != filepath.Join(dir, "worlds") && (plan.Mode != "tml" || value != filepath.Join(dir, "Worlds")) {
			return plan, errors.New("mundo configurado fora das pastas cobertas")
		}
	}
	return plan, nil
}

func TerrariaBackup(ctx context.Context, dir, out string, keep int, noMods bool) (TerrariaPlan, error) {
	var p TerrariaPlan
	if keep < 1 || keep > 365 || !filepath.IsAbs(out) || filepath.Clean(out) != out || out == "/" || strings.HasPrefix(out+"/", dir+"/") || strings.HasPrefix(dir+"/", out+"/") {
		return p, errors.New("use pasta externa absoluta e retenção de 1 a 365")
	}
	root, e := open(dir, "terraria")
	if e != nil {
		return p, e
	}
	defer root.Close()
	if e = safefs.SafeDir(out, false); e != nil {
		return p, e
	}
	if st, err := os.Stat(out); err != nil || st.Mode().Perm()&0077 != 0 {
		return p, errors.New("destino exige pasta privada 0700")
	}
	d, e := root.Open(".")
	if e != nil {
		return p, e
	}
	defer d.Close()
	if e = syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return p, e
	}
	p, e = terrariaPlan(root, dir, noMods)
	if e != nil {
		return p, e
	}
	p.Keep = keep
	p.Output = out
	layout := worldzip.Layout{Terraria: true, Modded: p.Mode == "tml", IncludeMods: p.IncludeMods}
	tmp, e := os.CreateTemp(out, ".crias-tt-*")
	if e != nil {
		return p, e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if e = layout.Write(ctx, dir, tmp); e != nil {
		return p, e
	}
	if e = tmp.Sync(); e != nil {
		return p, e
	}
	if e = tmp.Close(); e != nil {
		return p, e
	}
	vault := worldzip.Vault{Dir: dir, Output: out, Keep: keep}
	p.Archive, e = vault.Publish(ctx, tmp.Name(), p.Mode, true)
	return p, e
}

func TerrariaWorldDir(root *os.Root, dir string) (string, error) {
	p, e := terrariaPlan(root, dir, false)
	if e != nil && !errors.Is(e, fs.ErrNotExist) {
		return "", e
	}
	if p.Mode == "tml" {
		return "Worlds", nil
	}
	if e != nil {
		if _, err := root.Lstat("worlds"); os.IsNotExist(err) {
			return "Worlds", nil
		}
	}
	return "worlds", nil
}

// TerrariaOverview reads only display fields. It must work even while the
// server already owns the port, without invoking the launch preflight.
func TerrariaOverview(dir string) (mode, world, port, players string, err error) {
	root, e := open(dir, "terraria")
	if e != nil {
		err = e
		return
	}
	defer root.Close()
	mode, _, err = terrariaRuntime(root)
	if err != nil {
		return
	}
	fields := map[string]string{"world": "", "port": "", "maxplayers": ""}
	if err = readSettings(root, "config/serverconfig.txt", fields, false); err != nil {
		return
	}
	world = filepath.Base(fields["world"])
	if fields["world"] == "" {
		world = "a definir"
	}
	port, players = fields["port"], fields["maxplayers"]
	return
}
