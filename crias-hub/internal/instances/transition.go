package instances

import (
	"errors"
	"sync"
)

// Runtime separates transition policy from Java process supervision.
type Runtime interface {
	Active() (map[string]bool, error)
	Preflight(Server) error
	SaveStop(Server) error
	StartReady(Server) error
}
type Controller struct{ mu sync.Mutex }

var ErrBusy = errors.New("operação em curso")

func (c *Controller) Apply(f Fleet, id string, r Runtime) error {
	if !c.mu.TryLock() {
		return ErrBusy
	}
	defer c.mu.Unlock()
	active, err := r.Active()
	if err != nil {
		return err
	}
	f.Running = active
	plan, err := f.Switch(id)
	if err != nil || plan.Start == "" {
		return err
	}
	var old, next Server
	for _, s := range f.Servers {
		if s.ID == plan.Stop {
			old = s
		}
		if s.ID == plan.Start {
			next = s
		}
	}
	if err = r.Preflight(next); err != nil {
		return err
	}
	if plan.Stop != "" {
		if err = r.SaveStop(old); err != nil {
			return err
		}
	}
	// Check again after stop. Never restart a second server if state is ambiguous.
	check := func(target string) error {
		running, e := r.Active()
		if e != nil {
			return e
		}
		f.Running = running
		p, e := f.Switch(target)
		if e != nil {
			return e
		}
		if p.Stop != "" || p.Start != target {
			return errors.New("estado alterado, revise a operação")
		}
		return nil
	}
	if err = check(id); err != nil {
		return err
	}
	if err = r.StartReady(next); err == nil || plan.Stop == "" {
		return err
	}
	if e := check(old.ID); e != nil {
		return errors.Join(err, e)
	}
	if e := r.Preflight(old); e != nil {
		return errors.Join(err, e)
	}
	return errors.Join(err, r.StartReady(old))
}
