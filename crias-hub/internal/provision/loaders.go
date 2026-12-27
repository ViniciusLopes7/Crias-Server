package provision

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

func loaderURL(s GameSpec) (string, error) {
	if s.Game != "minecraft" || s.Build != "" || s.File != "" || !instances.ValidLoaderVersion(s.LoaderVersion) {
		return "", errors.New("loader exige Minecraft oficial e -loader-version explícita")
	}
	if _, e := instances.RecommendedJava(s.Version); e != nil {
		return "", e
	}
	if s.Loader == "fabric" || s.Loader == "quilt" {
		if !instances.ValidLoaderVersion(s.InstallerVersion) {
			return "", errors.New("informe -installer-version")
		}
	} else if s.InstallerVersion != "" {
		return "", errors.New("-installer-version somente para Fabric e Quilt")
	}
	v := s.LoaderVersion
	switch s.Loader {
	case "fabric":
		return fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/%s/server/jar", s.Version, v, s.InstallerVersion), nil
	case "quilt":
		return fmt.Sprintf("https://maven.quiltmc.org/repository/release/org/quiltmc/quilt-installer/%[1]s/quilt-installer-%[1]s.jar", s.InstallerVersion), nil
	case "forge":
		return fmt.Sprintf("https://maven.minecraftforge.net/net/minecraftforge/forge/%[1]s/forge-%[1]s-installer.jar", s.Version+"-"+v), nil
	case "neoforge":
		return fmt.Sprintf("https://maven.neoforged.net/releases/net/neoforged/neoforge/%[1]s/neoforge-%[1]s-installer.jar", v), nil
	}
	return "", errors.New("loader desconhecido")
}

func jarEntry(z *zip.Reader, name string) ([]byte, error) {
	var entry *zip.File
	for _, f := range z.File {
		if f.Name == name {
			if entry != nil {
				return nil, errors.New("entrada duplicada no instalador")
			}
			entry = f
		}
	}
	if entry == nil {
		return nil, fmt.Errorf("entrada ausente: %s", name)
	}
	in, e := entry.Open()
	if e != nil {
		return nil, e
	}
	defer in.Close()
	return safefs.Bounded(in, 2<<20)
}

func loaderProfile(s GameSpec, z *zip.Reader) error {
	manifest, e := jarEntry(z, "META-INF/MANIFEST.MF")
	if e != nil {
		return e
	}
	main := map[string]string{"fabric": "net.fabricmc.installer.ServerLauncher", "quilt": "org.quiltmc.installer.Main", "forge": "net.minecraftforge.installer.SimpleInstaller", "neoforge": "net.minecraftforge.installer.SimpleInstaller"}[s.Loader]
	lines := "\n" + strings.ReplaceAll(string(manifest), "\r", "") + "\n"
	if main == "" || !strings.Contains(lines, "\nMain-Class: "+main+"\n") {
		return errors.New("classe do instalador divergente")
	}
	switch s.Loader {
	case "fabric", "quilt":
		if !strings.Contains(lines, "\nImplementation-Version: "+s.InstallerVersion+"\n") {
			return errors.New("versão do instalador divergente")
		}
		if s.Loader == "quilt" {
			return nil
		}
		b, e := jarEntry(z, "install.properties")
		if e != nil {
			return e
		}
		props := "\n" + strings.ReplaceAll(string(b), "\r", "") + "\n"
		if !strings.Contains(props, "\ngame-version="+s.Version+"\n") || !strings.Contains(props, "\nfabric-loader-version="+s.LoaderVersion+"\n") {
			return errors.New("launcher Fabric divergente")
		}
	default:
		b, e := jarEntry(z, "install_profile.json")
		if e != nil {
			return e
		}
		var p struct{ Minecraft, Version string }
		expected := "neoforge-" + s.LoaderVersion
		if s.Loader == "forge" {
			expected = s.Version + "-forge-" + s.LoaderVersion
		}
		if json.Unmarshal(b, &p) != nil || p.Minecraft != s.Version || p.Version != expected {
			return errors.New("perfil do instalador incompatível com Minecraft ou loader")
		}
	}
	return nil
}

func installLoader(ctx context.Context, r InstallReport, stage string, data []byte) (string, error) {
	if r.Loader == "" || r.Loader == "fabric" {
		return "server.jar", os.WriteFile(filepath.Join(stage, "server.jar"), data, 0600)
	}
	j := instances.PlanJava(r.Version).LocalRuntime()
	if j == nil {
		return "", fmt.Errorf("instale OpenJDK %d antes de aplicar", r.Java)
	}
	installer := filepath.Join(stage, ".installer.jar")
	if e := os.WriteFile(installer, data, 0600); e != nil {
		return "", e
	}
	args := []string{"-jar", ".installer.jar", "--installServer"}
	if r.Loader == "quilt" {
		args = []string{"-jar", ".installer.jar", "install", "server", r.Version, r.LoaderVersion, "--install-dir=.", "--download-server"}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, j.Path, args...)
	cmd.Dir = stage
	if !r.QuietInstaller {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if e := cmd.Run(); e != nil {
		return "", fmt.Errorf("instalador %s: %w", r.Loader, e)
	}
	if e := os.Remove(installer); e != nil {
		return "", e
	}
	jar, err := checkLoaderOutput(r, stage)
	if err != nil {
		return "", err
	}
	// Only the fresh, validated stage, before overrides or local data arrive.
	if r.Loader == "forge" || r.Loader == "neoforge" {
		if err = discardInstallerLog(stage); err != nil {
			return "", err
		}
	}
	return jar, nil
}

func discardInstallerLog(stage string) error {
	name := filepath.Join(stage, ".installer.jar.log")
	st, err := os.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return errors.New("log de instalação inválido")
	}
	return os.Remove(name)
}

func checkLoaderOutput(r InstallReport, stage string) (string, error) {
	e := filepath.WalkDir(stage, func(name string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return errors.New("arquivo indireto no resultado do instalador")
		}
		return nil
	})
	if e != nil {
		return "", e
	}
	if r.Loader == "quilt" {
		_, err := instances.QuiltArgs(stage, r.LoaderVersion)
		return "quilt-server-launch.jar", err
	}
	_, e = instances.ForgeArgs(stage, r.Loader, r.Version, r.LoaderVersion, r.Java)
	return "server.jar", e
}
