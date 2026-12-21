package instances

import (
	"testing"
	"time"
)

func TestPersistentPolicy(t *testing.T) {
	j, f := mockBackup(t)
	if j.SetPolicy("alpha", "59s") == nil || j.SetPolicy("absent", "1h") == nil {
		t.Fatal("invalid policy")
	}
	if err := j.SetPolicy("alpha", "2h"); err != nil {
		t.Fatal(err)
	}
	if !j.Schedules()["alpha"].Persistent || j.Store.Entries["beta"].Policy != nil {
		t.Fatal("isolation")
	}
	if err := j.SetSchedule("alpha", "off"); err != nil {
		t.Fatal(err)
	}
	if len(j.Schedules()) != 0 || j.Store.Entries["alpha"].Policy == nil {
		t.Fatal("override")
	}
	j.children["alpha"].activatePolicy(j.Store.Entries["alpha"].Policy)
	f.reply = func(string) string { return "Saving is already turned off" }
	_, due := j.NextBackup()
	if due.IsZero() || j.RunDue(due) == nil {
		t.Fatal("failure expected")
	}
	j.Store.Close()
	s, err := Open(j.Store.root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	j.Store = s
	p := s.Entries["alpha"].Policy
	if p == nil || !p.Paused {
		t.Fatal("not persisted")
	}
	j.children["alpha"].activatePolicy(p)
	if id, _ := j.NextBackup(); id != "" {
		t.Fatal("paused job resumed")
	}
	if err = j.SetPolicy("alpha", "30m"); err != nil {
		t.Fatal(err)
	}
	if id, at := j.NextBackup(); id != "alpha" || time.Until(at) < 29*time.Minute {
		t.Fatal("rearm")
	}
	if err = j.SetPolicy("alpha", "off"); err != nil || s.Entries["alpha"].Policy != nil || len(j.Schedules()) != 0 {
		t.Fatal("disable")
	}
}
func TestPolicyStopped(t *testing.T) {
	s := fixtureStore(t)
	j := Java{Ctx: t.Context(), Store: s}
	if err := j.SetPolicy("beta", "1h"); err != nil {
		t.Fatal(err)
	}
	if len(j.Schedules()) != 0 {
		t.Fatal("unexpected timer")
	}
	s.Close()
	next, err := Open(s.root)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if next.Entries["beta"].Policy.Interval != "1h0m0s" || next.Entries["alpha"].Policy != nil {
		t.Fatal("persistence")
	}
}
