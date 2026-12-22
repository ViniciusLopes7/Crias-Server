package provision

import (
	"crypto/sha1"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type gameHTTP func(*http.Request) (*http.Response, error)

func (f gameHTTP) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestOfficialCatalog(t *testing.T) {
	for _, mode := range []string{"ok", "snapshot", "duplicate", "metadata-host", "metadata-hash", "wrong-release", "jar-host", "jar-size", "jar-hash", "bad-json"} {
		t.Run(mode, func(t *testing.T) {
			jar := "jar"
			id := fmt.Sprintf("%x", sha1.Sum([]byte(jar)))
			url := "https://piston-data.mojang.com/v1/objects/" + id + "/server.jar"
			if mode == "jar-host" {
				url = "https://example.invalid/server.jar"
			}
			size := len(jar)
			if mode == "jar-size" {
				size++
			}
			version := "1.21"
			if mode == "wrong-release" {
				version = "1.20"
			}
			meta := fmt.Sprintf(`{"id":%q,"type":"release","downloads":{"server":{"url":%q,"sha1":%q,"size":%d}}}`, version, url, id, size)
			mid := fmt.Sprintf("%x", sha1.Sum([]byte(meta)))
			murl := "https://piston-meta.mojang.com/v1/packages/" + mid + "/1.21.json"
			if mode == "metadata-host" {
				murl = "https://example.invalid/version.json"
			}
			kind := "release"
			if mode == "snapshot" {
				kind = "snapshot"
			}
			row := fmt.Sprintf(`{"id":"1.21","type":%q,"url":%q,"sha1":%q}`, kind, murl, mid)
			if mode == "duplicate" {
				row += "," + row
			}
			index := fmt.Sprintf(`{"versions":[%s]}`, row)
			if mode == "bad-json" {
				index = "["
			}
			if mode == "metadata-hash" {
				meta += " "
			}
			if mode == "jar-hash" {
				jar = "bad"
			}
			routes := map[string]string{catalogURL: index, murl: meta, url: jar}
			src := officialSource{gameHTTP(func(req *http.Request) (*http.Response, error) {
				body, ok := routes[req.URL.String()]
				if !ok || req.URL.Host == "example.invalid" {
					t.Fatal(req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			r := InstallReport{GameSpec: GameSpec{Game: "minecraft", Version: "1.21"}}
			data, e := src.download(t.Context(), &r)
			if mode == "ok" {
				if e != nil || string(data) != jar || r.URL != url {
					t.Fatal(r, e)
				}
			} else if e == nil {
				t.Fatal("accepted invalid catalog")
			}
		})
	}
}

func TestOfficialLimits(t *testing.T) {
	for _, status := range []int{200, 302, 404, 503} {
		calls := 0
		src := officialSource{gameHTTP(func(req *http.Request) (*http.Response, error) {
			calls++
			return &http.Response{StatusCode: status, Header: http.Header{"Location": {"https://example.invalid/"}}, ContentLength: -1, Body: io.NopCloser(strings.NewReader("1234"))}, nil
		})}
		if _, e := src.get(t.Context(), catalogURL, 3); e == nil || calls != 1 {
			t.Fatal(status, e, calls)
		}
	}
	for _, build := range []string{"", "../foo", "1458?", "1458/", "-1458"} {
		r := InstallReport{GameSpec: GameSpec{Game: "terraria", Build: build}}
		src := officialSource{gameHTTP(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected network"); return nil, nil })}
		if _, e := src.download(t.Context(), &r); e == nil {
			t.Fatal(build)
		}
	}
}

func TestOfficialRequiresPin(t *testing.T) {
	s := GameSpec{Game: "terraria", Build: "1458", Output: t.TempDir() + "/new"}
	if _, e := InstallOfficial(t.Context(), s, labHost, true); e == nil || !strings.Contains(e.Error(), "SHA-256") {
		t.Fatal(e)
	}
}
