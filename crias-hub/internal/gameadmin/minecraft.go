package gameadmin

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// Use the same JDK selection and effective cgroup budget as the profile manager.
func MinecraftLaunch(dir string, proc fs.FS) (Launch, error) {
	h, e := instances.DetectHardware()
	if e != nil {
		return Launch{}, e
	}
	return minecraftLaunch(dir, proc, h.MemoryMiB, instances.PlanJava)
}

func minecraftLaunch(dir string, proc fs.FS, limit int, selectJava func(string) instances.JavaPlan) (Launch, error) {
	var l Launch
	root, e := open(dir, "minecraft")
	if e != nil {
		return l, e
	}
	defer root.Close()
	for _, k := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "_JAVA_OPTIONS"} {
		if strings.TrimSpace(os.Getenv(k)) != "" {
			return l, fmt.Errorf("remova %s antes de iniciar", k)
		}
	}
	v := map[string]string{"MIN_RAM": "1024M", "MAX_RAM": "2048M", "NATIVE_OVERHEAD_MB": "0", "GC_MAX_PAUSE": "200", "G1_REGION_SIZE": "8M", "JAVA_PREFER_IPV4_STACK": "false", "MINECRAFT_LOADER": "fabric", "MINECRAFT_VERSION": "1.21", "SERVER_JAR": "server.jar"}
	if e = readSettings(root, "runtime.env", v, false); e != nil && !os.IsNotExist(e) {
		return l, e
	}
	for k, s := range v {
		if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
			v[k] = s[1 : len(s)-1]
		}
	}
	mode := v["MINECRAFT_LOADER"]
	switch mode {
	case "vanilla", "fabric", "quilt", "forge", "neoforge":
	default:
		return l, errors.New("loader Minecraft inválido")
	}
	args, e := jvmOptions(v, limit)
	if e != nil {
		return l, e
	}
	version := v["MINECRAFT_VERSION"]
	major, e := instances.RecommendedJava(version)
	if e != nil {
		return l, e
	}
	j := selectJava(version).Suggested
	if j == nil || j.Major != major {
		return l, fmt.Errorf("instale o OpenJDK %d para Minecraft %s", major, version)
	}
	tail, e := LoaderArgs(dir, mode, v["SERVER_JAR"], major)
	if e != nil {
		return l, e
	}
	port, e := Port(dir, "minecraft")
	if e != nil {
		return l, e
	}
	busy, e := Listening(proc, port)
	if e != nil {
		return l, e
	}
	if busy {
		return l, fmt.Errorf("porta TCP %d em uso", port)
	}
	l = Launch{Mode: mode, Directory: dir, Port: port, Args: []string{j.Path}}
	l.Args = append(l.Args, args...)
	l.Args = append(l.Args, tail...)
	return l, nil
}

func jvmOptions(v map[string]string, limit int) ([]string, error) {
	n := map[string]int{}
	for _, k := range []string{"MIN_RAM", "MAX_RAM", "G1_REGION_SIZE", "NATIVE_OVERHEAD_MB", "GC_MAX_PAUSE"} {
		suffix := ""
		if k != "NATIVE_OVERHEAD_MB" && k != "GC_MAX_PAUSE" {
			suffix = "M"
		}
		x, e := strconv.Atoi(strings.TrimSuffix(v[k], suffix))
		if e != nil || x < 0 || x > 2147483647 || x == 0 && k != "NATIVE_OVERHEAD_MB" || strconv.Itoa(x)+suffix != v[k] {
			return nil, fmt.Errorf("%s inválido", k)
		}
		n[k] = x
	}
	if n["MIN_RAM"] > n["MAX_RAM"] {
		return nil, errors.New("MIN_RAM excede MAX_RAM")
	}
	if n["MAX_RAM"] >= limit || n["NATIVE_OVERHEAD_MB"] > limit-n["MAX_RAM"] {
		return nil, fmt.Errorf("heap e reserva incompatíveis com limite efetivo de %d MiB", limit)
	}
	if r := n["G1_REGION_SIZE"]; r > 32 || r&(r-1) != 0 {
		return nil, errors.New("região G1 inválida")
	}
	args := []string{
		"-Xms" + v["MIN_RAM"],
		"-Xmx" + v["MAX_RAM"],
		"-XX:+UseG1GC",
		"-XX:+ParallelRefProcEnabled",
		"-XX:MaxGCPauseMillis=" + v["GC_MAX_PAUSE"],
		"-XX:+DisableExplicitGC",
		"-XX:G1HeapRegionSize=" + v["G1_REGION_SIZE"],
		"-XX:+UnlockExperimentalVMOptions",
		"-XX:G1NewSizePercent=30",
		"-XX:G1MaxNewSizePercent=40",
		"-XX:G1ReservePercent=20",
		"-XX:G1HeapWastePercent=5",
		"-XX:G1MixedGCLiveThresholdPercent=90",
		"-XX:G1RSetUpdatingPauseTimePercent=5",
		"-XX:MaxTenuringThreshold=1",
		"-XX:InitiatingHeapOccupancyPercent=15",
		"-XX:+UseCompressedOops",
		"-XX:+UseStringDeduplication",
		"-XX:+PerfDisableSharedMem",
	}
	switch v["JAVA_PREFER_IPV4_STACK"] {
	case "true":
		args = append(args, "-Djava.net.preferIPv4Stack=true")
	case "false":
	default:
		return nil, errors.New("JAVA_PREFER_IPV4_STACK inválido")
	}
	if v["MINECRAFT_LOADER"] == "fabric" || v["MINECRAFT_LOADER"] == "quilt" {
		args = append(args, "-Dfabric.log.disable-ansi=true")
	}
	return args, nil
}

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
