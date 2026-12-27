package instances

import (
	"fmt"
	"testing"
	"testing/fstest"
)

func TestHardwareTiers(t *testing.T) {
	for _, tc := range []struct {
		mb, cpu int
		tier    string
	}{
		{3071, 8, "LOW"}, {3072, 3, "MID"}, {12287, 8, "MID"}, {12288, 6, "MID"}, {12288, 7, "HIGH"}, {16384, 2, "LOW"},
	} {
		fs := fstest.MapFS{"proc/meminfo": {Data: []byte(fmt.Sprintf("MemTotal: %d kB\n", tc.mb*1024))}}
		h, e := detectHardware(fs, tc.cpu)
		if e != nil || h.Tier != tc.tier || h.MemoryMiB != tc.mb {
			t.Fatal(h, e)
		}
	}
}
func TestCgroupAncestors(t *testing.T) {
	fs := fstest.MapFS{
		"proc/meminfo":                          {Data: []byte("MemTotal: 33554432 kB\n")},
		"proc/self/cgroup":                      {Data: []byte("0::/parent/child\n")},
		"sys/fs/cgroup/cgroup.controllers":      {},
		"sys/fs/cgroup/parent/memory.max":       {Data: []byte("4294967296")},
		"sys/fs/cgroup/parent/child/memory.max": {Data: []byte("max")},
		"sys/fs/cgroup/parent/cpu.max":          {Data: []byte("500000 100000")},
		"sys/fs/cgroup/parent/child/cpu.max":    {Data: []byte("150000 100000")},
	}
	h, e := detectHardware(fs, 8)
	if e != nil || h.Tier != "LOW" || !h.CgroupV2 || h.MemoryMiB != 4096 || h.CPUPercent != 150 {
		t.Fatal(h, e)
	}
	fs["sys/fs/cgroup/parent/memory.max"].Data = []byte("bad")
	if _, e = detectHardware(fs, 8); e == nil {
		t.Fatal("ambiguous limit")
	}
}
func TestTune(t *testing.T) {
	s := fixtureStore(t)
	h := Hardware{MemoryMiB: 8192, CPUPercent: 400}
	before, beta := s.Entries["alpha"].Server, s.Entries["beta"].Server
	p, e := s.Tune("alpha", h, "")
	if e != nil || p.Confirm == "" || p.After.Limit != 3686 || p.After.CPU != 200 || s.Entries["alpha"].Server != before {
		t.Fatal(p, e)
	}
	changed := h
	changed.CPUPercent++
	if _, e = s.Tune("alpha", changed, p.Confirm); e == nil {
		t.Fatal("stale")
	}
	if _, e = s.Tune("alpha", Hardware{MemoryMiB: 2048, CPUPercent: 300}, ""); e == nil {
		t.Fatal("insufficient")
	}
	applied, e := s.Tune("alpha", h, p.Confirm)
	if e != nil || !applied.Applied || s.Entries["beta"].Server != beta || s.Entries["alpha"].Server != p.After {
		t.Fatal(applied, e)
	}
}

func TestPressureAndQuota(t *testing.T) {
	m := fstest.MapFS{
		"proc/meminfo":                            {Data: []byte("MemTotal: 8388608 kB\nMemAvailable: 5242880 kB\n")},
		"proc/self/cgroup":                        {Data: []byte("0::/slice/game\n")},
		"sys/fs/cgroup/cgroup.controllers":        {},
		"sys/fs/cgroup/slice/cpu.max":             {Data: []byte("75000 100000")},
		"sys/fs/cgroup/slice/memory.max":          {Data: []byte("4294967296")},
		"sys/fs/cgroup/slice/memory.current":      {Data: []byte("3221225472")},
		"sys/fs/cgroup/slice/memory.stat":         {Data: []byte("inactive_file 536870912\n")},
		"sys/fs/cgroup/slice/game/memory.max":     {Data: []byte("2147483648")},
		"sys/fs/cgroup/slice/game/memory.current": {Data: []byte("0")},
	}
	r, e := resources(m, 8)
	if e != nil || r.MemoryMiB != 2048 || r.AvailableMiB != 1280 || r.CPUPercent != 75 || r.GameBudgetMiB != 1536 {
		t.Fatal(r, e)
	}
	if r.CheckStart(1025, 75) == nil || r.CheckStart(1024, 76) == nil || r.CheckStart(1024, 75) != nil {
		t.Fatal("limits")
	}
	m["sys/fs/cgroup/slice/memory.current"].Data = []byte("0")
	if current, e := detectHardware(m, 8); e != nil || current != r.Hardware {
		t.Fatal("pressure changed the stable profile")
	}
	m["sys/fs/cgroup/slice/cpu.max"].Data = []byte("max 0")
	if _, err := resources(m, 8); err == nil {
		t.Fatal("bad period")
	}
}

func TestSessionTuning(t *testing.T) {
	s := fixtureStore(t)
	h := Hardware{MemoryMiB: 8192, CPUPercent: 400}
	p, e := s.TuneSession("alpha", h, Exclusive, 4096, "")
	if e != nil || p.After.Limit != 4096 || p.After.CPU != 400 || p.After.Heap != 3072 || p.OtherMiB != 0 {
		t.Fatal(p, e)
	}
	if _, e = s.TuneSession("alpha", h, Parallel, 4096, p.Confirm); e == nil {
		t.Fatal("changed mode")
	}
	if _, e = s.TuneSession("alpha", h, Exclusive, 4095, p.Confirm); e == nil {
		t.Fatal("changed budget")
	}
	if _, e = s.TuneSession("alpha", h, Exclusive, 4096, p.Confirm); e != nil {
		t.Fatal(e)
	}
}

func TestStartHeadroom(t *testing.T) {
	for _, tc := range []struct{ available, want int }{{128, 0}, {256, 0}, {1279, 1023}, {1280, 1024}, {4096, 3584}} {
		r := ResourceReport{Hardware: Hardware{MemoryMiB: 4096, CPUPercent: 200}, AvailableMiB: tc.available, GameBudgetMiB: 3584}
		if got := r.StartBudget(); got != tc.want || r.CheckStart(got+1, 100) == nil || got > 0 && r.CheckStart(got, 100) != nil {
			t.Fatal(tc, got)
		}
	}
}

func TestDedicatedHostBudget(t *testing.T) {
	for _, tc := range []struct{ ram, avail, reserve, margin, start int }{
		{1536, 1472, 512, 256, 1024}, {2048, 1200, 512, 256, 944},
		{4096, 4000, 512, 256, 3584}, {8192, 8000, 819, 256, 7373},
		{16384, 16000, 1024, 512, 15360}, {32768, 32512, 1024, 512, 31744},
		{32768, 5600, 1024, 512, 5088}, {32768, 300, 1024, 512, 0},
	} {
		h := Hardware{MemoryMiB: tc.ram, CPUPercent: 400}
		r := ResourceReport{Hardware: h, AvailableMiB: tc.avail, GameBudgetMiB: h.GameBudget()}
		if h.HostReserve() != tc.reserve || h.StartMargin() != tc.margin || r.StartBudget() != tc.start || r.CheckStart(tc.start+1, 100) == nil {
			t.Fatal(tc, r)
		}
	}
}
