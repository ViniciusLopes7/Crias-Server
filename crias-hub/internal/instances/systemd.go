package instances

import (
	"context"
	"fmt"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/systembus"
)

func Units(ctx context.Context, servers []Server) ([]systembus.UnitReport, error) {
	names := make([]string, 0, len(servers))
	for _, s := range servers {
		if !idPattern.MatchString(s.ID) {
			return nil, fmt.Errorf("ID inválido")
		}
		names = append(names, s.Unit())
	}
	return systembus.Units(ctx, names)
}

func ControlService(ctx context.Context, s Server, action, confirmation string) (systembus.UnitReport, error) {
	if !idPattern.MatchString(s.ID) || confirmation != s.Unit() {
		return systembus.UnitReport{}, fmt.Errorf("confirme o nome exato da unidade cadastrada")
	}
	t := s.identity()
	if action != "stop" {
		var err error
		t, err = s.hostTarget()
		if err != nil {
			return systembus.UnitReport{}, err
		}
		r, err := Resources()
		if err != nil {
			return systembus.UnitReport{}, err
		}
		action, err = serviceAction(action, r, s)
		if err != nil {
			return systembus.UnitReport{}, err
		}
		if err = systembus.CheckReservations(ctx, t, r.GameBudgetMiB, r.CPUPercent); err != nil {
			return systembus.UnitReport{}, err
		}
	}
	return systembus.Control(ctx, t, action)
}

// RestartUnit can also start a stopped service. If there is insufficient
// headroom for a new JVM, let systemd restart only an already active one.
func serviceAction(action string, r ResourceReport, s Server) (string, error) {
	if err := r.CheckStart(s.Limit, s.CPU); err != nil {
		if action == "restart" && s.Limit > 0 && s.Limit <= r.GameBudgetMiB && s.CPU > 0 && s.CPU <= r.CPUPercent {
			return "try-restart", nil
		}
		return "", err
	}
	return action, nil
}
func (s Server) javaArgs() []string {
	return append(s.heapArgs(), "-jar", "server.jar", "nogui")
}
func (s Server) heapArgs() []string {
	return []string{"-Xms256M", fmt.Sprintf("-Xmx%dM", s.Heap)}
}

func (s Server) identity() systembus.Target {
	return systembus.Target{Unit: s.Unit(), User: s.User(), Directory: s.Root()}
}
func (s Server) launchTarget() (systembus.Target, error) {
	t := s.identity()
	if err := (Fleet{Servers: []Server{s}}).Validate(); err != nil {
		return t, err
	}
	java, err := s.JavaPath()
	if err != nil {
		return t, err
	}
	c, err := s.unitLaunch()
	if err != nil {
		return t, err
	}
	t.Args = append([]string{java}, c.args...)
	t.MemoryBytes = uint64(s.Limit) << 20
	t.CPUQuotaUSec = uint64(s.CPU) * 10000
	return t, nil
}
func CheckService(ctx context.Context, s Server) error {
	target, err := s.hostTarget()
	if err != nil {
		return err
	}
	return systembus.Check(ctx, target)
}

// Resolve Java on the service host only. Offline plans can target a different machine.
func (s Server) hostTarget() (systembus.Target, error) {
	t, err := s.launchTarget()
	if err != nil {
		return t, err
	}
	if s.UnitLoader != "" {
		_, err = verifyJava(t.Args[0], s.UnitJavaMajor())
	}
	return t, err
}
