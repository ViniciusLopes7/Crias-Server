package instances

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJavaPlan(t *testing.T) {
	read := func(path string) (int, error) {
		switch path {
		case "/usr/bin/java", "/usr/lib/jvm/java-21-openjdk-amd64/bin/java":
			return 21, nil
		case "/usr/lib/jvm/java-17-openjdk/bin/java":
			return 17, nil
		case "/usr/lib/jvm/java-25-openjdk/bin/java":
			return 21, nil
		}
		return 0, errors.New("missing")
	}
	for version, selector := range map[string]string{"1.20.1": "17", "1.20.4": "17", "1.20.5": "21-deb", "1.21.1": "21-deb", "26.1": "", "snapshot": ""} {
		plan := planJava(version, "/usr/bin/java", read)
		if plan.DefaultMajor != 21 || len(plan.Available) != 2 {
			t.Fatal(plan)
		}
		p := Proposal{Java: plan}
		if p.SelectSuggested() != (selector != "") {
			t.Fatal(plan)
		}
		if selector != "" && p.Spec.JavaLabel() != selector {
			t.Fatal(p)
		}
		p.Spec = Server{JavaMajor: 8}
		if p.SelectSuggested() || p.Spec.JavaMajor != 8 {
			t.Fatal("explicit profile changed")
		}
		p.Current = "existing"
		p.Spec = Server{}
		if p.SelectSuggested() {
			t.Fatal("update changed profile")
		}
	}
}

func reviewFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.mrpack")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(f)
	w, e := z.Create("modrinth.index.json")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.Write([]byte(`{"formatVersion":1,"game":"minecraft","dependencies":{"minecraft":"1.20.1"},"files":[]}`)); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	return path
}
func TestReviewPackJava(t *testing.T) {
	path := reviewFixture(t)
	s := fixtureStore(t)
	entry := s.Entries["alpha"]
	p, e := Review(entry.Server, path, entry.Current, true)
	if e != nil || p.Java.Recommended != 17 || len(p.Hash) != 64 {
		t.Fatal(p, e)
	}
	entry.Server.JavaMajor = 21
	if _, e = s.ApplyNative(context.Background(), *p, func(context.Context, string, string, *PackIndex) error { t.Fatal("unexpected builder"); return nil }); e == nil || !strings.Contains(e.Error(), "perfil alterado") {
		t.Fatal(e)
	}
}

func TestLocalRuntime(t *testing.T) {
	p := JavaPlan{Recommended: 17, DefaultMajor: 17, DefaultPath: "/opt/user/bin/java"}
	if os.Geteuid() != 0 && os.Getuid() == os.Geteuid() {
		if c := p.LocalRuntime(); c == nil || c.Path != p.DefaultPath || c.Selector != "0" || p.Suggested != nil {
			t.Fatal(c)
		}
	}
	p.DefaultPath = "relative/bin/java"
	if p.LocalRuntime() != nil {
		t.Fatal("relative path")
	}
	p.DefaultPath = "/opt/user/bin/java"
	p.DefaultMajor = 21
	if p.LocalRuntime() != nil {
		t.Fatal("wrong Java")
	}
	p.DefaultMajor = 17
	p.Suggested = &JavaCandidate{Major: 17, Path: "/usr/lib/jvm/java-17-openjdk/bin/java"}
	if p.LocalRuntime() != p.Suggested {
		t.Fatal("fixed layout lost priority")
	}
}

func TestDiagnoseDefaultJava(t *testing.T) {
	s := fixtureStore(t)
	root := t.TempDir()
	configPut(t, root, "release", "JAVA_VERSION=\"17.0.21\"\n")
	configPut(t, root, "bin/java", "")
	if err := os.Chmod(filepath.Join(root, "bin", "java"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(root, "bin"))
	checks, err := s.Diagnose("alpha")
	if err != nil || len(checks) == 0 || checks[0].Name != "Java 17 (PATH)" || checks[0].Issue != "" {
		t.Fatal(checks, err)
	}
}
