package instances

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeConsole struct {
	log   *os.File
	seen  []string
	reply func(string) string
}

func (f *fakeConsole) Close() error { return nil }
func (f *fakeConsole) Write(data []byte) (int, error) {
	cmd := strings.TrimSpace(string(data))
	f.seen = append(f.seen, cmd)
	msg := f.reply(cmd)
	if msg != "" {
		_, err := f.log.WriteString("[12:00:00] [Server thread/INFO]: " + msg + "\n")
		if err != nil {
			return 0, err
		}
	}
	return len(data), nil
}
func mockBackup(t *testing.T) (*Java, *fakeConsole) {
	t.Helper()
	s := fixtureStore(t)
	log, err := os.OpenFile(filepath.Join(s.root, "alpha", "session.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { log.Close() })
	f := &fakeConsole{log: log, reply: func(cmd string) string {
		return map[string]string{"save-off": "Automatic saving is now disabled", "save-all flush": "Saved the game", "save-on": "Automatic saving is now enabled"}[cmd]
	}}
	return &Java{Ctx: t.Context(), Store: s, children: map[string]*child{"alpha": {done: make(chan struct{}), in: f}}}, f
}
func TestCancelledBackupResumes(t *testing.T) {
	j, f := mockBackup(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	j.Ctx = ctx
	normal := f.reply
	f.reply = func(cmd string) string {
		if cmd == "save-all flush" {
			cancel()
			return ""
		}
		return normal(cmd)
	}
	if _, err := j.Backup("alpha"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if strings.Join(f.seen, ",") != "save-off,save-all flush,save-on" || len(j.Store.Entries["alpha"].Backups) != 0 {
		t.Fatal(f.seen)
	}
}
func TestStaleOrChatResponse(t *testing.T) {
	j, f := mockBackup(t)
	f.log.WriteString("[12:00:00] [Server thread/INFO]: Saved the game\n")
	f.reply = func(string) string { return "<user> Saved the game" }
	log, err := j.log("alpha", os.O_RDONLY)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	if err = j.children["alpha"].command(ctx, log, "save-all flush", "Saved the game"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
func TestScheduleLifecycle(t *testing.T) {
	j, f := mockBackup(t)
	if j.SetSchedule("beta", "1h") == nil || j.SetSchedule("alpha", "59s") == nil {
		t.Fatal("invalid schedule")
	}
	if err := j.SetSchedule("alpha", "30m"); err != nil {
		t.Fatal(err)
	}
	_, due := j.NextBackup()
	if err := j.RunDue(due.Add(-time.Second)); err != nil || len(f.seen) > 0 {
		t.Fatal("early")
	}
	if err := j.RunDue(due); err != nil {
		t.Fatal(err)
	}
	if j.Schedules()["alpha"].LastBackup == "" {
		t.Fatal("missing token")
	}
	f.reply = func(string) string { return "Saving is already turned off" }
	_, due = j.NextBackup()
	if err := j.RunDue(due); !errors.Is(err, alreadyOff) {
		t.Fatal(err)
	}
	if id, _ := j.NextBackup(); id != "" || j.Schedules()["alpha"].Failure == "" || len(f.seen) != 4 {
		t.Fatal("did not pause")
	}
	if err := j.SetSchedule("alpha", "off"); err != nil || len(j.Schedules()) != 0 {
		t.Fatal(err)
	}
}
