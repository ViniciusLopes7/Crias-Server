package instances

import (
	"os"
	"testing"
)

func TestReservePersistence(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	h, err := DetectHardware()
	if err != nil {
		t.Fatal(err)
	}
	if h.GameBudget() < 1025 {
		t.Skip("host sem margem para personalizar")
	}
	if err = SaveReserve(h, h.BaseReserve()-1); err == nil {
		t.Fatal("unsafe")
	}
	if err = SaveReserve(h, h.BaseReserve()+1); err != nil {
		t.Fatal(err)
	}
	r, err := Resources()
	if err != nil || r.GameBudgetMiB != h.GameBudget()-1 || r.StartBudget() > r.GameBudgetMiB {
		t.Fatal(r, err)
	}
	if SaveReserve(h, 0) == nil {
		t.Fatal("stale edit")
	}
	if err = SaveReserve(r.Hardware, 0); err != nil {
		t.Fatal(err)
	}
	if after, e := DetectHardware(); e != nil || after != h {
		t.Fatal(after, e)
	}
	path, _ := reservePath()
	if err = os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Resources(); err == nil {
		t.Fatal("corrupt preference ignored")
	}
}
