package provision

import (
	"context"
	"crypto/sha1" // Mojang catalog identifiers only. Installation requires SHA-256.
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const packageLimit = 256 << 20
const catalogURL = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"

var buildNumber = regexp.MustCompile("^[1-9][0-9]{3,5}$")

type downloadStatus struct {
	host string
	code int
}

func (e downloadStatus) Error() string { return fmt.Sprintf("%s retornou HTTP %d", e.host, e.code) }

type officialSource struct{ transport http.RoundTripper }

func (src officialSource) get(ctx context.Context, url string, limit int64) ([]byte, error) {
	client := http.Client{Transport: src.transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "Crias-Server/Hub (https://github.com/ViniciusLopes7/Crias-Server)")
	resp, e := client.Do(req)
	if e != nil {
		return nil, fmt.Errorf("download de %s: %w", req.URL.Host, e)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, downloadStatus{req.URL.Host, resp.StatusCode}
	}
	if resp.ContentLength > limit {
		return nil, errors.New("download maior que o limite")
	}
	return safefs.Bounded(resp.Body, limit)
}

func (src officialSource) mojang(ctx context.Context, url, expected string, limit int64) ([]byte, error) {
	if len(expected) != 40 {
		return nil, errors.New("identificador Mojang inválido")
	}
	if _, e := hex.DecodeString(expected); e != nil {
		return nil, e
	}
	data, e := src.get(ctx, url, limit)
	if e != nil {
		return nil, e
	}
	if fmt.Sprintf("%x", sha1.Sum(data)) != expected {
		return nil, errors.New("conteúdo divergente do manifesto Mojang")
	}
	return data, nil
}

// Only fetch reconstructed URLs at fixed origins, never arbitrary catalog links.
func (src officialSource) download(ctx context.Context, r *InstallReport) ([]byte, error) {
	if r.Game == "terraria" {
		if !buildNumber.MatchString(r.Build) {
			return nil, errors.New("informe -build numérico do Terraria")
		}
		r.URL = "https://terraria.org/api/download/pc-dedicated-server/terraria-server-" + r.Build + ".zip"
		return src.get(ctx, r.URL, packageLimit)
	}
	if r.Build != "" {
		return nil, errors.New("-build é exclusivo do Terraria")
	}
	catalog, e := src.get(ctx, catalogURL, 8<<20)
	if e != nil {
		return nil, e
	}
	type entry struct{ ID, Type, URL, SHA1 string }
	var index struct{ Versions []entry }
	if e = json.Unmarshal(catalog, &index); e != nil {
		return nil, e
	}
	var selected *entry
	for _, item := range index.Versions {
		if item.ID == r.Version && item.Type == "release" {
			if selected != nil {
				return nil, errors.New("versão duplicada no catálogo")
			}
			selected = &item
		}
	}
	if selected == nil {
		return nil, errors.New("versão estável não encontrada na Mojang")
	}
	metaURL := "https://piston-meta.mojang.com/v1/packages/" + selected.SHA1 + "/" + r.Version + ".json"
	if selected.URL != metaURL {
		return nil, errors.New("URL de versão Mojang inesperada")
	}
	raw, e := src.mojang(ctx, metaURL, selected.SHA1, 8<<20)
	if e != nil {
		return nil, e
	}
	var metadata struct {
		ID, Type  string
		Downloads struct {
			Server struct {
				URL, SHA1 string
				Size      int64
			}
		}
	}
	if e = json.Unmarshal(raw, &metadata); e != nil {
		return nil, e
	}
	server := metadata.Downloads.Server
	if metadata.ID != r.Version || metadata.Type != "release" || server.Size < 1 || server.Size > packageLimit {
		return nil, errors.New("metadados do servidor inválidos")
	}
	r.URL = "https://piston-data.mojang.com/v1/objects/" + server.SHA1 + "/server.jar"
	if r.URL != server.URL {
		return nil, errors.New("URL de servidor Mojang inesperada")
	}
	data, e := src.mojang(ctx, r.URL, server.SHA1, server.Size)
	if e == nil && int64(len(data)) != server.Size {
		return nil, errors.New("tamanho do JAR divergente")
	}
	return data, e
}

func InstallOfficial(ctx context.Context, s GameSpec, h instances.Hardware, apply bool) (InstallReport, error) {
	return installDistribution(ctx, s, h, apply, nil)
}

type distributionSnapshot struct {
	spec GameSpec
	url  string
	data []byte
}

func installDistribution(ctx context.Context, s GameSpec, h instances.Hardware, apply bool, pack *serverPack) (InstallReport, error) {
	return stageGame(ctx, s, h, apply, pack, func(r *InstallReport) ([]byte, error) {
		if s.File != "" {
			return nil, errors.New("não combine -official e -file")
		}
		key := s
		key.download = nil
		key.SHA256 = ""
		key.AcceptEULA = false
		if snap := s.download; snap != nil {
			if apply && snap.spec == key && snap.data != nil {
				r.URL = snap.url
				return snap.data, nil
			}
		}
		download, cancel := context.WithTimeout(ctx, 4*time.Minute)
		defer cancel()
		var data []byte
		var err error
		if s.Loader != "" || s.LoaderVersion != "" || s.InstallerVersion != "" {
			url, e := loaderURL(s)
			if e != nil {
				return nil, e
			}
			r.URL = url
			data, err = (officialSource{}).get(download, url, packageLimit)
		} else {
			data, err = (officialSource{}).download(download, r)
		}
		if !apply && s.download != nil && err == nil {
			*s.download = distributionSnapshot{spec: key, url: r.URL, data: data}
		}
		return data, err
	})
}
