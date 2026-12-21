package instances

import (
	"testing"
	"time"
)

func TestPressure(t *testing.T) {
	var p pressure
	for _, v := range []float64{90, 100, 89, 90, 90} {
		p.observe(v, 100)
		if p.warning {
			t.Fatal("spike")
		}
	}
	p.observe(90, 100)
	p.observe(80, 100)
	if !p.warning {
		t.Fatal("hysteresis")
	}
	p.observe(79, 100)
	if p.warning {
		t.Fatal("clear")
	}
}
func TestWindowAndSeparation(t *testing.T) {
	a, b := &child{done: make(chan struct{})}, &child{done: make(chan struct{})}
	j := Java{children: map[string]*child{"a": a, "b": b}}
	at := time.Now()
	cpu := 150.0
	limits := Server{Limit: 1000, CPU: 150}
	u := Usage{PID: 12, CPUPercent: &cpu, RSSBytes: 900 << 20}
	for i := range 65 {
		a.history.record(at.Add(time.Duration(i)*time.Second), u, limits)
	}
	rows := j.History("a")
	if len(rows) != 60 || !rows[0].At.Equal(at.Add(5*time.Second)) || rows[59].Alert != "CPU+RAM" || len(j.History("b")) != 0 {
		t.Fatal("window")
	}
	if a.history.record(at.Add(70*time.Second), u, limits).Alert != "" {
		t.Fatal("gap")
	}
	u.PID = 55
	a.history.record(at.Add(71*time.Second), u, limits)
	if len(j.History("a")) != 1 {
		t.Fatal("pid change")
	}
	j.ResetUsage()
	if len(j.History("a")) > 0 {
		t.Fatal("pause")
	}
	close(b.done)
	if len(j.History("b")) > 0 {
		t.Fatal("stopped")
	}
}
