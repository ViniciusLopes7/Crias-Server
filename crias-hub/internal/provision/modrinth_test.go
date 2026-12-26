package provision

import (
	"bytes"
	"crypto/sha512"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func TestModrinthResolve(t *testing.T) {
	data := packFixture(t, nil, map[string]string{"minecraft": "1.21", "fabric-loader": "0.16.14"}, nil)
	hash := fmt.Sprintf("%x", sha512.Sum512(data))
	file := fmt.Sprintf(`{"url":"https://cdn.modrinth.com/data/abc/versions/def/test.mrpack","size":%d,"hashes":{"sha512":"%s"},"filename":"pack.mrpack","primary":true}`, len(data), hash)
	release := func(id, v, date, files string) string {
		return fmt.Sprintf(`{"id":"%s","version_number":"%s","game_versions":["1.21"],"loaders":["fabric"],"date_published":"%sT12:00:00Z","files":[%s]}`, id, v, date, files)
	}
	old := release("a", "1", "2026-01-01", file)
	latest := release("b", "2", "2026-02-01", file)
	catalog := "[" + old + "," + latest + "]"
	for _, tc := range []struct{ name, version, body, want string }{
		{"latest", "", catalog, "b"}, {"pin", "1", catalog, "a"}, {"ID", "b", catalog, "b"}, {"missing", "3", catalog, ""},
		{"ambiguous", "1", "[" + old + "," + old + "]", ""},
		{"bad hash", "", strings.ReplaceAll(catalog, hash, strings.Repeat("0", 128)), ""},
		{"origin", "", strings.ReplaceAll(catalog, "cdn.modrinth.com", "untrusted.example"), ""},
		{"wrong game", "", strings.ReplaceAll(catalog, "1.21", "1.20"), ""},
		{"wrong loader", "", strings.ReplaceAll(catalog, "fabric", "forge"), ""},
		{"multiple primaries", "", "[" + release("c", "1", "2026-01-01", file+","+file) + "]", ""},
		{"index conflict", "", strings.ReplaceAll(catalog, `"1.21"`, `"1.21.1"`), ""},
		{"no archive", "", strings.ReplaceAll(catalog, "pack.mrpack", "readme.txt"), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := officialSource{transport: gameHTTP(func(req *http.Request) (*http.Response, error) {
				raw := []byte(tc.body)
				if req.URL.Host == "cdn.modrinth.com" {
					raw = data
				} else if req.URL.String() != api+"project/demo/version" {
					t.Fatalf("unexpected request %v", req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(raw))}, nil
			})}
			q := PackQuery{Project: "demo", Version: tc.version, Minecraft: "1.21", Loader: "fabric"}
			if tc.name == "index conflict" {
				q.Minecraft = ""
			}
			r, got, e := src.fetchPack(t.Context(), q)
			if tc.want == "" {
				if e == nil || got != nil {
					t.Fatal("accepted invalid result")
				}
				return
			}
			if e != nil || r.ID != tc.want || !bytes.Equal(got, data) {
				t.Fatal(r.ID, e)
			}
		})
	}
	for _, bad := range []string{"../demo", "foo?data", "demo/x", ""} {
		if _, err := (officialSource{}).versions(t.Context(), PackQuery{Project: bad}); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestResolveCleanLoaders(t *testing.T) {
	for _, tc := range []struct{ mode, body, want string }{
		{"fabric", `[{"loader":{"version":"0.9.1"}},{"loader":{"version":"0.10.0"}},{"loader":{"version":"0.11.0","stable":false}}]`, "0.10.0"},
		{"quilt", `[{"loader":{"version":"0.30.1"}},{"loader":{"version":"0.31.0-beta"}}]`, "0.30.1"},
		{"neoforge", `<metadata><versioning><versions><version>21.1.5</version><version>21.2.9</version><version>21.1.20</version></versions></versioning></metadata>`, "21.1.20"},
		{"forge", `{"promos":{"1.21.1-latest":"52.1.10","1.21.1-recommended":"52.1.9"}}`, "52.1.9"},
		{"forge", `{"promos":{"1.21-latest":"51.0.0"}}`, ""},
	} {
		src := officialSource{transport: gameHTTP(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		s := GameSpec{Version: "1.21.1", Loader: tc.mode}
		err := src.resolveBase(t.Context(), &s)
		if (err != nil) != (tc.want == "") || s.LoaderVersion != tc.want {
			t.Fatal(tc.mode, s, err)
		}
	}
}

func TestForgeCDN(t *testing.T) {
	for _, bad := range []string{"https://edge.forgecdn.net.evil.org/files/123/004/a.jar", "https://edge.forgecdn.net/files/1/2/%2e%2e", "https://edge.forgecdn.net/files/1/2/a.jar?redirect=https://evil.org", "http://mediafilez.forgecdn.net/files/1/2/a.jar", "https://edge.forgecdn.net/files/1/2/%2Ffoo", "https://user@edge.forgecdn.net/files/1/2/x.jar"} {
		if _, ok := dependencyURL(bad); ok {
			t.Fatal(bad)
		}
	}
	f := sampleMod("mods/a.jar", "required")
	f.Downloads = []string{"https://edge.forgecdn.net/files/8889/041/a.jar"}
	raw := packFixture(t, []instances.PackFile{f}, nil, map[string]string{"overrides/icon.png": "icon"})
	p, e := planPack(&GameSpec{Game: "minecraft"}, raw, "", false)
	if e != nil || p.files[0].Downloads[0] != "https://mediafilez.forgecdn.net/files/8889/41/a.jar" || p.report.Overrides != 1 {
		t.Fatal(e)
	}
}
