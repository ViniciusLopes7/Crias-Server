package instances

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// QuiltArgs requires both executable JARs but launches only Quilt.
func QuiltArgs(dir, version string) ([]string, error) {
	if version == "" || version == "." || version == ".." || strings.ContainsAny(version, "/\\") {
		return nil, errors.New("versão Quilt inválida")
	}
	lib := filepath.Join(dir, "libraries/org/quiltmc/quilt-loader", version, "quilt-loader-"+version+".jar")
	if _, err := canonical(lib); err != nil {
		return nil, err
	}
	for _, name := range []string{lib, filepath.Join(dir, "server.jar"), filepath.Join(dir, "quilt-server-launch.jar")} {
		st, err := os.Lstat(name)
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > 256<<20 {
			return nil, errors.New("JAR Quilt ausente, indireto ou inválido")
		}
		z, err := zip.OpenReader(name)
		if err != nil {
			return nil, err
		}
		if name != lib {
			err = MinecraftJar(&z.Reader)
		} else if len(z.File) == 0 {
			err = errors.New("biblioteca Quilt vazia")
		}
		if err = errors.Join(err, z.Close()); err != nil {
			return nil, err
		}
	}
	return []string{"-jar", "quilt-server-launch.jar", "nogui"}, nil
}

// MinecraftJar checks archive integrity and the executable manifest.
func MinecraftJar(z *zip.Reader) error {
	var manifest *zip.File
	remaining := uint64(512 << 20)
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || f.UncompressedSize64 > remaining {
			return errors.New("entrada JAR inválida ou excessiva")
		}
		remaining -= f.UncompressedSize64
		if f.Name == "META-INF/MANIFEST.MF" {
			if manifest != nil || !f.Mode().IsRegular() {
				return errors.New("manifesto JAR ambíguo")
			}
			manifest = f
		} else {
			src, e := f.Open()
			if e != nil {
				return e
			}
			_, e = io.Copy(io.Discard, src)
			if e = errors.Join(e, src.Close()); e != nil {
				return e
			}
		}
	}
	if manifest == nil {
		return errors.New("manifesto JAR ausente")
	}
	src, e := manifest.Open()
	if e != nil {
		return e
	}
	defer src.Close()
	b, e := safefs.Bounded(src, 1<<20)
	if e != nil {
		return e
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if line == "" {
			break
		}
		k, v, _ := strings.Cut(line, ": ")
		if strings.EqualFold(k, "Main-Class") && strings.TrimSpace(v) != "" {
			return nil
		}
	}
	return errors.New("JAR sem Main-Class")
}
