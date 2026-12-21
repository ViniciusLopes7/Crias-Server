package instances

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Usage struct {
	Alert      string `json:"Alert,omitempty"`
	PID        int
	RSSBytes   uint64
	CPUPercent *float64
}
type processSample struct {
	at           time.Time
	start, ticks uint64
}

// Linux exports utime and stime in USER_HZ (100 on linux/amd64).
// comm can contain spaces and closing parentheses.
func parseProcess(data string, at time.Time, prev processSample) (processSample, Usage, bool) {
	end := strings.LastIndexByte(data, ')')
	if end < 0 {
		return processSample{}, Usage{}, false
	}
	f := strings.Fields(data[end+1:])
	if len(f) < 22 || f[0] == "Z" || f[0] == "X" {
		return processSample{}, Usage{}, false
	}
	var v [4]uint64
	for i, k := range []int{11, 12, 19, 21} {
		n, err := strconv.ParseUint(f[k], 10, 64)
		if err != nil {
			return processSample{}, Usage{}, false
		}
		v[i] = n
	}
	now := processSample{at, v[2], v[0] + v[1]}
	u := Usage{RSSBytes: v[3] * uint64(os.Getpagesize())}
	if !prev.at.IsZero() && prev.start == now.start && now.ticks >= prev.ticks && at.After(prev.at) {
		pct := float64(now.ticks-prev.ticks) / 100 / at.Sub(prev.at).Seconds() * 100
		u.CPUPercent = &pct
	}
	return now, u, true
}

// Usage samples only JVMs owned by this session. Call under the supervisor lock.
func (j *Java) Usage() map[string]Usage {
	out := make(map[string]Usage, len(j.children))
	for id, p := range j.children {
		select {
		case <-p.done:
			continue
		default:
		}
		data, err := os.ReadFile("/proc/" + strconv.Itoa(p.pid) + "/stat")
		if err != nil {
			p.sample = processSample{}
			p.history = timeline{}
			continue
		}
		sample, u, ok := parseProcess(string(data), time.Now(), p.sample)
		p.sample = sample
		if !ok {
			p.history = timeline{}
			continue
		}
		select {
		case <-p.done:
			continue
		default:
		}
		u.PID = p.pid
		out[id] = p.history.record(sample.at, u, p.limits)
	}
	return out
}

// ResetUsage discards the previous interval when telemetry is paused.
func (j *Java) ResetUsage() {
	for _, p := range j.children {
		p.sample = processSample{}
		p.history = timeline{}
	}
}
