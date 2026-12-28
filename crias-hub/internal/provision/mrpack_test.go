package provision

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

func packFixture(t *testing.T, files []instances.PackFile, deps map[string]string, entries map[string]string) []byte {
	t.Helper()
	if entries == nil {
		entries = map[string]string{}
	}
	if deps == nil {
		deps = map[string]string{"minecraft": "1.21"}
	}
	idx, e := json.Marshal(map[string]any{"name": "Lab", "versionId": "1", "game": "minecraft", "formatVersion": 1, "dependencies": deps, "files": files})
	if e != nil {
		t.Fatal(e)
	}
	entries["modrinth.index.json"] = string(idx)
	b, e := os.ReadFile(fixtureGame(t, entries).File)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func sampleMod(name, env string) instances.PackFile {
	return instances.PackFile{Path: name, FileSize: 3, Env: map[string]string{"server": env}, Downloads: []string{"https://cdn.modrinth.com/data/abc/versions/def/demo.jar"}, Hashes: map[string]string{"sha512": fmt.Sprintf("%x", sha512.Sum512([]byte("mod")))}}
}
func TestServerPack(t *testing.T) {
	files := []instances.PackFile{sampleMod("mods/common.jar", "required"), sampleMod("mods/client.jar", "unsupported"), sampleMod("mods/optional.jar", "optional")}
	data := packFixture(t, files, map[string]string{"minecraft": "1.21", "fabric-loader": "0.16.14"}, map[string]string{"overrides/config/shared": "base", "server-overrides/config/shared": "server", "client-overrides/config/client": "client"})
	for _, optional := range []bool{false, true} {
		s := GameSpec{Game: "minecraft", InstallerVersion: "1.0.3"}
		p, e := planPack(&s, data, "", optional)
		if e != nil {
			t.Fatal(e)
		}
		want := 1
		if optional {
			want++
		}
		if s.Version != "1.21" || s.Loader != "fabric" || s.LoaderVersion != "0.16.14" || p.report.ClientSkipped != 1 || p.report.Downloads != want || p.report.Overrides != 1 {
			t.Fatal(s, p.report)
		}
		dest := t.TempDir()
		calls := 0
		body := "mod"
		src := officialSource{gameHTTP(func(req *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		if e = p.write(t.Context(), dest, src); e != nil {
			t.Fatal(e)
		}
		if calls != want || len(p.report.Selected) != want || len(p.report.SkippedClient) != 1 || len(p.report.OverridePaths) != 1 {
			t.Fatal(calls)
		}
		b, e := os.ReadFile(dest + "/config/shared")
		if e != nil || string(b) != "server" {
			t.Fatal(e)
		}
		for _, name := range []string{"config/client", "mods/client.jar"} {
			if _, e = os.Stat(filepath.Join(dest, name)); !os.IsNotExist(e) {
				t.Fatal(name)
			}
		}
		if e = p.write(t.Context(), dest, src); e == nil {
			t.Fatal("overwritten")
		}
		for _, corrupt := range []string{"bad", "mo", "mod!"} {
			body = corrupt
			if e = p.write(t.Context(), t.TempDir(), src); e == nil {
				t.Fatal("accepted corrupt mod")
			}
		}
	}
}

func TestPackReject(t *testing.T) {
	f := sampleMod("mods/test.jar", "required")
	for _, name := range []string{"../x", "mods/../x", "eula.txt", "server.properties", "runtime.env", "world/level.dat", "libraries/file", "mods/../server.jar"} {
		raw := packFixture(t, nil, nil, map[string]string{"server-overrides/" + name: "other"})
		if _, e := planPack(&GameSpec{}, raw, "", false); e == nil {
			t.Fatal(name)
		}
	}
	for _, u := range []string{"https://other.invalid/data/a", "https://cdn.modrinth.com@other.invalid/data/a", "https://cdn.modrinth.com/data/%2e%2e/a", "http://cdn.modrinth.com/data/a"} {
		if modURL(u) {
			t.Fatal(u)
		}
	}
	for _, raw := range [][]byte{
		packFixture(t, []instances.PackFile{f, f}, nil, nil),
		packFixture(t, []instances.PackFile{f}, nil, map[string]string{"overrides/mods/test.jar": "replace"}),
		packFixture(t, nil, map[string]string{"minecraft": "1.21", "neoforge": "21.1.1", "forge": "52.1.2"}, nil),
		packFixture(t, nil, nil, map[string]string{"overrides/config/x": "x", "overrides/config/x/a": "a"}),
	} {
		if _, e := planPack(&GameSpec{Game: "minecraft"}, raw, "", false); e == nil {
			t.Fatal("invalid input accepted")
		}
	}
	if _, e := planPack(&GameSpec{}, packFixture(t, nil, nil, nil), strings.Repeat("a", 64), false); e == nil {
		t.Fatal("changed archive")
	}
}

func TestPackFailedPublication(t *testing.T) {
	data := packFixture(t, nil, nil, map[string]string{"overrides/config/test": "data"})
	s := GameSpec{Game: "minecraft", Output: filepath.Join(t.TempDir(), "server")}
	p, e := planPack(&s, data, "", false)
	if e != nil {
		t.Fatal(e)
	}
	jar, e := os.ReadFile(fixtureGame(t, map[string]string{"META-INF/MANIFEST.MF": "Main-Class: Lab\n"}).File)
	if e != nil {
		t.Fatal(e)
	}
	s.SHA256 = fmt.Sprintf("%x", sha256.Sum256(jar))
	load := func(*InstallReport) ([]byte, error) { return jar, nil }
	p.overrides["config/test"].CRC32 ^= 1
	if _, e = stageGame(t.Context(), s, labHost, true, p, load); e == nil {
		t.Fatal("bad CRC published")
	}
	entries, e := os.ReadDir(filepath.Dir(s.Output))
	if e != nil || len(entries) != 0 {
		t.Fatal(entries, e)
	}
	p.overrides["config/test"].CRC32 ^= 1
	if _, e = stageGame(t.Context(), s, labHost, true, p, load); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(s.Output + "/.crias-pack.json"); e != nil {
		t.Fatal(e)
	}
}

func TestModRetry(t *testing.T) {
	for _, code := range []int{503, 403, 302} {
		calls := 0
		src := officialSource{gameHTTP(func(req *http.Request) (*http.Response, error) {
			calls++
			status := code
			if calls > 1 {
				status = 200
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("mod"))}, nil
		})}
		data, err := src.getMod(t.Context(), "https://cdn.modrinth.com/data/abc/versions/def/demo.jar", 3)
		if code == 503 {
			if err != nil || calls != 2 || string(data) != "mod" {
				t.Fatal(err, calls)
			}
		} else if err == nil || calls != 1 {
			t.Fatal(code, err, calls)
		}
	}
}

func TestReuseVerifiedMods(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "mods"), 0700); err != nil {
		t.Fatal(err)
	}
	item := sampleMod("mods/common.jar", "required")
	file := filepath.Join(dir, item.Path)
	for _, body := range []string{"mod", "bad", "link"} {
		t.Run(body, func(t *testing.T) {
			if body == "link" {
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "original"), []byte("mod"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("../original", file); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(file, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			calls := 0
			src := officialSource{gameHTTP(func(req *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("mod"))}, nil
			})}
			p := &serverPack{reuseDir: dir, files: []instances.PackFile{item}}
			dest := t.TempDir()
			if err := p.write(t.Context(), dest, src); err != nil {
				t.Fatal(err)
			}
			want := 0
			if body == "mod" {
				want = 1
			}
			if b, e := os.ReadFile(filepath.Join(dest, item.Path)); e != nil || string(b) != "mod" || p.report.Reused != want || p.report.ReusedBytes != int64(3*want) || calls != 1-want {
				t.Fatal(e, calls, p.report)
			}
		})
	}
}

func TestStreamOverride(t *testing.T) {
	body := strings.Repeat("abc", 40000)
	data := packFixture(t, nil, nil, map[string]string{"overrides/kubejs/config/test.json": body})
	p, err := planPack(&GameSpec{Game: "minecraft"}, data, "", false)
	if err != nil {
		t.Fatal(err)
	}
	f := p.overrides["kubejs/config/test.json"]
	if f == nil {
		t.Fatal("missing override")
	}
	var out strings.Builder
	buf := make([]byte, 1024)
	if err := streamOverride(t.Context(), f, &out, buf); err != nil || out.String() != body {
		t.Fatal(err, out.Len())
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := streamOverride(ctx, f, io.Discard, buf); err != context.Canceled {
		t.Fatal(err)
	}
	f.CRC32 ^= 1
	if err := streamOverride(t.Context(), f, io.Discard, buf); err == nil {
		t.Fatal("accepted bad CRC")
	}
}
