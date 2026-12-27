package gameadmin

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

// Use the same JDK selection and effective cgroup budget as the profile manager.
func MinecraftLaunch(dir string, proc fs.FS) (Launch, error) {
	h, e := instances.Resources()
	if e != nil {
		return Launch{}, e
	}
	return minecraftLaunch(dir, proc, min(h.AvailableMiB, h.MemoryMiB), instances.PlanJava)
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
	j := selectJava(version).LocalRuntime()
	if j == nil || j.Major != major {
		return l, fmt.Errorf("instale o OpenJDK %d para Minecraft %s", major, version)
	}
	tail, e := instances.LoaderArgs(dir, mode, v["SERVER_JAR"], major)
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
