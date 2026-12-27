package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	fleetops "github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/provision"
)

func TestSetupTerraria(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.Create("1449/Linux/TerrariaServer.bin.x86_64")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	s := fleetops.GameSpec{Game: "terraria", File: filepath.Join(dir, "game.zip"), Output: filepath.Join(dir, "server test"), SHA256: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))}
	if err = os.WriteFile(s.File, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	h := instances.Hardware{MemoryMiB: 4096, TerrariaPlayers: 8, TerrariaNPCStream: 30}
	install := func(spec fleetops.GameSpec, _ string, apply bool) (fleetops.InstallReport, error) {
		return fleetops.InstallVanilla(spec, h, apply)
	}
	var out bytes.Buffer
	setup := func(o setupOptions) error { out.Reset(); return setupGame(s, h, "", "", o, install, &out) }
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	s.Port = l.Addr().(*net.TCPAddr).Port
	if err = setup(setupOptions{}); err == nil || !strings.Contains(err.Error(), "em uso") {
		t.Fatal(err)
	}
	l.Close()
	if err = setup(setupOptions{}); err != nil {
		t.Fatal(err)
	}
	var preview setupResult
	if err = json.Unmarshal(out.Bytes(), &preview); err != nil || preview.Server.Applied || len(preview.Confirm) != 64 {
		t.Fatal(err, out.String())
	}
	o := setupOptions{confirm: preview.Confirm}
	for _, bad := range []setupOptions{{confirm: o.confirm, start: true}, {confirm: o.confirm, accept: true}, {confirm: "wrong"}} {
		if err = setup(bad); err == nil {
			t.Fatal("accepted change")
		}
	}
	s.Output += "2"
	if err = setup(o); err == nil {
		t.Fatal("changed destination")
	}
	s.Output = strings.TrimSuffix(s.Output, "2")
	if _, err = os.Stat(s.Output); !os.IsNotExist(err) {
		t.Fatal("early publication")
	}
	if err = setup(o); err != nil {
		t.Fatal(err)
	}
	var result setupResult
	if err = json.Unmarshal(out.Bytes(), &result); err != nil || !result.Server.Applied || !result.Ready || result.Confirm != "" || strings.Contains(out.String(), "password=") {
		t.Fatal(err, out.String())
	}
	if err = setup(o); err == nil {
		t.Fatal("overwritten")
	}
}

func TestSetupEULAAndPublicationError(t *testing.T) {
	s := fleetops.GameSpec{Game: "minecraft"}
	never := func(fleetops.GameSpec, string, bool) (fleetops.InstallReport, error) {
		t.Fatal("should not install")
		return fleetops.InstallReport{}, nil
	}
	for _, o := range []setupOptions{{confirm: "x"}, {accept: true}} {
		if err := setupGame(s, instances.Hardware{}, "", "", o, never, io.Discard); err == nil {
			t.Fatal(o)
		}
	}
	s.Game = "terraria"
	s.Output = filepath.Join(t.TempDir(), "new")
	failure := errors.New("sync failed")
	install := func(spec fleetops.GameSpec, _ string, apply bool) (fleetops.InstallReport, error) {
		r := fleetops.InstallReport{GameSpec: spec, Applied: apply}
		if apply {
			return r, failure
		}
		return r, nil
	}
	var out bytes.Buffer
	setup := func(token string) error {
		out.Reset()
		return setupGame(s, instances.Hardware{}, "", "", setupOptions{confirm: token}, install, &out)
	}
	if err := setup(""); err != nil {
		t.Fatal(err)
	}
	var p setupResult
	if err := json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if err := setup(p.Confirm); !errors.Is(err, failure) || !strings.Contains(err.Error(), "publicado") {
		t.Fatal(err)
	}
	var result setupResult
	if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.Ready || !result.Server.Applied {
		t.Fatal(err, out.String())
	}
}

func TestSetupElevation(t *testing.T) {
	calls := 0
	run := setupHost([]string{"jdk21-openjdk"}, func(interactive bool, program string, args ...string) (string, error) {
		calls++
		if !interactive || program != "/usr/bin/sudo" || !slices.Equal(args, []string{"--", pacman, "-S", "--needed", "jdk21-openjdk"}) {
			t.Fatal(program, args)
		}
		return "", nil
	})
	if _, err := run(true, pacman, "-S", "--needed", "other"); err == nil {
		t.Fatal("changed packages")
	}
	if _, err := run(true, systemctl, "start"); err == nil {
		t.Fatal("unexpected command")
	}
	if _, err := run(true, pacman, "-S", "--needed", "jdk21-openjdk"); err != nil || calls != 1 {
		t.Fatal(calls, err)
	}
}

func TestSetupMinecraft(t *testing.T) {
	if instances.PlanJava("1.21.1").Suggested == nil {
		t.Skip("requires Java 21")
	}
	for _, k := range []string{"JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "_JAVA_OPTIONS"} {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	s := fleetops.GameSpec{Game: "minecraft", Version: "1.21.1", File: filepath.Join(dir, "probe.jar"), Output: filepath.Join(dir, "server")}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, err := z.Create("META-INF/MANIFEST.MF")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(w, "Manifest-Version: 1.0\r\nMain-Class: Probe\r\n"); err != nil {
		t.Fatal(err)
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(s.File, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	s.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))
	h, err := instances.DetectHardware()
	if err != nil {
		t.Fatal(err)
	}
	install := func(spec fleetops.GameSpec, _ string, apply bool) (fleetops.InstallReport, error) {
		return fleetops.InstallVanilla(spec, h, apply)
	}
	var out bytes.Buffer
	if err = setupGame(s, h, "", "", setupOptions{}, install, &out); err != nil {
		t.Fatal(err)
	}
	var p setupResult
	if err = json.Unmarshal(out.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if err = setupGame(s, h, "", "", setupOptions{accept: true, confirm: p.Confirm}, install, io.Discard); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(s.Output, "eula.txt"))
	if err != nil || string(raw) != "eula=true\n" {
		t.Fatal(err, string(raw))
	}
}
