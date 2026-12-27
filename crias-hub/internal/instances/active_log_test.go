package instances

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestActiveForgeLogs(t *testing.T) {
	j, _ := mockBackup(t)
	src, e := j.Store.Path("alpha")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.MkdirAll(filepath.Join(src, "logs"), 0700); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{"debug.log", "latest.log", "archive.log.gz"} {
		if e = os.WriteFile(filepath.Join(src, "logs", n), []byte("test"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.OpenFile(filepath.Join(src, "logs/debug.log"), os.O_APPEND|os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = f.Truncate(8 << 20); e != nil {
		t.Fatal(e)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
				if _, e := f.WriteString("active log\n"); e != nil {
					t.Error(e)
					return
				}
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()
	token, e := j.Backup("alpha")
	close(stop)
	<-done
	if e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(j.Store.root, "alpha", "backups", token, "logs")
	for _, n := range []string{"debug.log", "latest.log"} {
		if _, e := os.Stat(filepath.Join(dir, n)); !os.IsNotExist(e) {
			t.Fatal(n, e)
		}
	}
	if b, e := os.ReadFile(filepath.Join(dir, "archive.log.gz")); e != nil || string(b) != "test" {
		t.Fatal(e)
	}
	if _, e := j.Store.Snapshot("restore", "alpha", "", token, nil); e != nil {
		t.Fatal(e)
	}
}
