package systembus

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"
)

// systemd Service.ExecStart exposes a(sasbttttuii). The last seven fields
// record a previous run and do not form part of the configured command.
type execRecord struct {
	Path                                     string
	Args                                     []string
	IgnoreFailure                            bool
	StartReal, StartMono, ExitReal, ExitMono uint64
	PID                                      uint32
	Code, Status                             int32
}

func property(ctx context.Context, obj caller, iface, key string) (dbus.Variant, error) {
	var v dbus.Variant
	err := obj.CallWithContext(ctx, "org.freedesktop.DBus.Properties.Get", 0, managerName+"."+iface, key).Store(&v)
	if err != nil {
		return v, fmt.Errorf("%s indisponível: %w", key, err)
	}
	return v, nil
}

func verifyLaunch(ctx context.Context, obj caller, t Target) error {
	if len(t.Args) == 0 || t.MemoryBytes == 0 || t.CPUQuotaUSec == 0 {
		return fmt.Errorf("perfil incompleto em %s", t.Unit)
	}
	for _, p := range []struct {
		iface, key string
		want       any
	}{
		{"Unit", "NeedDaemonReload", false},
		{"Service", "Type", "simple"},
		{"Service", "MemoryMax", t.MemoryBytes},
		{"Service", "CPUQuotaPerSecUSec", t.CPUQuotaUSec},
		{"Service", "NoNewPrivileges", true},
		{"Service", "ProtectSystem", "strict"},
	} {
		v, e := property(ctx, obj, p.iface, p.key)
		if e != nil {
			return e
		}
		if v.Value() != p.want {
			return fmt.Errorf("%s divergente em %s", p.key, t.Unit)
		}
	}
	v, e := property(ctx, obj, "Service", "ExecStart")
	if e != nil {
		return e
	}
	var records []execRecord
	if v.Signature().String() != "a(sasbttttuii)" || v.Store(&records) != nil || len(records) != 1 || records[0].IgnoreFailure || records[0].Path != t.Args[0] || !slices.Equal(records[0].Args, t.Args) {
		return fmt.Errorf("ExecStart divergente em %s", t.Unit)
	}
	return nil
}

// Check loads the unit for inspection without queuing a job.
func Check(parent context.Context, t Target) error {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	conn, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket", dbus.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("D-Bus de sistema indisponível: %w", err)
	}
	defer conn.Close()
	return loadAndVerify(ctx, conn, t, true)
}

func loadAndVerify(ctx context.Context, conn *dbus.Conn, t Target, launch bool) error {
	mgr := conn.Object(managerName, managerPath)
	var path dbus.ObjectPath
	if err := mgr.CallWithContext(ctx, manager+".LoadUnit", 0, t.Unit).Store(&path); err != nil {
		return err
	}
	obj := conn.Object(managerName, path)
	return verifyTarget(ctx, obj, t, launch)
}
func verifyTarget(ctx context.Context, obj caller, t Target, launch bool) error {
	if err := verify(ctx, obj, t); err != nil {
		return err
	}
	if launch {
		return verifyLaunch(ctx, obj, t)
	}
	return nil
}
