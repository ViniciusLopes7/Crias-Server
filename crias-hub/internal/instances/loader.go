package instances

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// LoaderArgs validates the installed launcher or argument files without starting Java.
func LoaderArgs(dir, mode, jar string, major int) ([]string, error) {
	var args []string
	if mode == "forge" || mode == "neoforge" {
		var found string
		base := filepath.Join(dir, "libraries/net")
		if _, e := os.Lstat(base); e == nil {
			if real, err := filepath.EvalSymlinks(base); err != nil || real != base {
				return nil, errors.New("libraries/net indireto")
			}
			e = filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.Name() != "unix_args.txt" || filepath.Base(filepath.Dir(filepath.Dir(path))) != mode {
					return nil
				}
				if found != "" {
					return errors.New("múltiplos unix_args.txt para o loader")
				}
				found = path
				return nil
			})
			if e != nil {
				return nil, e
			}
		} else if !os.IsNotExist(e) {
			return nil, e
		}
		for _, p := range []string{filepath.Join(dir, "user_jvm_args.txt"), found} {
			if p == "" {
				continue
			}
			if _, e := os.Lstat(p); os.IsNotExist(e) && p != found {
				continue
			}
			if major < 9 {
				return nil, errors.New("arquivos de argumentos exigem Java 9 ou superior")
			}
			data, e := safefs.Local(p, 2<<20)
			if e != nil {
				return nil, e
			}
			if e = checkJVMFile(data, p == found); e != nil {
				return nil, fmt.Errorf("%s: %w", filepath.Base(p), e)
			}
			rel, e := filepath.Rel(dir, p)
			if e != nil {
				return nil, e
			}
			args = append(args, "@"+rel)
		}
		if found != "" {
			return append(args, "nogui"), nil
		}
	}
	if filepath.Base(jar) != jar || !strings.HasSuffix(jar, ".jar") || strings.HasPrefix(jar, "@") {
		return nil, errors.New("SERVER_JAR deve ser um nome .jar local")
	}
	st, e := os.Lstat(filepath.Join(dir, jar))
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return nil, errors.New("JAR ausente, vazio ou indireto")
	}
	return append(args, "-jar", jar, "nogui"), nil
}

// Java accepts quoted options and line continuations. Reject ambiguous
// continuations instead of trying to emulate the Java argument parser.
func checkJVMFile(data []byte, required bool) error {
	unquote := strings.NewReplacer("\"", "", "'", "", "\\", "")
	active := false
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		active = true
		if strings.HasSuffix(line, "\\") || strings.ContainsRune(line, 0) {
			return errors.New("argumentos ambíguos")
		}
		flat := strings.ToLower(unquote.Replace(line))
		for _, s := range []string{"-xmx", "-xms", "-xx:maxram", "-xx:minram", "-xx:initialram", "-xx:maxdirectmemorysize", "-xx:maxheapsize", "-xx:initialheapsize", "-xx:minheapsize", "-xx:flags=", "-xx:vmoptionsfile="} {
			if strings.Contains(flat, s) {
				return errors.New("defina a memória somente no runtime.env")
			}
		}
	}
	if required && !active {
		return errors.New("arquivo do loader vazio")
	}
	return nil
}

// ForgeArgs never falls back to a vanilla JAR for a managed Forge installation.
func ForgeArgs(stage, mode, mc, version string, major int) ([]string, error) {
	if (mode != "forge" && mode != "neoforge") || version == "" || strings.ContainsAny(version+mc, "/\\") {
		return nil, errors.New("versão de loader inválida")
	}
	args, e := LoaderArgs(stage, mode, "server.jar", major)
	if e != nil {
		return nil, e
	}
	expected := "libraries/net/neoforged/neoforge/" + version + "/unix_args.txt"
	if mode == "forge" {
		expected = "libraries/net/minecraftforge/forge/" + mc + "-" + version + "/unix_args.txt"
	}
	if len(args) < 2 || args[len(args)-2] != "@"+expected {
		return nil, errors.New("unix_args.txt não corresponde ao loader solicitado")
	}
	dir := filepath.Dir(expected)
	file := mode + "-" + filepath.Base(dir) + "-universal.jar"
	if st, e := os.Lstat(filepath.Join(stage, dir, file)); e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return nil, errors.New("JAR universal do loader ausente")
	}
	return args, nil
}

func (idx PackIndex) localLoader() string {
	if idx.Native {
		for _, mode := range []string{"forge", "neoforge", "quilt-loader"} {
			if _, ok := idx.Dependencies[mode]; ok {
				return mode
			}
		}
	}
	return ""
}
func (entry *Entry) launchIndex() (PackIndex, error) {
	var idx PackIndex
	if len(entry.Pack) > 0 {
		if err := json.Unmarshal(entry.Pack, &idx); err != nil {
			return idx, err
		}
	}
	return idx, nil
}

// CheckUnitProfile protects the separate systemd flow, which still uses server.jar.
func (s *Store) CheckUnitProfile(id string) error {
	entry := s.Entries[id]
	if entry == nil {
		return errors.New("instância ausente")
	}
	idx, err := entry.launchIndex()
	if err != nil {
		return err
	}
	if mode := idx.localLoader(); mode != "" {
		return fmt.Errorf("%s usa %s e exige inicialização local, sem unidade server.jar", id, mode)
	}
	return nil
}

func (s *Store) CheckUnitProfiles() error {
	for id := range s.Entries {
		if err := s.CheckUnitProfile(id); err != nil {
			return err
		}
	}
	return nil
}

func (entry *Entry) localArgs(dir string) ([]string, error) {
	idx, err := entry.launchIndex()
	if err != nil {
		return nil, err
	}
	mode := idx.localLoader()
	if mode == "" {
		return entry.Server.javaArgs(), CheckJar(dir)
	}
	mc := idx.Dependencies["minecraft"]
	major, err := RecommendedJava(mc)
	if err != nil {
		return nil, err
	}
	binary, err := entry.Server.localJava()
	if err != nil {
		return nil, err
	}
	if _, err = verifyJava(binary, major); err != nil {
		return nil, err
	}
	var args []string
	if mode == "quilt-loader" {
		args, err = QuiltArgs(dir, idx.Dependencies[mode])
	} else {
		args, err = ForgeArgs(dir, mode, mc, idx.Dependencies[mode], major)
	}
	if err != nil {
		return nil, err
	}
	return append(entry.Server.heapArgs(), args...), nil
}
