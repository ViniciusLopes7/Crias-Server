package gameadmin

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

func TestTerrariaLaunch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "server lab")
	worlds := filepath.Join(dir, "worlds")
	if err := os.MkdirAll(worlds, 0700); err != nil {
		t.Fatal(err)
	}
	proc := fstest.MapFS{"net/tcp": {Data: []byte("local_address\n")}}
	const config = "config/serverconfig.txt"
	cfg := "worldpath=" + worlds + "\nworld=" + worlds + "/new.wld\nport=7777\nmaxplayers=8\n"
	put(t, dir, config, cfg)
	const caller = "server/tModLoader.dll"
	const exe = "TerrariaServer.bin.x86_64"
	for _, name := range []string{caller, exe, "server/dotnet/dotnet"} {
		put(t, dir, name, "fixture")
		if err := os.Chmod(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	l, e := TerrariaLaunch(dir, proc)
	if e != nil || l.Directory != dir+"/server" || l.Mode != "tml" || !slices.Equal(l.Args, []string{dir + "/server/dotnet/dotnet", dir + "/" + caller, "-server", "-config", dir + "/" + config, "-steamworkshopfolder", dir + "/steamapps/workshop", "-tmlsavedirectory", dir}) {
		t.Fatal(l, e)
	}
	put(t, dir, "runtime.env", "TERRARIA_USE_TMODLOADER=\"false\"\n")
	l, e = TerrariaLaunch(dir, proc)
	if e != nil || l.Directory != dir || l.Mode != "vanilla" || !slices.Equal(l.Args, []string{dir + "/" + exe, "-config", dir + "/" + config}) {
		t.Fatal(l, e)
	}
	reject := func() {
		t.Helper()
		if _, e := TerrariaLaunch(dir, proc); e == nil {
			t.Fatal("accepted invalid launch")
		}
	}
	for _, extra := range []string{"port=8888", "maxplayers=300", "worldpath=/tmp"} {
		put(t, dir, config, cfg+extra)
		reject()
	}
	put(t, dir, config, cfg)
	proc["net/tcp6"] = &fstest.MapFile{Data: []byte("local_address\n0: 00:1E61 00:0000 0A\n")}
	reject()
	delete(proc, "net/tcp6")
	if e = os.Symlink("/tmp/outside", worlds+"/new.wld"); e != nil {
		t.Fatal(e)
	}
	reject()
	if e = os.Remove(worlds + "/new.wld"); e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(dir + "/" + exe); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink("/bin/true", dir+"/"+exe); e != nil {
		t.Fatal(e)
	}
	reject()
}
