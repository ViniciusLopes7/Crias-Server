package systembus

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
)

const managerName = "org.freedesktop.systemd1"
const managerPath = "/org/freedesktop/systemd1"

type unitRow struct {
	Name, Description, Load, Active, Sub, Following string
	Path                                            dbus.ObjectPath
	Job                                             uint32
	JobType                                         string
	JobPath                                         dbus.ObjectPath
}
type UnitReport struct {
	Unit, Load, Active, Sub string
}

func queryUnits(ctx context.Context, obj interface {
	CallWithContext(context.Context, string, dbus.Flags, ...any) *dbus.Call
}, names []string) ([]UnitReport, error) {
	var rows []unitRow
	if err := obj.CallWithContext(ctx, managerName+".Manager.ListUnitsByNames", 0, names).Store(&rows); err != nil {
		return nil, err
	}
	result := make([]UnitReport, 0, len(names))
	for _, name := range names {
		r := UnitReport{Unit: name, Load: "desconhecido"}
		for _, row := range rows {
			if row.Name == name {
				r = UnitReport{name, row.Load, row.Active, row.Sub}
				break
			}
		}
		result = append(result, r)
	}
	return result, nil
}
func Units(parent context.Context, names []string) ([]UnitReport, error) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	conn, err := dbus.Connect("unix:path=/run/dbus/system_bus_socket", dbus.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("D-Bus de sistema indisponível: %w", err)
	}
	defer conn.Close()
	return queryUnits(ctx, conn.Object(managerName, managerPath), names)
}
