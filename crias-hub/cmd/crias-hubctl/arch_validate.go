package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/worldzip"
)

func archValidate(args []string) error {
	if len(args) != 0 || os.Geteuid() == 0 {
		return errors.New("use arch-validate sem argumentos e sem sudo")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	type check struct {
		Name   string
		OK     bool
		Reason string
	}
	rows := []check{}
	failed := false
	record := func(name string, e error) {
		r := check{Name: name, OK: e == nil}
		if e != nil {
			failed = true
			r.Reason = e.Error()
		}
		rows = append(rows, r)
	}
	_, e := os.Stat("/etc/arch-release")
	record("Arch Linux", e)
	_, e = os.Stat("/usr/bin/pacman")
	record("pacman", e)
	hardware, e := instances.DetectHardware()
	record("Recursos", e)
	self, e := os.Executable()
	if e != nil {
		return e
	}
	dir := filepath.Dir(self)
	bins := pair{}
	for _, name := range programs {
		data, err := safefs.Local(filepath.Join(dir, name), maxBinary)
		if err != nil {
			record(name, err)
			continue
		}
		bins[name] = data
	}
	rev, e := bins.revision()
	record("Par nativo do mesmo commit", e)
	cmd := exec.CommandContext(ctx, filepath.Join(dir, binary), "--version")
	if e == nil {
		cmd.Env = []string{"PATH=/nonexistent", "LC_ALL=C"}
		record("Painel sem PATH", cmd.Run())
	}
	units, e := systembus.Units(ctx, []string{"minecraft.service", "terraria.service"})
	record("Consulta D-Bus do systemd", e)
	for _, name := range []string{"systemd-analyze", "journalctl"} {
		cmd := exec.CommandContext(ctx, "/usr/bin/"+name, "--version")
		cmd.Env = []string{"LC_ALL=C", "SYSTEMD_PAGER=cat"}
		record(name, cmd.Run())
	}
	record("Cópia e restauração temporárias", archiveSmoke(ctx))
	if err := json.NewEncoder(os.Stdout).Encode(struct {
		GOARCH, Revision string
		Hardware         instances.Hardware
		Units            []systembus.UnitReport
		Checks           []check
	}{runtime.GOARCH, rev, hardware, units, rows}); err != nil {
		return err
	}
	if failed {
		return errors.New("validação com pendências, consulte Checks")
	}
	return nil
}

// Use a private fixture only. Never read real worlds or their credentials.
func archiveSmoke(ctx context.Context) error {
	tmp, e := os.MkdirTemp("", "crias-validate-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	dir, out := filepath.Join(tmp, "game"), filepath.Join(tmp, "copies")
	for _, p := range []string{out, filepath.Join(dir, "config"), filepath.Join(dir, "worlds")} {
		if e = os.MkdirAll(p, 0700); e != nil {
			return e
		}
	}
	for name, content := range map[string]string{"config/serverconfig.txt": "port=7777\n", "worlds/test.wld": "fixture"} {
		if e = os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); e != nil {
			return e
		}
	}
	report, e := gameadmin.TerrariaBackup(ctx, dir, out, 1, false)
	if e != nil {
		return e
	}
	data, e := safefs.Local(report.Archive, 1<<20)
	if e != nil {
		return e
	}
	dst := filepath.Join(tmp, "restored")
	layout := worldzip.Layout{Terraria: true}
	if _, e = layout.Restore(ctx, report.Archive, sum(data), dst, true); e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(dst, "worlds/test.wld"))
	if e != nil {
		return e
	}
	if string(b) != "fixture" {
		return fmt.Errorf("conteúdo restaurado divergente")
	}
	return nil
}
