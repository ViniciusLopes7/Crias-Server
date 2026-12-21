package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const binary = "crias-tui-next"
const project = "ViniciusLopes7/Crias-Server"
const maxBinary = 64 << 20
const maxAsset = 128 << 20

var shaRE = regexp.MustCompile(`^[a-f0-9]{64}$`)
var commitRE = regexp.MustCompile(`^[a-f0-9]{40}$`)

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func inspect(b []byte) (string, error) {
	return inspectProgram(b, binary, false)
}
func inspectProgram(b []byte, name string, native bool) (string, error) {
	info, err := buildinfo.Read(bytes.NewReader(b))
	if err != nil || info.Path != "github.com/"+project+"/crias-hub/cmd/"+name {
		return "", errors.New("binário alheio ao Hub")
	}
	settings := map[string]string{}
	for _, v := range info.Settings {
		settings[v.Key] = v.Value
	}
	revision := settings["vcs.revision"]
	if settings["GOOS"] != "linux" || settings["GOARCH"] != "amd64" || settings["vcs.modified"] != "false" || !commitRE.MatchString(revision) {
		return "", errors.New("requer build Linux AMD64 de commit limpo com metadados Git")
	}
	if native && (settings["CGO_ENABLED"] != "0" || settings["-buildmode"] != "exe" || name == controller && settings["-tags"] != "hub_native") {
		return "", errors.New("build incompatível com distribuição nativa")
	}
	return revision, nil
}

// Extract only the executable in memory. Never write package paths to disk.

func fromPackage(raw []byte, rev string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	payload, err := safefs.Bounded(gz, maxAsset)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(bytes.NewReader(payload))
	files := map[string]string{}
	var exe, manifest, source []byte
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		name := strings.TrimPrefix(h.Name, "./")
		if h.Typeflag == tar.TypeDir {
			continue
		}
		if !fs.ValidPath(name) || name == "." || h.Typeflag != tar.TypeReg || files[name] != "" || len(files) >= 4096 {
			return nil, errors.New("entrada de pacote inválida ou duplicada")
		}
		b, err := safefs.Bounded(tr, maxBinary)
		if err != nil {
			return nil, err
		}
		files[name] = sum(b)
		switch name {
		case "bin/" + binary:
			exe = b
		case "SOURCE_COMMIT":
			source = b
		case "SHA256SUMS":
			manifest = b
		}
	}
	if len(exe) == 0 || len(manifest) == 0 || strings.TrimSpace(string(source)) != rev {
		return nil, errors.New("origem do pacote divergente ou incompleta")
	}
	delete(files, "SHA256SUMS")
	for _, line := range strings.Split(strings.TrimSuffix(string(manifest), "\n"), "\n") {
		hash, path, ok := strings.Cut(line, "  ./")
		if !ok || !shaRE.MatchString(hash) || files[path] != hash {
			return nil, errors.New("manifesto interno inconsistente")
		}
		delete(files, path)
	}
	if len(files) > 0 {
		return nil, errors.New("arquivo sem checksum")
	}
	actual, err := inspect(exe)
	if err != nil || actual != rev {
		return nil, errors.New("commit do executável divergente")
	}
	return exe, nil
}

func fetch(ctx context.Context, url string, limit int64) ([]byte, error) {
	client := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		host := req.URL.Hostname()
		if len(via) > 5 || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Port() != "" || (host != "github.com" && host != "release-assets.githubusercontent.com" && host != "objects.githubusercontent.com") {
			return errors.New("redirecionamento recusado")
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("falha ao buscar pacote oficial")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	return safefs.Bounded(resp.Body, limit)
}

func acquire(ctx context.Context, file, release, expected string) ([]byte, error) {
	if !shaRE.MatchString(expected) {
		return nil, errors.New("informe SHA-256 confiável da origem")
	}
	if release != "" && !commitRE.MatchString(release) {
		return nil, errors.New("commit de release inválido")
	}
	var raw []byte
	var err error
	if file != "" {
		raw, err = safefs.Local(file, maxAsset)
	} else if release != "" {
		url := fmt.Sprintf("https://github.com/%s/releases/download/hub-test-%s/crias-hub-test-linux-amd64-%s.tar.gz", project, release, release[:12])
		raw, err = fetch(ctx, url, maxAsset)
	} else {
		return nil, errors.New("informe -file ou -release")
	}
	if err != nil {
		return nil, err
	}
	if sum(raw) != expected {
		return nil, errors.New("SHA-256 divergente")
	}
	if release != "" {
		return fromPackage(raw, release)
	}
	if len(raw) > maxBinary {
		return nil, errors.New("binário grande demais")
	}
	return raw, nil
}
