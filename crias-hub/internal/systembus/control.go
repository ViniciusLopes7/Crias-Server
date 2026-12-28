package systembus

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

type Target struct {
	Unit, User, Directory     string
	Args                      []string
	MemoryBytes, CPUQuotaUSec uint64
}

type caller interface {
	CallWithContext(context.Context, string, dbus.Flags, ...any) *dbus.Call
}

const manager = managerName + ".Manager"

func verify(ctx context.Context, obj caller, t Target) error {
	for _, p := range []struct{ iface, key, want string }{
		{"Unit", "Id", t.Unit}, {"Unit", "LoadState", "loaded"},
		{"Service", "User", t.User}, {"Service", "Group", t.User}, {"Service", "WorkingDirectory", t.Directory},
	} {
		v, err := property(ctx, obj, p.iface, p.key)
		if err != nil {
			return err
		}
		if v.Value() != p.want {
			return fmt.Errorf("%s divergente em %s", p.key, t.Unit)
		}
	}
	return nil
}

func waitJob(ctx context.Context, ch <-chan *dbus.Signal, path dbus.ObjectPath, unit string) error {
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("resultado incerto, confira services: %w", ctx.Err())
		case s, ok := <-ch:
			if !ok {
				return fmt.Errorf("conexão encerrada, confira services")
			}
			if s == nil || s.Name != manager+".JobRemoved" || s.Path != managerPath || len(s.Body) != 4 || s.Body[1] != path || s.Body[2] != unit {
				continue
			}
			if s.Body[3] != "done" {
				return fmt.Errorf("operação em %s terminou com %v", unit, s.Body[3])
			}
			return nil
		}
	}
}

// Control uses a private connection so closing it also drops the subscription.
func Control(parent context.Context, t Target, action string) (UnitReport, error) {
	var zero UnitReport
	method := map[string]string{"start": "StartUnit", "stop": "StopUnit", "restart": "RestartUnit", "try-restart": "TryRestartUnit"}[action]
	if method == "" {
		return zero, fmt.Errorf("ação inválida")
	}
	ctx, cancel := context.WithTimeout(parent, 150*time.Second)
	defer cancel()
	conn, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket", dbus.WithContext(ctx))
	if err != nil {
		return zero, fmt.Errorf("D-Bus de sistema indisponível: %w", err)
	}
	defer conn.Close()
	mgr := conn.Object(managerName, managerPath)
	ch := make(chan *dbus.Signal, 64)
	conn.Signal(ch)
	defer conn.RemoveSignal(ch)
	if err = conn.AddMatchSignalContext(ctx, dbus.WithMatchSender(managerName), dbus.WithMatchObjectPath(managerPath), dbus.WithMatchInterface(manager), dbus.WithMatchMember("JobRemoved"), dbus.WithMatchArg(2, t.Unit)); err != nil {
		return zero, err
	}
	if err = mgr.CallWithContext(ctx, manager+".Subscribe", 0).Err; err != nil {
		return zero, err
	}
	if err = loadAndVerify(ctx, conn, t, action != "stop"); err != nil {
		return zero, err
	}
	return dispatch(ctx, mgr, ch, t, method)
}
func dispatch(ctx context.Context, mgr caller, ch <-chan *dbus.Signal, t Target, method string) (UnitReport, error) {
	var zero UnitReport
	var err error
	var job dbus.ObjectPath
	if err = mgr.CallWithContext(ctx, manager+"."+method, 0, t.Unit, "fail").Store(&job); err != nil {
		return zero, fmt.Errorf("confira services: %w", err)
	}
	if err = waitJob(ctx, ch, job, t.Unit); err != nil {
		return zero, err
	}
	rows, err := queryUnits(ctx, mgr, []string{t.Unit})
	if err != nil {
		return zero, err
	}
	r := rows[0]
	if method == "StopUnit" && r.Active == "inactive" || method != "StopUnit" && r.Active == "active" && r.Sub == "running" {
		return r, nil
	}
	if method == "TryRestartUnit" && r.Active == "inactive" {
		return zero, fmt.Errorf("%s inativo e sem recursos para nova partida", t.Unit)
	}
	return zero, fmt.Errorf("estado inesperado de %s: %s/%s", t.Unit, r.Active, r.Sub)
}
