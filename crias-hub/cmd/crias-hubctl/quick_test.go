package main

import (
	"bytes"
	"crypto/sha256"
	wire "encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerEnvelope(t *testing.T) {
	raw := []byte("release")
	hash := sha256.Sum256(raw)
	data := wire.BigEndian.AppendUint64(append([]byte("elf"), raw...), uint64(len(raw)))
	data = append(data, hash[:]...)
	if got, err := embeddedZIP(bytes.NewReader(data), int64(len(data))); err != nil || !bytes.Equal(got, raw) {
		t.Fatal(err)
	}
	for _, i := range []int{3, 10, len(data) - 1} {
		data[i] ^= 1
		if _, err := embeddedZIP(bytes.NewReader(data), int64(len(data))); err == nil {
			t.Fatal("corruption", i)
		}
		data[i] ^= 1
	}
	for i := range data {
		if _, err := embeddedZIP(bytes.NewReader(data[:i]), int64(i)); err == nil {
			t.Fatal("truncation", i)
		}
	}
}

func TestInstallerReportsShellFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	t.Setenv("ZDOTDIR", "")
	t.Setenv("SHELL", "/bin/bash")
	root := filepath.Join(home, "app")
	rc := filepath.Join(home, ".bashrc")
	if err := os.Symlink(filepath.Join(home, "custom"), rc); err != nil {
		t.Fatal(err)
	}
	if err := installShell(root); err == nil || !strings.Contains(err.Error(), "hub shell install") {
		t.Fatalf("expected actionable registration error, got %v", err)
	}
	if err := os.Remove(rc); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := installShell(root); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(rc)
	if err != nil || strings.Count(string(data), ">>> Crias Hub") != 1 {
		t.Fatalf("registration retry: %v, %q", err, data)
	}
}
