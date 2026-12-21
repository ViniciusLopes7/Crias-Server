package instances

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPinnedJava(t *testing.T) {
	s := Demo().Servers[0]
	original := s.UnitText()
	raw, _ := json.Marshal(s)
	if strings.Contains(string(raw), "Java") || !strings.Contains(original, "ExecStart=/usr/bin/java ") {
		t.Fatal("legacy profile changed")
	}
	for _, n := range []int{8, 16, 17, 21, 25} {
		s.JavaMajor = n
		path, err := s.JavaPath()
		if err != nil || path != fmt.Sprintf("/usr/lib/jvm/java-%d-openjdk/bin/java", n) || !strings.Contains(s.UnitText(), "ExecStart="+path+" ") {
			t.Fatal(n, path, err)
		}
		root := t.TempDir()
		bin := filepath.Join(root, "bin")
		if err = os.Mkdir(bin, 0700); err != nil {
			t.Fatal(err)
		}
		exe := filepath.Join(bin, "java")
		if err = os.WriteFile(exe, []byte("metadata only"), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(root, "release"), []byte(fmt.Sprintf("JAVA_VERSION=\"%d.0.1\"\n", n)), 0600); err != nil {
			t.Fatal(err)
		}
		if got, e := verifyJava(exe, n); e != nil || got != exe {
			t.Fatal(e)
		}
		if _, e := verifyJava(exe, n+1); e == nil {
			t.Fatal("wrong version")
		}
		cmd := exec.Command(exe)
		old := os.Getenv("JAVA_HOME")
		s.javaEnv(cmd, exe)
		if !slices.Contains(cmd.Environ(), "JAVA_HOME="+root) || os.Getenv("JAVA_HOME") != old {
			t.Fatal("global environment")
		}
	}
	s.JavaMajor = 21
	s.JavaLayout = "debian-amd64"
	if !strings.Contains(s.UnitText(), "/java-21-openjdk-amd64/bin/java ") {
		t.Fatal("Debian selector")
	}
	s.JavaLayout = "../custom"
	if _, e := s.localJava(); e == nil || s.UnitText() != "" {
		t.Fatal("untrusted path")
	}
	s.JavaLayout = ""
	s.JavaMajor = 999
	if _, e := s.localJava(); e == nil {
		t.Fatal("unexpected fallback")
	}
}
