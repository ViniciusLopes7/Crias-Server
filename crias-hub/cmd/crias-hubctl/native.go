package main

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const controller = "crias-hubctl"

var programs = []string{binary, controller}

type pair map[string][]byte

func (p pair) revision() (string, error) {
	var rev string
	for _, name := range programs {
		r, e := inspectProgram(p[name], name, true)
		if e != nil {
			return "", fmt.Errorf("%s: %w", name, e)
		}
		if rev != "" && rev != r {
			return "", errors.New("painel e controlador de commits diferentes")
		}
		rev = r
	}
	return rev, nil
}

func packNative(dir, output string) error {
	p := pair{}
	for _, name := range programs {
		data, e := safefs.Local(filepath.Join(dir, name), maxBinary)
		if e != nil {
			return e
		}
		p[name] = data
	}
	rev, e := p.revision()
	if e != nil {
		return e
	}
	dest, e := filepath.Abs(output)
	if e != nil {
		return e
	}
	parent := filepath.Dir(dest)
	if e = safefs.SafeDir(parent, false); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(parent, ".native-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	z := zip.NewWriter(tmp)
	for _, name := range programs {
		h := &zip.FileHeader{Name: "bin/" + name, Method: zip.Deflate}
		h.SetMode(0700)
		w, e := z.CreateHeader(h)
		if e != nil {
			return e
		}
		if _, e = w.Write(p[name]); e != nil {
			return e
		}
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = tmp.Sync(); e != nil {
		return e
	}
	if e = tmp.Close(); e != nil {
		return e
	}
	raw, e := safefs.Local(tmp.Name(), maxAsset)
	if e != nil {
		return e
	}
	if e = os.Link(tmp.Name(), dest); e != nil {
		return e
	}
	if e = safefs.SyncDir(parent); e != nil {
		return e
	}
	fmt.Printf("commit=%s sha256=%s\n", rev, sum(raw))
	return nil
}

func readNative(raw []byte) (pair, error) {
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil || len(z.File) != 2 {
		return nil, errors.New("esperado ZIP nativo com dois executáveis")
	}
	p := pair{}
	for _, f := range z.File {
		name, ok := strings.CutPrefix(f.Name, "bin/")
		if !ok || (name != controller && name != binary) || !f.Mode().IsRegular() || p[name] != nil || f.UncompressedSize64 > maxBinary {
			return nil, errors.New("entrada nativa inválida")
		}
		in, e := f.Open()
		if e != nil {
			return nil, e
		}
		data, e := safefs.Bounded(in, maxBinary)
		in.Close()
		if e != nil {
			return nil, e
		}
		p[name] = data
	}
	return p, nil
}

func assembleNative(image string, raw []byte) error {
	p, e := readNative(raw)
	if e != nil {
		return e
	}
	rev, e := p.revision()
	if e != nil {
		return e
	}
	bin := filepath.Join(image, "bin")
	if e = os.MkdirAll(bin, 0700); e != nil {
		return e
	}
	for _, name := range programs {
		path := filepath.Join(bin, name)
		if e = os.WriteFile(path, p[name], 0700); e != nil {
			return e
		}
		if e = os.Chmod(path, 0700); e != nil {
			return e
		}
		arg := "--version"
		if name == controller {
			arg = "--help"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, path, arg)
		cmd.Env = []string{"PATH=/nonexistent", "LC_ALL=C"}
		cmd.Dir = image
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = io.Discard
		e = cmd.Run()
		cancel()
		if e != nil || name == binary && !strings.HasPrefix(buf.String(), binary+" ") || name == controller && !strings.Contains(buf.String(), "native-update") {
			return fmt.Errorf("falha ao testar %s", name)
		}
	}
	return os.WriteFile(filepath.Join(image, "release"), []byte("go "+rev+" "+sum(raw)+"\n"), 0600)
}

func nativeCommand(action string, args []string) error {
	f := flag.NewFlagSet(action, flag.ContinueOnError)
	if action == "native-pack" {
		dir := f.String("dir", "", "pasta de binários")
		out := f.String("output", "", "novo ZIP")
		if e := f.Parse(args); e != nil {
			return e
		}
		if f.NArg() != 0 || *dir == "" || *out == "" {
			return errors.New("informe -dir e -output")
		}
		return packNative(*dir, *out)
	}
	root := f.String("root", "", "raiz privada absoluta")
	apply := action == "native-install" || action == "native-update"
	var file, hash string
	if apply {
		f.StringVar(&file, "file", "", "ZIP nativo")
		f.StringVar(&hash, "sha256", "", "SHA-256 confiável")
	}
	if e := f.Parse(args); e != nil {
		return e
	}
	if f.NArg() != 0 || !filepath.IsAbs(*root) || filepath.Clean(*root) == "/" {
		return errors.New("informe uma raiz privada absoluta")
	}
	var raw []byte
	if apply {
		if file == "" || !shaRE.MatchString(hash) {
			return errors.New("informe -file e -sha256")
		}
		var e error
		raw, e = safefs.Local(file, maxAsset)
		if e != nil {
			return e
		}
		if sum(raw) != hash {
			return errors.New("SHA-256 divergente")
		}
	}
	return imageTransaction(action, filepath.Clean(*root), ".crias-native", "native", apply, func(dir string) error { return assembleNative(dir, raw) })
}
