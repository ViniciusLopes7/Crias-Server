package systembus

import (
	"context"
	"github.com/godbus/dbus/v5"
	"testing"
)

var alpha = Target{Unit: "minecraft@alpha.service", User: "mc-alpha", Directory: "/srv/crias/minecraft/alpha", Args: []string{"/usr/bin/java", "-jar", "server.jar"}, MemoryBytes: 2147483648, CPUQuotaUSec: 1500000}

type fakeService struct {
	t                    *testing.T
	method, wrong, state string
}

const jobPath dbus.ObjectPath = "/jobs/7"

func (f fakeService) CallWithContext(ctx context.Context, m string, flags dbus.Flags, args ...any) *dbus.Call {
	switch m {
	case "org.freedesktop.DBus.Properties.Get":
		k := args[1].(string)
		v := map[string]string{"Id": alpha.Unit, "User": alpha.User, "Group": alpha.User, "WorkingDirectory": alpha.Directory, "LoadState": "loaded"}[k]
		if k == f.wrong {
			v = "other"
		}
		return &dbus.Call{Body: []any{dbus.MakeVariant(v)}}
	case manager + ".ListUnitsByNames":
		return &dbus.Call{Body: []any{[]unitRow{{Name: alpha.Unit, Load: "loaded", Active: f.state, Sub: "running"}}}}
	default:
		if m != manager+"."+f.method || args[0] != alpha.Unit || args[1] != "fail" {
			f.t.Fatal(m, args)
		}
		return &dbus.Call{Body: []any{jobPath}}
	}
}
func TestIdentity(t *testing.T) {
	for _, k := range []string{"", "Id", "User", "Group", "WorkingDirectory", "LoadState"} {
		if err := verify(t.Context(), fakeService{t: t, wrong: k}, alpha); (err == nil) != (k == "") {
			t.Fatal(k, err)
		}
	}
}
func TestDispatch(t *testing.T) {
	for _, c := range []struct {
		method, state, result string
		pass                  bool
	}{
		{"StartUnit", "active", "done", true}, {"StopUnit", "inactive", "done", true}, {"RestartUnit", "active", "done", true}, {"TryRestartUnit", "active", "done", true}, {"TryRestartUnit", "inactive", "done", false}, {"StartUnit", "inactive", "done", false}, {"StopUnit", "active", "done", false}, {"RestartUnit", "active", "failed", false},
	} {
		ch := make(chan *dbus.Signal, 3)
		for _, body := range [][]any{{uint32(6), dbus.ObjectPath("/jobs/6"), alpha.Unit, "failed"}, {uint32(7), jobPath, "other.service", "failed"}, {uint32(7), jobPath, alpha.Unit, c.result}} {
			ch <- &dbus.Signal{Name: manager + ".JobRemoved", Path: managerPath, Body: body}
		}
		close(ch)
		_, err := dispatch(t.Context(), fakeService{t: t, method: c.method, state: c.state}, ch, alpha, c.method)
		if (err == nil) != c.pass {
			t.Fatal(c, err)
		}
	}
}
func TestInterruptedJob(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if waitJob(ctx, nil, jobPath, alpha.Unit) == nil {
		t.Fatal("timeout")
	}
	if _, err := Control(t.Context(), alpha, "enable"); err == nil {
		t.Fatal("enable")
	}
}
