//go:build !hub_native

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

var requiredScripts = strings.Fields(`install.sh crias-bootstrap.sh crias-tui.sh crias-update.sh
minecraft/mc-manager.sh minecraft/setup-cron.sh minecraft/install-mcrcon.sh minecraft/voicechat-tools.sh
terraria/tt-manager.sh terraria/setup-cron.sh shared/lib/common.sh shared/lib/manager-common.sh shared/lib/setup-cron.sh`)

// The slim release has a flat root. Reject ambiguous layouts and never
// materialize archive permissions, devices or links.
func unpackAdmin(raw []byte, dir string) error {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return err
	}
	if len(z.File) > 4096 {
		return errors.New("ZIP com entradas demais")
	}
	seen := map[string]bool{}
	remaining := int64(maxAsset)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\r\n\t\x00") || seen[name] || f.Mode()&os.ModeType&^os.ModeDir != 0 {
			return fmt.Errorf("entrada ZIP inválida: %q", name)
		}
		seen[name] = true
		if f.FileInfo().IsDir() {
			continue
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return errors.New("ZIP excede limite expandido")
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		b, err := safefs.Bounded(r, remaining)
		r.Close()
		if err != nil {
			return err
		}
		remaining -= int64(len(b))
		mode := os.FileMode(0600)
		if strings.HasSuffix(name, ".sh") {
			mode = 0700
			cmd := exec.CommandContext(ctx, "/bin/bash", "--noprofile", "--norc", "-n")
			cmd.Env = []string{"LC_ALL=C"}
			cmd.Stdin = bytes.NewReader(b)
			if len(bytes.TrimSpace(b)) == 0 || bytes.IndexByte(b, 0) >= 0 || cmd.Run() != nil {
				return fmt.Errorf("script inválido ou verificação Bash indisponível: %q", name)
			}
		}
		path := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(path, b, mode); err != nil {
			return err
		}
	}
	for _, name := range append(requiredScripts, "config.env") {
		st, err := os.Lstat(filepath.Join(dir, name))
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return fmt.Errorf("arquivo obrigatório ausente ou vazio: %s", name)
		}
	}
	return nil
}

func adminStage(args []string) error {
	f := flag.NewFlagSet("admin-stage", flag.ContinueOnError)
	file := f.String("file", "", "ZIP slim")
	expected := f.String("sha256", "", "SHA-256 confiável")
	output := f.String("output", "", "diretório absoluto para preparação")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || !shaRE.MatchString(*expected) || !filepath.IsAbs(*output) {
		return errors.New("informe -file ZIP -sha256 HASH -output DIR absoluto")
	}
	raw, err := safefs.Local(*file, maxAsset)
	if err != nil {
		return err
	}
	if sum(raw) != *expected {
		return errors.New("SHA-256 divergente")
	}
	root := filepath.Clean(*output)
	if err = safefs.SafeDir(root, true); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(root, ".preparo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err = unpackAdmin(raw, stage); err != nil {
		return err
	}
	dest := filepath.Join(root, *expected)
	if err = unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, dest, unix.RENAME_NOREPLACE); err != nil {
		return err
	}
	if err = safefs.SyncDir(root); err != nil {
		return err
	}
	fmt.Printf("preparado=%s\n", dest)
	return nil
}

// Reproduce update_admin_targets in a private root. The game is explicit:
// the host's installed units must never select the cron tool for another root.
func assemble(stage, game string, raw []byte) error {
	src := filepath.Join(stage, "opt/crias-server")
	if err := unpackAdmin(raw, src); err != nil {
		return err
	}
	const lib = "usr/local/libexec/crias/"
	targets := map[string]string{"crias-tui.sh": "usr/local/bin/crias-tui", "crias-update.sh": "usr/local/bin/crias-update", game + "/setup-cron.sh": lib + "setup-cron.sh"}
	for _, path := range strings.Fields("minecraft/mc-manager.sh minecraft/install-mcrcon.sh minecraft/voicechat-tools.sh terraria/tt-manager.sh") {
		targets[path] = lib + filepath.Base(path)
	}
	entries, err := os.ReadDir(filepath.Join(src, "shared/lib"))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sh") {
			targets["shared/lib/"+entry.Name()] = lib + "lib/" + entry.Name()
		}
	}
	for from, to := range targets {
		b, err := safefs.Local(filepath.Join(src, from), maxAsset)
		if err != nil {
			return err
		}
		dest := filepath.Join(stage, to)
		if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0755)
		if strings.HasPrefix(to, lib+"lib/") {
			mode = 0644
		}
		if err = os.WriteFile(dest, b, mode); err != nil {
			return err
		}
		if err = os.Chmod(dest, mode); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(stage, "release"), []byte(game+" "+sum(raw)+"\n"), 0600)
}

func adminTransaction(action string, args []string) error {
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	root := f.String("root", "", "raiz privada absoluta")
	file := f.String("file", "", "ZIP slim")
	hash := f.String("sha256", "", "SHA-256 do ZIP")
	game := f.String("game", "", "minecraft ou terraria")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 || !filepath.IsAbs(*root) {
		return errors.New("informe -root absoluto")
	}
	apply := action == "admin-apply"
	var raw []byte
	var err error
	if apply {
		if (*game != "minecraft" && *game != "terraria") || !shaRE.MatchString(*hash) {
			return errors.New("informe jogo e SHA-256 confiável")
		}
		raw, err = safefs.Local(*file, maxAsset)
		if err != nil {
			return err
		}
		if sum(raw) != *hash {
			return errors.New("SHA-256 divergente")
		}
	} else if *file+*game+*hash != "" {
		return errors.New("use somente -root")
	}
	return imageTransaction(action, *root, adminStore, "current", apply, func(image string) error { return assemble(image, *game, raw) })
}

const adminStore = ".crias-admin"
const legacyUsage = "\ncrias-hubctl admin-apply -root DIR -game minecraft|terraria -file ZIP -sha256 HASH\ncrias-hubctl admin-status|admin-rollback -root DIR\ncrias-hubctl admin-stage -file ZIP -sha256 HASH -output DIR"

func legacyCommand(action string, args []string) error {
	switch action {
	case "admin-apply", "admin-status", "admin-rollback":
		if os.Geteuid() == 0 {
			return errors.New("execute sem sudo")
		}
		return adminTransaction(action, args)
	case "admin-stage":
		if os.Geteuid() == 0 {
			return errors.New("execute sem sudo")
		}
		return adminStage(args)
	}
	return errors.New("operação inválida")
}
