package instances

import (
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"time"
)

type Schedule struct {
	Persistent bool      `json:"persistent,omitempty"`
	Interval   string    `json:"interval"`
	Next       time.Time `json:"next"`
	LastBackup string    `json:"lastBackup,omitempty"`
	Failure    string    `json:"failure,omitempty"`
}

func (j *Java) SetSchedule(id, interval string) error {
	j.Active()
	p := j.children[id]
	if p == nil {
		return errors.New("inicie a instância antes de agendar")
	}
	if interval == "off" {
		p.schedule = nil
		return nil
	}
	d, err := Interval(interval)
	if err != nil {
		return err
	}
	p.schedule = &Schedule{Interval: d.String(), Next: time.Now().Add(d)}
	return nil
}

func (j *Java) Schedules() map[string]Schedule {
	out := map[string]Schedule{}
	for id, p := range j.children {
		if p.schedule == nil {
			continue
		}
		select {
		case <-p.done:
			continue
		default:
		}
		out[id] = *p.schedule
	}
	return out
}

func (j *Java) NextBackup() (string, time.Time) {
	var due time.Time
	var selected string
	for id, p := range j.children {
		if p.schedule == nil || p.schedule.Next.IsZero() {
			continue
		}
		select {
		case <-p.done:
			continue
		default:
		}
		if due.IsZero() || p.schedule.Next.Before(due) {
			due = p.schedule.Next
			selected = id
		}
	}
	return selected, due
}

// Reserve a GiB beyond the logical size, before suspending world saves.
func (j *Java) backupSpace(id string) error {
	dir, err := j.Store.Path(id)
	if err != nil {
		return err
	}
	var bytes int64
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if j.Ctx.Err() != nil {
			return j.Ctx.Err()
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		bytes += info.Size()
		return nil
	})
	if err != nil {
		return err
	}
	if int64(j.Store.Fleet(0).Budget.FreeDisk) < 1024+((bytes+(1<<20)-1)>>20) {
		return errors.New("espaço insuficiente para cópia e reserva de 1 GiB")
	}
	return nil
}

// RunDue is called by the same loop as start/stop. A failed job stays paused.
func (j *Java) RunDue(now time.Time) error {
	id, due := j.NextBackup()
	if id == "" || now.Before(due) {
		return nil
	}
	job := j.children[id].schedule
	err := j.backupSpace(id)
	var key string
	if err == nil {
		key, err = j.Backup(id)
	}
	if err != nil {
		job.Next = time.Time{}
		job.Failure = err.Error()
		if job.Persistent {
			if e := j.Store.savePolicy(id, &Policy{Interval: job.Interval, Paused: true}); e != nil {
				return errors.Join(err, errors.New("não foi possível persistir a pausa"), e)
			}
		}
		return err
	}
	interval, _ := time.ParseDuration(job.Interval)
	job.Next = time.Now().Add(interval)
	job.LastBackup = key
	return nil
}

// Policy belongs to the local registry. Portable imports never opt in.
type Policy struct {
	Interval string `json:"interval"`
	Paused   bool   `json:"paused,omitempty"`
}

func Interval(value string) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil || d < time.Minute || d > 7*24*time.Hour {
		return 0, errors.New("intervalo entre 1m e 168h")
	}
	return d, nil
}

func (s *Store) savePolicy(id string, policy *Policy) error {
	e := s.Entries[id]
	if e == nil {
		return errors.New("instância ausente")
	}
	copyEntry := *e
	copyEntry.Policy = policy
	candidate := *s
	candidate.Entries = maps.Clone(s.Entries)
	candidate.Entries[id] = &copyEntry
	if err := candidate.commit(); err != nil {
		return err
	}
	s.Entries = candidate.Entries
	return nil
}
func (j *Java) SetPolicy(id, value string) error {
	var policy *Policy
	if value != "off" {
		d, err := Interval(value)
		if err != nil {
			return err
		}
		policy = &Policy{Interval: d.String()}
	}
	if err := j.Store.savePolicy(id, policy); err != nil {
		return err
	}
	if p := j.children[id]; p != nil {
		p.activatePolicy(policy)
	}
	return nil
}
func (p *child) activatePolicy(policy *Policy) {
	p.schedule = nil
	if policy == nil {
		return
	}
	d, err := Interval(policy.Interval)
	if err != nil {
		return
	}
	p.schedule = &Schedule{Interval: d.String(), Persistent: true, Next: time.Now().Add(d)}
	if policy.Paused {
		p.schedule.Next = time.Time{}
		p.schedule.Failure = "pausado após falha, reconfigure a política"
	}
}
