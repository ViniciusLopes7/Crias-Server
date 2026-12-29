package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTMLInstall(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "tmodloader")
	for i, entry := range []string{"../escape", "/tmp/escape", "tModLoader.dll"} {
		src := filepath.Join(root, fmt.Sprintf("source%d.zip", i))
		f, err := os.Create(src)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		w, err := z.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte("example")); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
		f.Close()
		hash, err := controllerDigest(src)
		if err != nil {
			t.Fatal(err)
		}
		h := instances.Hardware{TerrariaPlayers: 8, TerrariaNPCStream: 30}
		if installTML(src, dir, "bad", h) == nil {
			t.Fatal("unverified")
		}
		err = installTML(src, dir, hash, h)
		if (err == nil) != (i == 2) {
			t.Fatal(entry, err)
		}
		if i == 2 && installTML(src, dir, hash, h) == nil {
			t.Fatal("overwrote game")
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "Mods/Example.tmod"), []byte("mod"), 0600); err != nil {
		t.Fatal(err)
	}
	ask := func(label string) string {
		if strings.Contains(label, "aplicar") {
			return "aplicar"
		}
		return "Example"
	}
	if err := modMenu(dir, ask); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "Mods/enabled.json"))
	if !strings.Contains(string(data), "Example") {
		t.Fatal(string(data))
	}
	if err := modMenu(dir, ask); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(filepath.Join(dir, "Mods/enabled.json"))
	if strings.Contains(string(data), "Example") {
		t.Fatal(string(data))
	}
	if err := os.WriteFile(filepath.Join(dir, "Worlds/test.wld"), []byte("world"), 0600); err != nil {
		t.Fatal(err)
	}
	if os.Getuid() != 0 {
		if err := scheduledCopy([]string{"terraria", dir}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScheduleUnits(t *testing.T) {
	dir := t.TempDir()
	var calls []string
	enabled := false
	run := func(args ...string) (string, error) {
		calls = append(calls, args[0])
		switch args[0] {
		case "enable":
			enabled = true
		case "disable":
			enabled = false
		case "show":
			if enabled {
				return "ActiveState=active\nUnitFileState=enabled\n", nil
			}
			return "UnitFileState=disabled\nActiveState=inactive\n", nil
		}
		return "", nil
	}
	for _, on := range []bool{true, true, false} {
		if err := setTimer(dir, "probe", backupUnit("", "/bin/true"), on, run); err != nil {
			t.Fatal(err)
		}
	}
	if strings.Join(calls, " ") != "daemon-reload enable show start daemon-reload enable show start disable show" {
		t.Fatal(calls)
	}
	if err := setTimer(dir, "probe", "foreign", true, run); err == nil {
		t.Fatal("foreign unit")
	}
	if _, err := unitQuote("/tmp/demo\nTest=bad"); err == nil {
		t.Fatal("newline")
	}
	if q, err := unitQuote("/a b/$%"); err != nil || q != `"/a b/$$%%"` {
		t.Fatal(q, err)
	}
}

func TestDiscordSetup(t *testing.T) {
	root := t.TempDir()
	if target := os.Getenv("HUB_DISCORD_FIXTURE"); target != "" {
		root = target
	}
	create := func(role string) (string, error) {
		return discordFiles(root, "minecraft@alpha.service", "/srv/crias/minecraft/alpha", 25565, "123456789012345678", role, strings.Repeat("x", 48))
	}
	if _, err := create("42\nEXTRA=true"); err == nil {
		t.Fatal("unsafe id")
	}
	dst, err := create("223456789012345678")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"agent.yaml", ".env"} {
		info, err := os.Stat(filepath.Join(dst, name))
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal(name, err)
		}
	}
	var cfg struct {
		Agent struct {
			Key string `json:"auth_token"`
		}
	}
	raw, _ := os.ReadFile(filepath.Join(dst, "agent.yaml"))
	env, _ := os.ReadFile(filepath.Join(dst, ".env"))
	if json.Unmarshal(raw, &cfg) != nil || !shaRE.MatchString(cfg.Agent.Key) || !strings.Contains(string(env), "CRIAS_AGENT_TOKEN="+cfg.Agent.Key+"\n") {
		t.Fatal("bot and agent disagree")
	}
}

func TestPanelRelease(t *testing.T) {
	choices, err := availableReleases([]byte(`[{"tag_name":"../bad"},{"tag_name":"hub-c03-rc5","prerelease":true,"assets":[{"name":"hub-native.zip"},{"name":"SOURCE_COMMIT"},{"name":"SHA256SUMS"}]}]`))
	if err != nil || len(choices) != 1 || choices[0].key != "hub-c03-rc5" {
		t.Fatal(choices, err)
	}
	if _, err = verifiedRelease(nil, []byte(strings.Repeat("a", 40)), nil); err == nil {
		t.Fatal("missing hashes")
	}
	if path := os.Getenv("HUB_NATIVE_NEW"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		p, err := readNative(raw)
		if err != nil {
			t.Fatal(err)
		}
		rev, err := p.revision()
		if err != nil {
			t.Fatal(err)
		}
		source := []byte(rev + "\n")
		sums := []byte(sum(raw) + "  hub-native.zip\n" + sum(source) + "  SOURCE_COMMIT\n")
		if got, err := verifiedRelease(sums, source, raw); err != nil || got != rev {
			t.Fatal(got, err)
		}
		raw[0] ^= 1
		if _, err = verifiedRelease(sums, source, raw); err == nil {
			t.Fatal("corruption accepted")
		}
	}
}

func TestTimerMismatchStopsBeforeCopy(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		on     bool
		report string
	}{
		{true, "ActiveState=active\nUnitFileState=enabled-runtime"},
		{true, "ActiveState=failed\nUnitFileState=enabled"},
		{false, "ActiveState=active\nUnitFileState=disabled"},
		{false, "ActiveState=inactive\nUnitFileState=enabled"},
		{true, ""},
	} {
		run := func(args ...string) (string, error) {
			if args[0] == "start" {
				t.Fatal("backup before timer verification")
			}
			if args[0] == "show" {
				return tc.report, nil
			}
			return "", nil
		}
		if err := setTimer(dir, "probe", backupUnit("", "/bin/true"), tc.on, run); err == nil || !strings.Contains(err.Error(), "não confirmado") {
			t.Fatal(tc, err)
		}
	}
}
