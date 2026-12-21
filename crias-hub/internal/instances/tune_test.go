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
