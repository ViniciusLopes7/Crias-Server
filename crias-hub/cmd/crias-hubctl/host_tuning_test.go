package main

import (
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"testing"
	"testing/fstest"
)

func TestHostTuningVisibility(t *testing.T) {
	root := fstest.MapFS{
		"proc/sys/vm/swappiness":         {Data: []byte("0\n")},
		"proc/sys/vm/vfs_cache_pressure": {Data: []byte("-1")},
		"proc/swaps":                     {Data: []byte("Filename Type Size Used Priority\n/dev/zram0 partition 2048 0 100\n/swap file 4096 0 1\n")},
		"sys/devices/system/cpu/cpufreq/policy1/scaling_governor": {Data: []byte("powersave\n")},
		"sys/block/sda/queue/scheduler":                           {Data: []byte("none [mq-deadline]")},
		"sys/block/loop0/queue/scheduler":                         {Data: []byte("[none]")},
	}
	h := inspectHost(root, instances.ResourceReport{})
	if h.GlobalChanges || *h.Swappiness != 0 || h.VFSCachePressure != nil || *h.SwapMiB != 6 || *h.ZramSwapMiB != 2 || h.Governors["policy1"] != "powersave" || len(h.Schedulers) != 1 || h.Schedulers["sda"] != "mq-deadline" {
		t.Fatal(h)
	}
	if h := inspectHost(fstest.MapFS{}, instances.ResourceReport{}); h.SwapMiB != nil || h.Swappiness != nil {
		t.Fatal(h)
	}
}

func TestTuningReserveAndZram(t *testing.T) {
	root := fstest.MapFS{"proc/swaps": {Data: []byte("Filename Type Size Used Priority\n")}}
	for _, tc := range []struct{ ram, suggest int }{{1024, 512}, {2048, 1024}, {8192, 2048}, {16384, 0}} {
		r := instances.ResourceReport{Hardware: instances.Hardware{MemoryMiB: tc.ram}, AvailableMiB: tc.ram / 2}
		r.GameBudgetMiB = r.GameBudget()
		h := inspectHost(root, r)
		if h.SuggestedZramMiB != tc.suggest || h.ZramOnly || h.StartBudgetMiB != tc.ram/2-r.StartMargin() || h.ReserveMiB != r.HostReserve() {
			t.Fatal(h)
		}
	}
}

func TestServiceMemory(t *testing.T) {
	m := fstest.MapFS{
		"sys/fs/cgroup/system.slice/sshd.service/memory.current":            {Data: []byte("1572864\n")},
		"sys/fs/cgroup/system.slice/foo.service/memory.current":             {Data: []byte("max")},
		"sys/fs/cgroup/system.slice/foo.service/sub.service/memory.current": {Data: []byte("1048576")},
		"sys/fs/cgroup/user.slice/memory.current":                           {Data: []byte("1048576")},
	}
	if got := serviceMemory(m); len(got) != 1 || got["sshd.service"] != 1.5 {
		t.Fatal(got)
	}
}
