package systembus

import (
	"bytes"
	"context"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

type serviceProps map[string]any

func (p serviceProps) CallWithContext(_ context.Context, _ string, _ dbus.Flags, args ...any) *dbus.Call {
	key := args[1].(string)
	iface := "Service"
	if key == "NeedDaemonReload" {
		iface = "Unit"
	}
	v, ok := p[key]
	if !ok || args[0] != managerName+"."+iface {
		return &dbus.Call{Err: context.Canceled}
	}
	variant := dbus.MakeVariant(v)
	msg := dbus.Message{Type: dbus.TypeMethodReply, Headers: map[dbus.HeaderField]dbus.Variant{
		dbus.FieldReplySerial: dbus.MakeVariant(uint32(1)), dbus.FieldSignature: dbus.MakeVariant(dbus.SignatureOf(variant)),
	}, Body: []any{variant}}
	var buf bytes.Buffer
	if err := msg.EncodeTo(&buf, binary.LittleEndian); err != nil {
		return &dbus.Call{Err: err}
	}
	decoded, err := dbus.DecodeMessage(&buf)
	if err != nil {
		return &dbus.Call{Err: err}
	}
	return &dbus.Call{Body: decoded.Body}
}

func expected() serviceProps {
	return serviceProps{"NeedDaemonReload": false, "Type": "simple", "MemoryMax": alpha.MemoryBytes, "CPUQuotaPerSecUSec": alpha.CPUQuotaUSec, "NoNewPrivileges": true, "ProtectSystem": "strict", "ExecStart": []execRecord{{Path: alpha.Args[0], Args: alpha.Args, PID: 42}}}
}

func TestLaunchPolicy(t *testing.T) {
	if err := verifyLaunch(t.Context(), expected(), alpha); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		k string
		v any
	}{
		{"NeedDaemonReload", true}, {"Type", "forking"}, {"MemoryMax", uint64(0)}, {"CPUQuotaPerSecUSec", uint64(3000000)}, {"NoNewPrivileges", false}, {"ProtectSystem", "no"}, {"ExecStart", "invalid"}, {"ExecStart", []execRecord{}}, {"ExecStart", []execRecord{{}, {}}}, {"ExecStart", []execRecord{{Path: "/usr/bin/other", Args: alpha.Args}}}, {"ExecStart", []execRecord{{Path: alpha.Args[0], Args: append(alpha.Args, "extra")}}}, {"ExecStart", []execRecord{{Path: alpha.Args[0], Args: alpha.Args, IgnoreFailure: true}}},
	} {
		p := expected()
		p[tc.k] = tc.v
		if err := verifyLaunch(t.Context(), p, alpha); err == nil || !strings.Contains(err.Error(), tc.k) {
			t.Fatal(tc.k, err)
		}
	}
	for k := range expected() {
		p := expected()
		delete(p, k)
		if err := verifyLaunch(t.Context(), p, alpha); err == nil {
			t.Fatal(k)
		}
	}
}

func TestStopWithChangedProfile(t *testing.T) {
	if e := verifyTarget(t.Context(), fakeService{t: t}, alpha, false); e != nil {
		t.Fatal(e)
	}
	if e := verifyTarget(t.Context(), fakeService{t: t, wrong: "User"}, alpha, false); e == nil {
		t.Fatal("wrong account")
	}
	if e := verifyTarget(t.Context(), fakeService{t: t}, alpha, true); e == nil {
		t.Fatal("missing launch contract")
	}
}

func TestConcurrentLimits(t *testing.T) {
	props := serviceProps{"User": "mc-beta", "WorkingDirectory": "/srv/crias/minecraft/beta", "MemoryMax": uint64(2048 << 20), "CPUQuotaPerSecUSec": uint64(1500000)}
	rows := []unitRow{{Name: "minecraft@alpha.service", Active: "active"}, {Name: "minecraft@beta.service", Active: "activating"}, {Name: "minecraft@gamma.service", Active: "inactive"}}
	check := func(m, c int) error {
		return checkLimits(t.Context(), Target{Unit: "minecraft@alpha.service", MemoryBytes: 1024 << 20, CPUQuotaUSec: 1000000}, rows, func(dbus.ObjectPath) caller { return props }, m, c)
	}
	if check(3072, 250) != nil || check(3071, 250) == nil || check(3072, 249) == nil {
		t.Fatal("aggregate limits")
	}
	props["MemoryMax"] = ^uint64(0)
	if check(3072, 250) == nil {
		t.Fatal("unbounded memory")
	}
	props["User"] = "other"
	if err := check(1024, 100); err != nil {
		t.Fatal(err)
	}
}
