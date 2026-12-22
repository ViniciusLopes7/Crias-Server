package provision

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

var loaderNumber = regexp.MustCompile("^[0-9]{1,5}([.][0-9]{1,5}){1,3}(-beta)?$")

func loaderURL(s GameSpec) (string, error) {
	if s.Game != "minecraft" || s.Build != "" || s.File != "" || !loaderNumber.MatchString(s.LoaderVersion) {
		return "", errors.New("loader exige Minecraft oficial e -loader-version explícita")
	}
	if _, e := instances.RecommendedJava(s.Version); e != nil {
		return "", e
	}
	if s.Loader == "fabric" || s.Loader == "quilt" {
		if !loaderNumber.MatchString(s.InstallerVersion) {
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
	j := instances.PlanJava(r.Version).Suggested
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
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if e := cmd.Run(); e != nil {
		return "", fmt.Errorf("instalador %s: %w", r.Loader, e)
	}
	if e := os.Remove(installer); e != nil {
		return "", e
	}
	return checkLoaderOutput(r, stage)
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
		lib := filepath.Join(stage, "libraries/org/quiltmc/quilt-loader", r.LoaderVersion, "quilt-loader-"+r.LoaderVersion+".jar")
		if st, e := os.Stat(lib); e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return "", errors.New("biblioteca Quilt esperada ausente")
		}
		for _, name := range []string{"server.jar", "quilt-server-launch.jar"} {
			data, e := safefs.Local(filepath.Join(stage, name), packageLimit)
			if e != nil {
				return "", e
			}
			z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if e != nil {
				return "", e
			}
			if e = minecraftJar(z); e != nil {
				return "", e
			}
		}
		return "quilt-server-launch.jar", nil
	}
	args, e := gameadmin.LoaderArgs(stage, r.Loader, "server.jar", r.Java)
	if e != nil {
		return "", e
	}
	expected := "libraries/net/neoforged/neoforge/" + r.LoaderVersion + "/unix_args.txt"
	if r.Loader == "forge" {
		expected = "libraries/net/minecraftforge/forge/" + r.Version + "-" + r.LoaderVersion + "/unix_args.txt"
	}
	if len(args) < 2 || args[len(args)-2] != "@"+expected {
		return "", errors.New("unix_args.txt não corresponde ao loader solicitado")
	}
	dir := filepath.Dir(expected)
	file := r.Loader + "-" + filepath.Base(dir) + "-universal.jar"
	if st, e := os.Stat(filepath.Join(stage, dir, file)); e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		return "", errors.New("JAR universal do loader ausente")
	}
	return "server.jar", nil
}
