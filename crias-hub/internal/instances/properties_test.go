package instances

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGameRoundTrip(t *testing.T) {
	s := fixtureStore(t)
	dir, _ := s.Path("alpha")
	p := filepath.Join(dir, "server.properties")
	original := "# preserve\r\nserver-port=25565\r\nmax-players=20\r\nmod.extra=abc"
	if err := os.WriteFile(p, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	g, err := s.Game("alpha")
	if err != nil {
		t.Fatal(err)
	}
	values := [4]string{"12", "8", "6", "hard"}
	if _, err = s.SaveGame(t.Context(), "beta", g, values); err == nil {
		t.Fatal("cross")
	}
	key, err := s.SaveGame(t.Context(), "alpha", g, values)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil || string(data) != strings.Replace(original, "20", "12", 1)+"\r\nview-distance=8\r\nsimulation-distance=6\r\ndifficulty=hard\r\n" {
		t.Fatal(string(data), err)
	}
	if _, err = s.SaveGame(t.Context(), "alpha", g, values); err == nil {
		t.Fatal("stale")
	}
	if _, err = s.Snapshot("restore", "alpha", "", key, nil); err != nil {
		t.Fatal(err)
	}
	dir, _ = s.Path("alpha")
	data, err = os.ReadFile(filepath.Join(dir, "server.properties"))
	if err != nil || string(data) != original {
		t.Fatal(err)
	}
	if _, err = s.SaveGame(t.Context(), "alpha", g, values); err == nil {
		t.Fatal("generation changed")
	}
}
func TestGameReject(t *testing.T) {
	s := fixtureStore(t)
	dir, _ := s.Path("alpha")
	for _, line := range []string{"difficulty=easy\ndifficulty=hard", "max-players : 5", "view-distance=8\\\n9", "max\\-players=12"} {
		if err := os.WriteFile(filepath.Join(dir, "server.properties"), []byte(line), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Game("alpha"); err == nil {
			t.Fatal(line)
		}
	}
	for _, v := range [][4]string{{"0", "8", "8", "normal"}, {"2", "33", "10", "easy"}, {"1", "8", "-1", "hard"}, {"5", "8", "6", "easy\nserver-port=1000"}} {
		if ValidateGame(v) == nil {
			t.Fatal(v)
		}
	}
	checks, err := s.Diagnose("alpha")
	if err != nil || len(checks) != 8 || checks[7].Name != "RAM e CPU para iniciar agora" || checks[1].Issue == "" || checks[2].Issue == "" || checks[4].Issue == "" {
		t.Fatal(checks, err)
	}
}
