package instances

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func statLine(user, system, start int) string {
	return fmt.Sprintf("12 (java ) worker) S 1 2 3 4 5 6 7 8 9 10 %d %d 0 0 0 0 0 0 %d 1234 512", user, system, start)
}
func TestProcessUsage(t *testing.T) {
	at := time.Now()
	a, u, ok := parseProcess(statLine(100, 20, 42), at, processSample{})
	if !ok || u.CPUPercent != nil || u.RSSBytes != 512*uint64(os.Getpagesize()) {
		t.Fatal(u)
	}
	_, u, ok = parseProcess(statLine(300, 120, 42), at.Add(2*time.Second), a)
	if !ok || u.CPUPercent == nil || *u.CPUPercent != 150 {
		t.Fatal(u)
	}
	for _, line := range []string{statLine(1, 1, 42), statLine(400, 20, 99)} {
		_, u, ok = parseProcess(line, at.Add(time.Second), a)
		if !ok || u.CPUPercent != nil {
			t.Fatal("stale baseline")
		}
	}
	for _, line := range []string{"", "1 (java) S", statLine(-1, 0, 0)} {
		if _, _, ok = parseProcess(line, at, a); ok {
			t.Fatal(line)
		}
	}
}
func TestProcessExitAndPause(t *testing.T) {
	p := &child{pid: os.Getpid(), done: make(chan struct{})}
	j := Java{children: map[string]*child{"alpha": p}}
	if j.Usage()["alpha"].PID != os.Getpid() {
		t.Fatal("pid")
	}
	j.ResetUsage()
	if j.Usage()["alpha"].CPUPercent != nil {
		t.Fatal("paused interval")
	}
	close(p.done)
	if len(j.Usage()) != 0 {
		t.Fatal("finished process")
	}
}
func BenchmarkProcessUsage(b *testing.B) {
	p := &child{pid: os.Getpid(), done: make(chan struct{})}
	j := Java{children: map[string]*child{"alpha": p}}
	b.ReportAllocs()
	for b.Loop() {
		j.Usage()
	}
}
