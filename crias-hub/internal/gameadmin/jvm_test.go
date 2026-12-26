package gameadmin

import (
	"archive/zip"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRealJVM(t *testing.T) {
	v := os.Getenv("TEST_JAVA_MAJOR")
	if v == "" {
		t.Skip("set TEST_JAVA_MAJOR for integration")
	}
	major, err := strconv.Atoi(v)
	if err != nil {
		t.Fatal(err)
	}
	java, err := exec.LookPath("java")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	put(t, dir, "Probe.java", `class Probe {
 public static void main(String[] args) {
 if (args.length != 1 || !args[0].equals("nogui")) throw new IllegalArgumentException();
 System.out.println("CRIAS_LAUNCH_OK "+Runtime.version().feature());
 }}`)
	cmd := exec.CommandContext(t.Context(), java, "-m", "jdk.compiler/com.sun.tools.javac.Main", "Probe.java")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	data, err := os.ReadFile(filepath.Join(dir, "Probe.class"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, "server.jar"))
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, b := range map[string][]byte{"Probe.class": data, "META-INF/MANIFEST.MF": []byte("Manifest-Version: 1.0\r\nMain-Class: Probe\r\n\r\n")} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(b); err != nil {
			t.Fatal(err)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "server.properties", "server-port=25565\n")
	proc := fstest.MapFS{"net/tcp": {Data: []byte("local_address\n")}}
	pick := func(string) instances.JavaPlan {
		return instances.JavaPlan{Suggested: &instances.JavaCandidate{Major: major, Path: java}}
	}
	version := map[int]string{17: "1.20.1", 21: "1.21", 25: "26.1"}[major]
	for _, mode := range []string{"vanilla", "fabric", "quilt", "forge", "neoforge"} {
		t.Run(mode, func(t *testing.T) {
			put(t, dir, "runtime.env", "MINECRAFT_LOADER="+mode+"\nMINECRAFT_VERSION="+version+"\nMIN_RAM=32M\nMAX_RAM=128M\n")
			if mode == "forge" || mode == "neoforge" {
				put(t, dir, "libraries/net/test/"+mode+"/1/unix_args.txt", "-cp server.jar Probe")
			}
			l, e := minecraftLaunch(dir, proc, 640, pick)
			if e != nil {
				t.Fatal(e)
			}
			cmd := exec.CommandContext(t.Context(), l.Args[0], l.Args[1:]...)
			cmd.Dir = l.Directory
			if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "CRIAS_LAUNCH_OK "+v) {
				t.Fatal(err, string(out))
			}
		})
	}
}
