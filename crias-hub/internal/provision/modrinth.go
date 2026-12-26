package provision

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

const api = "https://api.modrinth.com/v2/"

var slugPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

type Project struct {
	Slug, Title, Description string
	Downloads                int64
}
type PackQuery struct{ Project, Version, Minecraft, Loader string }
type Release struct {
	ID        string
	Number    string   `json:"version_number"`
	Games     []string `json:"game_versions"`
	Loaders   []string
	Published time.Time `json:"date_published"`
	Files     []struct {
		Filename, URL string
		Size          int64
		Primary       bool
		Hashes        map[string]string
	} `json:"files,omitempty"`
}

func SearchPacks(ctx context.Context, q string) ([]Project, error) {
	data, err := (officialSource{}).get(ctx, api+"search?query="+url.QueryEscape(q)+"&facets="+url.QueryEscape(`[["project_type:modpack"]]`), 4<<20)
	if err != nil {
		return nil, err
	}
	var out struct{ Hits []Project }
	if err = json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return out.Hits, nil
}
func PackVersions(ctx context.Context, q PackQuery) ([]Release, error) {
	return (officialSource{}).versions(ctx, q)
}
func (src officialSource) versions(ctx context.Context, q PackQuery) ([]Release, error) {
	if !slugPattern.MatchString(q.Project) {
		return nil, errors.New("slug ou ID inválido")
	}
	b, err := src.get(ctx, api+"project/"+q.Project+"/version", 32<<20)
	if err != nil {
		return nil, err
	}
	var all []Release
	if err = json.Unmarshal(b, &all); err != nil {
		return nil, err
	}
	var out []Release
	for _, r := range all {
		if q.Version != "" && r.ID != q.Version && r.Number != q.Version {
			continue
		}
		if q.Minecraft != "" && !slices.Contains(r.Games, q.Minecraft) || q.Loader != "" && !slices.Contains(r.Loaders, q.Loader) {
			continue
		}
		for _, f := range r.Files {
			if strings.HasSuffix(strings.ToLower(f.Filename), ".mrpack") {
				out = append(out, r)
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("nenhum MRPack compatível com a seleção")
	}
	slices.SortStableFunc(out, func(a, b Release) int { return b.Published.Compare(a.Published) })
	return out, nil
}
func FetchPack(ctx context.Context, q PackQuery) (Release, []byte, error) {
	return (officialSource{}).fetchPack(ctx, q)
}
func (src officialSource) fetchPack(ctx context.Context, q PackQuery) (Release, []byte, error) {
	list, err := src.versions(ctx, q)
	if err != nil {
		return Release{}, nil, err
	}
	r := list[0]
	if q.Version != "" && len(list) > 1 {
		i := slices.IndexFunc(list, func(v Release) bool { return v.ID == q.Version })
		if i < 0 {
			return Release{}, nil, errors.New("versão ambígua, use o ID")
		}
		r = list[i]
	}
	selected, count, primary := -1, 0, 0
	for i, f := range r.Files {
		if !strings.HasSuffix(strings.ToLower(f.Filename), ".mrpack") {
			continue
		}
		count++
		if f.Primary {
			primary++
			selected = i
		} else if selected < 0 {
			selected = i
		}
	}
	if count > 1 && primary != 1 {
		return r, nil, errors.New("mais de um MRPack sem prioridade única")
	}
	f := r.Files[selected]
	if !modURL(f.URL) || f.Size < 1 || f.Size > packageLimit || len(f.Hashes["sha512"]) != 128 {
		return r, nil, errors.New("origem, tamanho ou hash do pacote inválido")
	}
	b, err := src.get(ctx, f.URL, f.Size)
	if err != nil {
		return r, nil, err
	}
	if int64(len(b)) != f.Size || fmt.Sprintf("%x", sha512.Sum512(b)) != f.Hashes["sha512"] {
		return r, nil, errors.New("tamanho ou SHA-512 do pacote divergente")
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return r, nil, err
	}
	idx, err := instances.ReadPackIndex(z)
	if err != nil {
		return r, nil, err
	}
	mc := idx.Dependencies["minecraft"]
	mode := "vanilla"
	for name := range idx.Dependencies {
		if name != "minecraft" {
			if mode != "vanilla" {
				return r, nil, errors.New("múltiplos loaders")
			}
			mode = strings.TrimSuffix(name, "-loader")
		}
	}
	if (mode != "vanilla" && !slices.Contains(r.Loaders, mode)) || !slices.Contains(r.Games, mc) || q.Minecraft != "" && mc != q.Minecraft || q.Loader != "" && q.Loader != mode {
		return r, nil, errors.New("índice incompatível com a seleção")
	}
	return r, b, nil
}
