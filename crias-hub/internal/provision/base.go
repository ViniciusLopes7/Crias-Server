package provision

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strconv"
)

func ResolveBase(ctx context.Context, s *GameSpec) error {
	return (officialSource{}).resolveBase(ctx, s)
}
func (src officialSource) resolveBase(ctx context.Context, s *GameSpec) error {
	if _, err := instances.RecommendedJava(s.Version); err != nil {
		return err
	}
	var endpoint string
	switch s.Loader {
	case "vanilla", "":
		s.Loader = ""
		return nil
	case "fabric":
		endpoint = "https://meta.fabricmc.net/v2/versions/loader/" + s.Version
		s.InstallerVersion = "1.0.3"
	case "quilt":
		endpoint = "https://meta.quiltmc.org/v3/versions/loader/" + s.Version
		s.InstallerVersion = "0.9.2"
	case "forge":
		endpoint = "https://files.minecraftforge.net/net/minecraftforge/forge/promotions_slim.json"
	case "neoforge":
		endpoint = "https://maven.neoforged.net/releases/net/neoforged/neoforge/maven-metadata.xml"
	default:
		return errors.New("loader inválido")
	}
	b, err := src.get(ctx, endpoint, 8<<20)
	if err != nil {
		return err
	}
	var best string
	add := func(v string) {
		if instances.ValidLoaderVersion(v) && !strings.Contains(v, "-") && (best == "" || newer(v, best)) {
			best = v
		}
	}
	switch s.Loader {
	case "fabric", "quilt":
		var rows []struct {
			Loader struct {
				Version string
				Stable  *bool
			}
		}
		if err = json.Unmarshal(b, &rows); err != nil {
			return err
		}
		for _, row := range rows {
			if row.Loader.Stable == nil || *row.Loader.Stable {
				add(row.Loader.Version)
			}
		}
	case "forge":
		var data struct{ Promos map[string]string }
		if err = json.Unmarshal(b, &data); err != nil {
			return err
		}
		add(data.Promos[s.Version+"-recommended"])
		if best == "" {
			add(data.Promos[s.Version+"-latest"])
		}
	case "neoforge":
		var data struct {
			Versions []string `xml:"versioning>versions>version"`
		}
		if err = xml.Unmarshal(b, &data); err != nil {
			return err
		}
		prefix := strings.TrimPrefix(s.Version, "1.")
		if !strings.Contains(prefix, ".") {
			prefix += ".0"
		}
		for _, v := range data.Versions {
			if strings.HasPrefix(v, prefix+".") {
				add(v)
			}
		}
	}
	if best == "" {
		return errors.New("não há loader estável para esta versão de Minecraft")
	}
	s.LoaderVersion = best
	return nil
}
func newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < min(len(x), len(y)); i++ {
		l, _ := strconv.Atoi(x[i])
		r, _ := strconv.Atoi(y[i])
		if l != r {
			return l > r
		}
	}
	return len(x) > len(y)
}
