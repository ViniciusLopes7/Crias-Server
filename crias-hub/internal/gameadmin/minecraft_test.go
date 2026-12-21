package gameadmin

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestMinecraftLaunch(t *testing.T) {
	for _, k := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "_JAVA_OPTIONS"} {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	proc := fstest.MapFS{"net/tcp": {Data: []byte("local_address\n")}}
	pick := func(version string) instances.JavaPlan {
		if version != "1.20.1" {
			return instances.JavaPlan{}
		}
		return instances.JavaPlan{Suggested: &instances.JavaCandidate{Major: 17, Path: "/jdk/bin/java"}}
	}
	cfg := "MINECRAFT_VERSION=\"1.20.1\"\nMIN_RAM=256M\nMAX_RAM=512M\nNATIVE_OVERHEAD_MB=128\n"
	put(t, dir, "server.properties", "server-port=25565\n")
	put(t, dir, "server.jar", "probe")
	put(t, dir, "user_jvm_args.txt", "# -Xmx8G\n-Dproperty=foo")
	for _, mode := range []string{"vanilla", "fabric", "quilt", "forge", "neoforge"} {
		put(t, dir, "runtime.env", cfg+"MINECRAFT_LOADER="+mode)
		tail := []string{"-jar", "server.jar", "nogui"}
		if mode == "forge" || mode == "neoforge" {
			path := "libraries/net/test/" + mode + "/1/unix_args.txt"
			put(t, dir, path, "-cp server.jar Main")
			tail = []string{"@user_jvm_args.txt", "@" + path, "nogui"}
		}
		l, e := minecraftLaunch(dir, proc, 640, pick)
		if e != nil || l.Mode != mode || l.Port != 25565 || !slices.Equal(l.Args[:3], []string{"/jdk/bin/java", "-Xms256M", "-Xmx512M"}) || !slices.Equal(l.Args[len(l.Args)-3:], tail) || slices.Contains(l.Args, "-Dfabric.log.disable-ansi=true") != (mode == "fabric" || mode == "quilt") {
			t.Fatal(mode, l, e)
		}
	}
	reject := func(limit int, why string) {
		t.Helper()
		if _, e := minecraftLaunch(dir, proc, limit, pick); e == nil || !strings.Contains(e.Error(), why) {
			t.Fatalf("expected %q, got %v", why, e)
		}
	}
	reject(639, "limite")
	put(t, dir, "runtime.env", cfg+"MINECRAFT_LOADER=forge")
	for _, s := range []string{"\"-Xmx1G\"", "-XX:MaxDirectMemorySize=1G", "-XX:MaxHeapSize=1G", "-XX:Flags=flags"} {
		put(t, dir, "user_jvm_args.txt", s)
		reject(640, "memória")
	}
	if e := os.Remove(dir + "/user_jvm_args.txt"); e != nil {
		t.Fatal(e)
	}
	put(t, dir, "libraries/net/test/forge/1/unix_args.txt", "-Xms1G")
	reject(640, "memória")
	put(t, dir, "libraries/net/test/forge/2/unix_args.txt", "Main")
	reject(640, "múltiplos")
	for _, tc := range []struct{ extra, why string }{
		{"SERVER_JAR=../other.jar", "SERVER_JAR"}, {"MINECRAFT_LOADER=unknown", "loader"}, {"G1_REGION_SIZE=3M", "região"}, {"MIN_RAM=128M", "MIN_RAM"}, {"GC_MAX_PAUSE=$(false)", "GC_MAX_PAUSE"},
	} {
		put(t, dir, "runtime.env", cfg+tc.extra)
		reject(640, tc.why)
	}
	put(t, dir, "runtime.env", cfg)
	proc["net/tcp"].Data = []byte("local_address\n0: 00:63DD 00:0000 0A\n")
	reject(640, "em uso")
	t.Setenv("JDK_JAVA_OPTIONS", "-Xmx1G")
	reject(640, "JDK_JAVA_OPTIONS")
}
