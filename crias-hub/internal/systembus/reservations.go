package systembus

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// CheckReservations subtracts configured maxima, not RSS. MemAvailable is
// checked independently for a fresh start and already includes other JVMs.
func CheckReservations(parent context.Context, target Target, memoryMiB, cpuPercent int) error {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	conn, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket", dbus.WithContext(ctx))
	if err != nil {
		return err
	}
	defer conn.Close()
	mgr := conn.Object(managerName, managerPath)
	var rows []unitRow
	if err = mgr.CallWithContext(ctx, manager+".ListUnitsByPatterns", 0, []string{}, []string{"minecraft@*.service"}).Store(&rows); err != nil {
		return err
	}
	return checkLimits(ctx, target, rows, func(p dbus.ObjectPath) caller { return conn.Object(managerName, p) }, memoryMiB, cpuPercent)
}

func checkLimits(ctx context.Context, target Target, rows []unitRow, object func(dbus.ObjectPath) caller, memoryMiB, cpuPercent int) error {
	mem, cpu := uint64(memoryMiB)<<20, uint64(cpuPercent)*10000
	for _, row := range rows {
		if row.Name == target.Unit || ((row.Active == "inactive" || row.Active == "failed") && row.Job == 0) {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(row.Name, "minecraft@"), ".service")
		obj := object(row.Path)
		u, err := property(ctx, obj, "Service", "User")
		if err != nil {
			return err
		}
		if u.Value() != "mc-"+id {
			continue
		}
		dir, err := property(ctx, obj, "Service", "WorkingDirectory")
		if err != nil {
			return err
		}
		if dir.Value() != "/srv/crias/minecraft/"+id {
			continue
		}
		for _, q := range []struct {
			name string
			left *uint64
		}{{"MemoryMax", &mem}, {"CPUQuotaPerSecUSec", &cpu}} {
			v, e := property(ctx, obj, "Service", q.name)
			if e != nil {
				return e
			}
			n, ok := v.Value().(uint64)
			if !ok || n == 0 || n > *q.left {
				return fmt.Errorf("reserva %s inválida ou excessiva em %s", q.name, row.Name)
			}
			*q.left -= n
		}
	}
	if target.MemoryBytes > mem || target.CPUQuotaUSec > cpu {
		return fmt.Errorf("cotas simultâneas excedem o orçamento do host, restam %d MiB e %d%% de CPU", mem>>20, cpu/10000)
	}
	return nil
}
