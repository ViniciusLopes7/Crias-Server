package instances

import "time"

const window = 60

type Reading struct {
	At time.Time
	Usage
}

type pressure struct {
	high    int
	warning bool
}

func (p *pressure) observe(value, limit float64) {
	if limit <= 0 || value < .8*limit {
		*p = pressure{}
		return
	}
	if value >= .9*limit {
		p.high++
		if p.high >= 3 {
			p.warning = true
		}
	} else {
		p.high = 0
	}
}

type timeline struct {
	samples     [window]Reading
	next, count int
	cpu, ram    pressure
}

func (t *timeline) record(at time.Time, u Usage, limits Server) Usage {
	if t.count > 0 {
		last := t.samples[(t.next+window-1)%window]
		if last.PID != u.PID {
			*t = timeline{}
		} else if gap := at.Sub(last.At); gap > 3*time.Second || gap <= 0 {
			t.cpu = pressure{}
			t.ram = pressure{}
		}
	}
	if u.CPUPercent != nil {
		t.cpu.observe(*u.CPUPercent, float64(limits.CPU))
	} else {
		t.cpu = pressure{}
	}
	t.ram.observe(float64(u.RSSBytes)/(1<<20), float64(limits.Limit))
	switch {
	case t.cpu.warning && t.ram.warning:
		u.Alert = "CPU+RAM"
	case t.cpu.warning:
		u.Alert = "CPU"
	case t.ram.warning:
		u.Alert = "RAM"
	default:
		u.Alert = ""
	}
	t.samples[t.next] = Reading{at, u}
	t.next = (t.next + 1) % window
	t.count = min(window, t.count+1)
	return u
}
func (j *Java) History(id string) []Reading {
	p := j.children[id]
	if p == nil {
		return []Reading{}
	}
	select {
	case <-p.done:
		return []Reading{}
	default:
	}
	t := &p.history
	out := make([]Reading, t.count)
	for i := range out {
		out[i] = t.samples[(t.next+window-t.count+i)%window]
	}
	return out
}
