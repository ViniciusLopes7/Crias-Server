package provision

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

type GameSpec struct {
	Loader           string `json:",omitempty"`
	LoaderVersion    string `json:",omitempty"`
	InstallerVersion string `json:",omitempty"`

	Game, Version, File, SHA256, Output string
	Port                                int
	Build                               string `json:",omitempty"`
}
type InstallReport struct {
	Pack *PackReport `json:",omitempty"`
	GameSpec
	Java, Players, HeapMiB int
	Applied                bool
	URL                    string `json:",omitempty"`
}

// InstallVanilla validates a single immutable snapshot. No network, execution
// of package contents, service changes or replacement of an existing world.
func InstallVanilla(spec GameSpec, h instances.Hardware, apply bool) (InstallReport, error) {
	if spec.Loader != "" || spec.LoaderVersion != "" || spec.InstallerVersion != "" {
		return InstallReport{}, errors.New("loaders exigem -official")
	}
	if spec.Build != "" || spec.SHA256 == "" {
		return InstallReport{}, errors.New("pacote local requer SHA-256 e não aceita -build")
	}
	return installGame(context.Background(), spec, h, apply, func(*InstallReport) ([]byte, error) { return safefs.Local(spec.File, packageLimit) })
}

func installGame(ctx context.Context, spec GameSpec, h instances.Hardware, apply bool, load func(*InstallReport) ([]byte, error)) (InstallReport, error) {
	return stageGame(ctx, spec, h, apply, nil, load)
}
func stageGame(ctx context.Context, spec GameSpec, h instances.Hardware, apply bool, pack *serverPack, load func(*InstallReport) ([]byte, error)) (InstallReport, error) {
	r := InstallReport{GameSpec: spec}
	if pack != nil {
		r.Pack = &pack.report
	}
	if apply && len(spec.SHA256) != 64 {
		return r, errors.New("para aplicar, informe o SHA-256 confirmado")
	}
	dest := spec.Output
	if !filepath.IsAbs(dest) || dest == "/" || filepath.Clean(dest) != dest || strings.ContainsAny(dest, "\r\n\x00") {
		return r, errors.New("use destino absoluto novo")
	}
	parent := filepath.Dir(dest)
	if e := safefs.SafeDir(parent, false); e != nil {
		return r, e
	}
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return r, errors.New("destino existente ou inacessível")
	}
	switch spec.Game {
	case "minecraft":
		major, e := instances.RecommendedJava(spec.Version)
		if e != nil {
			return r, e
		}
		r.Java = major
		r.HeapMiB = min(2048, h.MemoryMiB/2)
		if r.HeapMiB < 512 {
			return r, errors.New("memória insuficiente para o perfil inicial")
		}
		r.Players = h.MinecraftPlayers
		if r.Port == 0 {
			r.Port = 25565
		}
	case "terraria":
		if spec.Version != "" {
			return r, errors.New("-version é exclusivo do Minecraft")
		}
		r.Players = h.TerrariaPlayers
		if r.Port == 0 {
			r.Port = 7777
		}
	default:
		return r, errors.New("use minecraft ou terraria")
	}
	if r.Port < 1024 || r.Port > 65535 {
		return r, errors.New("porta fora de 1024 a 65535")
	}
	data, e := load(&r)
	if e != nil {
		return r, e
	}
	r.SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	if spec.SHA256 != "" && r.SHA256 != spec.SHA256 {
		return r, errors.New("SHA-256 divergente")
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return r, e
	}
	if len(z.File) > 20000 {
		return r, errors.New("muitas entradas no pacote")
	}
	var stage string
	if apply {
		stage, e = os.MkdirTemp(parent, ".game-install-")
		if e != nil {
			return r, e
		}
		defer os.RemoveAll(stage)
	}
	if r.Game == "minecraft" {
		e = minecraftJar(z)
		if e == nil && spec.Loader != "" {
			e = loaderProfile(spec, z)
		}
		if e == nil && apply {
			jar, err := installLoader(ctx, r, stage, data)
			if err != nil {
				return r, err
			}
			loader := spec.Loader
			if loader == "" {
				loader = "vanilla"
			}
			runtime := fmt.Sprintf("MINECRAFT_VERSION=%s\nMINECRAFT_LOADER=%s\nSERVER_JAR=%s\nMIN_RAM=512M\nMAX_RAM=%dM\nNATIVE_OVERHEAD_MB=512\n", r.Version, loader, jar, r.HeapMiB)
			props := fmt.Sprintf("server-ip=127.0.0.1\nserver-port=%d\nonline-mode=true\nenable-rcon=false\nenable-query=false\nlevel-name=world\nmax-players=%d\nview-distance=%d\nsimulation-distance=%d\n", r.Port, r.Players, h.ViewDistance, h.SimulationDistance)
			for name, b := range map[string][]byte{"runtime.env": []byte(runtime), "server.properties": []byte(props), "eula.txt": []byte("eula=false\n")} {
				if e = os.WriteFile(filepath.Join(stage, name), b, 0600); e != nil {
					return r, e
				}
			}
		}
	} else {
		e = terrariaLinux(z, stage)
		if e == nil && apply {
			for _, name := range []string{"config", "worlds"} {
				if e = os.Mkdir(filepath.Join(stage, name), 0700); e != nil {
					return r, e
				}
			}
			worlds := filepath.Join(dest, "worlds")
			cfg := fmt.Sprintf("worldpath=%s\nworld=%s/world.wld\nworldname=world\nautocreate=1\nport=%d\nmaxplayers=%d\nnpcstream=%d\nsecure=1\nupnp=0\npassword=%s\n", worlds, worlds, r.Port, r.Players, h.TerrariaNPCStream, rand.Text())
			if e = os.WriteFile(filepath.Join(stage, "config/serverconfig.txt"), []byte(cfg), 0600); e != nil {
				return r, e
			}
			e = os.WriteFile(filepath.Join(stage, "runtime.env"), []byte("TERRARIA_USE_TMODLOADER=false\n"), 0600)
		}
	}
	if e != nil || !apply {
		return r, e
	}
	if pack != nil {
		if e = pack.write(ctx, stage, officialSource{}); e != nil {
			return r, e
		}
	}
	if e = ctx.Err(); e != nil {
		return r, e
	}
	if e = syncInstall(stage); e != nil {
		return r, e
	}
	if e = unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE); e != nil {
		return r, e
	}
	r.Applied = true
	return r, safefs.SyncDir(parent)
}

func minecraftJar(z *zip.Reader) error {
	var manifest *zip.File
	remaining := uint64(512 << 20)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || f.UncompressedSize64 > remaining {
			return errors.New("entrada JAR inválida ou excessiva")
		}
		remaining -= f.UncompressedSize64
		if f.Name == "META-INF/MANIFEST.MF" {
			if manifest != nil || !f.Mode().IsRegular() {
				return errors.New("manifesto JAR ambíguo")
			}
			manifest = f
		} else {
			src, e := f.Open()
			if e != nil {
				return e
			}
			_, e = io.Copy(io.Discard, src)
			if e = errors.Join(e, src.Close()); e != nil {
				return e
			}
		}
	}
	if manifest == nil {
		return errors.New("manifesto JAR ausente")
	}
	src, e := manifest.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	b, e := safefs.Bounded(src, 1<<20)
	if e != nil {
		return e
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if line == "" {
			break
		}
		k, v, _ := strings.Cut(line, ": ")
		if strings.EqualFold(k, "Main-Class") && strings.TrimSpace(v) != "" {
			return nil
		}
	}
	return errors.New("JAR sem Main-Class")
}

func terrariaLinux(z *zip.Reader, stage string) error {
	const exe = "TerrariaServer.bin.x86_64"
	var main *zip.File
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\x00\r\n") {
			return errors.New("caminho inválido no ZIP")
		}
		if path.Base(name) == exe {
			if main != nil || !f.Mode().IsRegular() {
				return errors.New("executável Terraria ambíguo")
			}
			main = f
		}
	}
	if main == nil {
		return errors.New("binário Linux ausente")
	}
	prefix := strings.TrimSuffix(main.Name, exe)
	seen := map[string]bool{}
	dirs := map[string]bool{}
	remaining := uint64(512 << 20)
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, prefix)
		if !ok || name == "" || f.FileInfo().IsDir() {
			continue
		}
		top, _, _ := strings.Cut(name, "/")
		if !f.Mode().IsRegular() || seen[name] || dirs[name] || top == "runtime.env" || top == "worlds" || top == "config" || f.UncompressedSize64 > remaining {
			return errors.New("entrada Terraria inválida ou excessiva")
		}
		for d := path.Dir(name); d != "." && !dirs[d]; d = path.Dir(d) {
			if seen[d] {
				return errors.New("conflito entre arquivo e diretório")
			}
			dirs[d] = true
		}
		seen[name] = true
		remaining -= f.UncompressedSize64
		if e := extractGameFile(f, stage, name, f == main); e != nil {
			return e
		}
	}
	return nil
}

func extractGameFile(f *zip.File, stage, name string, executable bool) error {
	src, e := f.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	var in io.Reader = src
	mode := fs.FileMode(0600)
	if executable {
		var header [64]byte
		if _, e = io.ReadFull(src, header[:]); e != nil {
			return e
		}
		kind := binary.LittleEndian.Uint16(header[16:])
		if string(header[:6]) != "\x7fELF\x02\x01" || binary.LittleEndian.Uint16(header[18:]) != 62 || (kind != 2 && kind != 3) {
			return errors.New("esperado ELF Linux x86-64")
		}
		mode = 0700
		in = io.MultiReader(bytes.NewReader(header[:]), src)
	}
	if stage == "" {
		_, e = io.Copy(io.Discard, in)
		return e
	}
	dst := filepath.Join(stage, name)
	if e = os.MkdirAll(filepath.Dir(dst), 0700); e != nil {
		return e
	}
	out, e := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	return errors.Join(e, out.Close())
}

func syncInstall(root string) error {
	var dirs []string
	e := filepath.WalkDir(root, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			dirs = append(dirs, name)
			return nil
		}
		f, e := os.Open(name)
		if e != nil {
			return e
		}
		return errors.Join(f.Sync(), f.Close())
	})
	if e != nil {
		return e
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if e = safefs.SyncDir(dirs[i]); e != nil {
			return e
		}
	}
	return nil
}
