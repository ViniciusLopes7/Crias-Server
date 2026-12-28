package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	testPolicy = governorDir + "policy0/"
	testCPU    = testPolicy + "scaling_governor"
	testEPP    = testPolicy + "energy_performance_preference"
	testDisk   = "sys/block/sda/queue/scheduler"
	bootID     = "proc/sys/kernel/random/boot_id"
)

func testRuntime() (fstest.MapFS, settingWriter) {
	m := fstest.MapFS{}
	for key, val := range map[string]string{
		bootID: "boot-a", testCPU: "powersave", testEPP: "balance_power", testPolicy + "scaling_driver": "intel_pstate", testPolicy + "related_cpus": "0 1", testPolicy + "scaling_available_governors": "powersave performance",
		testDisk: "[none] bfq mq-deadline", "sys/block/sda/queue/rotational": "1", "sys/block/sda/removable": "0", "sys/block/sda/diskseq": "42",
		"proc/swaps": "Filename Type Size Used Priority\n/dev/zram0 partition 1048576 10 100\n", swapKnob: "60",
	} {
		m[key] = &fstest.MapFile{Data: []byte(val)}
	}
	return m, func(file, value string) error {
		if file == testCPU && value == "performance" {
			m[testEPP].Data = []byte("performance")
		}
		if file == testDisk {
			list := []string{"none", "bfq", "mq-deadline"}
			for i, v := range list {
				if v == value {
					list[i] = "[" + v + "]"
				}
			}
			value = strings.Join(list, " ")
		}
		m[file].Data = []byte(value)
		return nil
	}
}

func TestRuntimeCycle(t *testing.T) {
	m, w := testRuntime()
	state := filepath.Join(t.TempDir(), "journal")
	p, e := planRuntime(m, "performance", "sda", true)
	if e != nil || len(p.Changes) != 3 || p.Confirm == "" {
		t.Fatal(p, e)
	}
	if applyRuntime(m, state, p, "wrong", w) == nil {
		t.Fatal("token")
	}
	if _, e = os.Stat(state); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	if e = applyRuntime(m, state, p, p.Confirm, w); e != nil {
		t.Fatal(e)
	}
	if currentValue(m, testDisk) != "bfq" || currentValue(m, testCPU) != "performance" || currentValue(m, swapKnob) != "100" {
		t.Fatal("apply")
	}
	if saveRuntime(state, p) == nil {
		t.Fatal("overwritten")
	}
	undo, e := rollbackPlan(m, state)
	if e != nil || undo.Confirm == p.Confirm {
		t.Fatal(undo, e)
	}
	if applyRuntime(m, state, undo, p.Confirm, w) == nil {
		t.Fatal("reused token")
	}
	m[bootID].Data = []byte("boot-b")
	if _, e = rollbackPlan(m, state); e == nil {
		t.Fatal("different boot")
	}
	m[bootID].Data = []byte("boot-a")
	m["sys/block/sda/diskseq"].Data = []byte("44")
	if applyRuntime(m, state, undo, undo.Confirm, w) == nil || currentValue(m, testDisk) != "bfq" {
		t.Fatal("disk changed")
	}
	m["sys/block/sda/diskseq"].Data = []byte("42")
	if e = applyRuntime(m, state, undo, undo.Confirm, w); e != nil {
		t.Fatal(e)
	}
	if currentValue(m, testDisk) != "none" || currentValue(m, testCPU) != "powersave" || currentValue(m, testEPP) != "balance_power" || currentValue(m, swapKnob) != "60" {
		t.Fatal("restore")
	}
	if _, e = os.Stat(state); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}

func TestRuntimeFailures(t *testing.T) {
	for _, partial := range []bool{false, true} {
		m, w := testRuntime()
		state := filepath.Join(t.TempDir(), "journal")
		p, e := planRuntime(m, "performance", "sda", true)
		if e != nil {
			t.Fatal(e)
		}
		broken := func(file, value string) error {
			if file == testDisk || partial && file == testCPU && value == "powersave" {
				return errors.New("driver unavailable")
			}
			return w(file, value)
		}
		if applyRuntime(m, state, p, p.Confirm, broken) == nil {
			t.Fatal("expected failure")
		}
		if partial {
			undo, e := rollbackPlan(m, state)
			if e != nil {
				t.Fatal(e)
			}
			if e = applyRuntime(m, state, undo, undo.Confirm, w); e != nil {
				t.Fatal(e)
			}
		}
		if currentValue(m, testCPU) != "powersave" || currentValue(m, testEPP) != "balance_power" || currentValue(m, swapKnob) != "60" {
			t.Fatal("incomplete rollback")
		}
		if _, e = os.Stat(state); !os.IsNotExist(e) {
			t.Fatal(e)
		}
	}
}
func TestRuntimeRestrictions(t *testing.T) {
	m, _ := testRuntime()
	for _, disk := range []string{"sda1", "../sda", "loop0", "dm-0", "zram0"} {
		if _, e := planRuntime(m, "", disk, false); e == nil {
			t.Fatal(disk)
		}
	}
	if _, e := planRuntime(m, "schedutil", "", false); e == nil {
		t.Fatal("unsupported cpu")
	}
	m["sys/block/sda/removable"].Data = []byte("1")
	if _, e := planRuntime(m, "", "sda", false); e == nil {
		t.Fatal("removable")
	}
	m["proc/swaps"].Data = append(m["proc/swaps"].Data, []byte("/swap file 1 0 1\n")...)
	if _, e := planRuntime(m, "", "", true); e == nil {
		t.Fatal("mixed swap")
	}
	for _, name := range []string{"sdb", "nvme0n1"} {
		dir := "sys/block/" + name + "/"
		for key, val := range map[string]string{"diskseq": "55", "removable": "0", "queue/rotational": "0", "queue/scheduler": "[bfq] none mq-deadline"} {
			m[dir+key] = &fstest.MapFile{Data: []byte(val)}
		}
		p, e := planRuntime(m, "", name, false)
		if e != nil || p.Changes[0].After != map[string]string{"sdb": "mq-deadline", "nvme0n1": "none"}[name] {
			t.Fatal(p, e)
		}
	}
}

func TestRollbackRefusesExternalChanges(t *testing.T) {
	m, w := testRuntime()
	state := filepath.Join(t.TempDir(), "journal")
	p, e := planRuntime(m, "performance", "sda", true)
	if e != nil {
		t.Fatal(e)
	}
	if e = applyRuntime(m, state, p, p.Confirm, w); e != nil {
		t.Fatal(e)
	}
	undo, e := rollbackPlan(m, state)
	if e != nil {
		t.Fatal(e)
	}
	m[testEPP].Data = []byte("power")
	if applyRuntime(m, state, undo, undo.Confirm, w) == nil || currentValue(m, testEPP) != "power" || currentValue(m, swapKnob) != "100" || currentValue(m, testDisk) != "bfq" {
		t.Fatal("external change overwritten")
	}
}

func TestGuidedDiskTargets(t *testing.T) {
	root := fstest.MapFS{}
	for _, disk := range []string{"sda", "sdb", "sdc", "sdd", "vda"} {
		dir := "sys/block/" + disk + "/"
		root[dir+"removable"] = &fstest.MapFile{Data: []byte("0")}
		root[dir+"queue/rotational"] = &fstest.MapFile{Data: []byte("0")}
		root[dir+"queue/scheduler"] = &fstest.MapFile{Data: []byte("[none] mq-deadline")}
	}
	root["sys/block/sdb/removable"].Data = []byte("1")
	root["sys/block/sdc/queue/scheduler"].Data = []byte("[none]")
	root["sys/block/sdd/queue/scheduler"].Data = []byte("none [mq-deadline]")
	got := eligibleDisks(root, hostTuningReport{Schedulers: map[string]string{"sda": "none", "sdb": "none", "sdc": "none", "sdd": "mq-deadline", "vda": "none"}})
	if len(got) != 1 || got["sda"] != "none → mq-deadline" {
		t.Fatal(got)
	}
}
