package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecoveryPolicy(t *testing.T) {
	p, err := readUnitPlan(strings.NewReader(labProfile))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	path := filepath.Join(root, "etc/systemd/system", p.Profile.Unit()+".d", "60-crias-recovery.conf")
	run := func(_ bool, program string, args ...string) (string, error) {
		if program != systemctl {
			t.Fatal(program)
		}
		if args[0] == "daemon-reload" {
			return "", nil
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return "no", nil
		}
		return "on-failure", nil
	}
	for _, on := range []bool{true, true, false, false} {
		if err = recovery(root, p.Profile, on, run); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if on && string(data) != recoveryPolicy || !on && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	fail := func(bool, string, ...string) (string, error) { return "", errors.New("reload") }
	if recovery(root, p.Profile, true, fail) == nil {
		t.Fatal("failed reload ignored")
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("rollback failed")
	}
	if err = os.WriteFile(path, []byte("custom"), 0600); err != nil {
		t.Fatal(err)
	}
	if recovery(root, p.Profile, false, run) == nil {
		t.Fatal("deleted custom policy")
	}
}

func TestPreviousJavaUnit(t *testing.T) {
	root := t.TempDir()
	p, err := readUnitPlan(strings.NewReader(labProfile))
	if err != nil {
		t.Fatal(err)
	}
	path := "/etc/systemd/system/" + p.Profile.Unit()
	body := p.Files[path]
	file := filepath.Join(root, path)
	old := strings.Replace(body, "SuccessExitStatus=130\n", "", 1)
	if err = publishDefinition(file, old); err != nil {
		t.Fatal(err)
	}
	if checkManagedDefinition(root, file, body, false) == nil {
		t.Fatal("missing migration")
	}
	if err = checkManagedDefinition(root, file, body, true); err != nil {
		t.Fatal(err)
	}
	if err = checkManagedDefinition(root, file, body, false); err != nil {
		t.Fatal(err)
	}
	if err = checkDefinition(root, file, old); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, []byte(old+"# local\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if checkManagedDefinition(root, file, body, true) == nil {
		t.Fatal("accepted local change")
	}
}
