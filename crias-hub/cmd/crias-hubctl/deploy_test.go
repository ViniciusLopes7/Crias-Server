package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestTransferArchive(t *testing.T) {
	base := t.TempDir()
	store, err := instances.Open(filepath.Join(base, "catalog"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s, err := store.Profile("lab")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	src := t.TempDir()
	jar := new(bytes.Buffer)
	z := zip.NewWriter(jar)
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	props := "server-port=25565\nserver-ip=127.0.0.1\nenable-query=false\nenable-rcon=false\n"
	if err = os.Mkdir(filepath.Join(src, "world"), 0700); err != nil {
		t.Fatal(err)
	}
	for n, b := range map[string][]byte{"world/level.dat": []byte("sample"), "server.properties": []byte(props), "server.jar": jar.Bytes(), "eula.txt": []byte("eula=true\n")} {
		if err = os.WriteFile(filepath.Join(src, n), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = store.Snapshot("import", s.ID, src, "", &instances.Entry{Server: s}); err != nil {
		t.Fatal(err)
	}
	vault := filepath.Join(base, "vault")
	if err = os.Mkdir(vault, 0700); err != nil {
		t.Fatal(err)
	}
	archive := func() ([]byte, string) {
		a, e := store.Archive(ctx, s.ID, vault, "")
		if e != nil {
			t.Fatal(e)
		}
		data, e := os.ReadFile(filepath.Join(vault, a.Name))
		if e != nil {
			t.Fatal(e)
		}
		return data, a.SHA256
	}
	data, hash := archive()
	parent := t.TempDir()
	dst := filepath.Join(parent, s.ID)
	if err = os.Mkdir(dst, 0700); err != nil {
		t.Fatal(err)
	}
	calls := 0
	changed := true
	publish := func(dir string, profile instances.Server) error {
		calls++
		if s != profile {
			t.Fatal(profile)
		}
		return publishServer(ctx, dir, dst, os.Getuid(), os.Getgid(), func() error {
			if changed {
				return errors.New("unit changed")
			}
			return nil
		})
	}
	transfer := func(b []byte, h string) error {
		return instances.StageService(ctx, parent, bytes.NewReader(b), h, publish)
	}
	if transfer(data, strings.Repeat("0", 64)) == nil || calls != 0 {
		t.Fatal("hash")
	}
	if transfer(data, hash) == nil || calls != 1 {
		t.Fatal("late failure")
	}
	changed = false
	if err = transfer(data, hash); err != nil {
		t.Fatal(err)
	}
	level := filepath.Join(dst, "world/level.dat")
	if b, e := os.ReadFile(level); e != nil || string(b) != "sample" {
		t.Fatal(e)
	}
	if err = os.WriteFile(level, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if transfer(data, hash) == nil {
		t.Fatal("replaced occupied target")
	}
	if b, e := os.ReadFile(level); e != nil || string(b) != "new" {
		t.Fatal(e)
	}
	current, _ := store.Path(s.ID)
	if err = os.WriteFile(filepath.Join(current, "eula.txt"), []byte("eula=false"), 0600); err != nil {
		t.Fatal(err)
	}
	if transfer(archive()) == nil || calls != 3 {
		t.Fatal("eula", calls)
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if !errors.Is(instances.StageService(c, parent, bytes.NewReader(data), hash, publish), context.Canceled) {
		t.Fatal("cancel")
	}
	if entries, e := os.ReadDir(parent); e != nil || len(entries) != 1 {
		t.Fatal("temporary data", entries, e)
	}
}

func TestResumeUnit(t *testing.T) {
	root := t.TempDir()
	p, err := readUnitPlan(strings.NewReader(labProfile))
	if err != nil {
		t.Fatal(err)
	}
	fail := true
	run := func(_ bool, cmd string, args ...string) (string, error) {
		if cmd == systemctl && args[0] == "show" {
			return "not-found", nil
		}
		if fail && strings.HasSuffix(cmd, "tmpfiles") {
			return "", errors.New("interrupted")
		}
		return "", nil
	}
	if applyUnit(root, p, run, true) == nil {
		t.Fatal("no marker")
	}
	if applyUnit(root, p, run, false) == nil {
		t.Fatal("missing fault")
	}
	fail = false
	wrong := p
	wrong.Confirm = "wrong"
	if applyUnit(root, wrong, run, true) == nil {
		t.Fatal("different plan")
	}
	file := filepath.Join(root, "etc/tmpfiles.d/crias-lab56.conf")
	if err = os.WriteFile(file, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if applyUnit(root, p, run, true) == nil {
		t.Fatal("manual changes")
	}
	if err = os.WriteFile(file, []byte(p.Files["/etc/tmpfiles.d/crias-lab56.conf"]), 0600); err != nil {
		t.Fatal(err)
	}
	if err = applyUnit(root, p, run, true); err != nil {
		t.Fatal(err)
	}
	if applyUnit(root, p, run, true) == nil {
		t.Fatal("already done")
	}
}
