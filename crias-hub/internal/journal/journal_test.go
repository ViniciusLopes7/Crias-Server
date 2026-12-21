package journal

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestQueries(t *testing.T) {
	for mode, want := range map[string]string{"recent": "150", "boot": "200 -b", "alerts": "400", "follow": "80 -f"} {
		for _, unit := range []string{"minecraft.service", "minecraft@alpha.service", "terraria.service"} {
			a, e := arguments(unit, mode)
			if e != nil || strings.Join(a, " ") != "--no-pager -o short-iso -u "+unit+" -n "+want {
				t.Fatal(a, e)
			}
		}
	}
	for _, unit := range []string{"minecraft@*.service", "minecraft@.service", "minecraft@a/b.service", "ssh.service", "--all", "terraria@a.service", "minecraft@" + strings.Repeat("a", 25) + ".service"} {
		if _, e := arguments(unit, "recent"); e == nil {
			t.Fatal(unit)
		}
	}
	if _, e := arguments("minecraft.service", "--all"); e == nil {
		t.Fatal("mode")
	}
}
func TestAlerts(t *testing.T) {
	var out bytes.Buffer
	n, e := copyLines(&out, strings.NewReader("ok\nWARN\nException\nOutOfMemoryError\noom-kill\nKilled process\ntimed OUT\ncannot start\n\x1b[31merror\u202e"), true)
	if e != nil || n != 8 || strings.ContainsAny(out.String(), "\x1b\u202e") || strings.Contains(out.String(), "ok") {
		t.Fatal(n, e, out.String())
	}
	if _, e = copyLines(io.Discard, strings.NewReader(strings.Repeat("x", 1<<20)), false); e == nil {
		t.Fatal("oversize")
	}
	if _, e = copyLines(io.Discard, strings.NewReader("fine"), false); e != nil {
		t.Fatal(e)
	}
}
