// Package metrics contains read-only, typed host telemetry contracts.
package metrics

import (
	"math"
	"time"
)

type Availability string

const (
	Available   Availability = "available"
	Partial     Availability = "partial"
	Waiting     Availability = "waiting"
	Unavailable Availability = "unavailable"
	Permission  Availability = "permission"
	Invalid     Availability = "invalid"
	Stale       Availability = "stale"
	Estimated   Availability = "estimated"
)

// Readable reports current inventory coverage, not the validity of a channel.
func (a Availability) Readable() bool { return a == Available || a == Partial }

// Coverage records omitted inventory entries without discarding healthy ones.
type Coverage struct {
	Failed int
	Worst  Availability
}

func (c *Coverage) omit(state Availability) {
	c.Failed++
	rank := func(s Availability) int {
		switch s {
		case Invalid:
			return 3
		case Permission:
			return 2
		case Unavailable:
			return 1
		default:
			return 0
		}
	}
	if rank(state) > rank(c.Worst) {
		c.Worst = state
	}
}

func (c Coverage) state(count int) Availability {
	if c.Failed > 0 {
		if count > 0 {
			return Partial
		}
		return c.Worst
	}
	if count == 0 {
		return Unavailable
	}
	return Available
}

type Unit string

const (
	Percent   Unit = "%"
	Bytes     Unit = "B"
	MHz       Unit = "MHz"
	Celsius   Unit = "°C"
	RPM       Unit = "rpm"
	Watts     Unit = "W"
	WattHours Unit = "Wh"
	AmpHours  Unit = "Ah"
	Volts     Unit = "V"
	Amps      Unit = "A"
	Joules    Unit = "J"
	Boolean   Unit = "bool"
	BytesRate Unit = "B/s"
)

type Sample struct {
	Value  float64
	Unit   Unit
	Source string
	Scope  string
	At     time.Time
	State  Availability
}

func observed(value float64, unit Unit, source, scope string, at time.Time) Sample {
	return Sample{Value: value, Unit: unit, Source: source, Scope: scope, At: at, State: Available}
}

func missing(state Availability, unit Unit, source, scope string, at time.Time) Sample {
	return Sample{Unit: unit, Source: source, Scope: scope, At: at, State: state}
}

// Diagnostic normalizes invalid units and nonfinite or out-of-range values.
func (s Sample) Diagnostic(unit Unit) Availability {
	if s.State == Available || s.State == Estimated {
		if s.Unit != unit || math.IsNaN(s.Value) || math.IsInf(s.Value, 0) || unit == Bytes && s.Value < 0 {
			return Invalid
		}
	}
	return s.State
}

// Valid reports an actual observation, not an estimate or a missing value.
func (s Sample) Valid() bool {
	return s.State == Available && !math.IsNaN(s.Value) && !math.IsInf(s.Value, 0)
}

const (
	FastCadence    = time.Second
	SensorCadence  = 2 * time.Second
	BatteryCadence = 10 * time.Second
	SpaceCadence   = 30 * time.Second
	ServiceCadence = 15 * time.Second
)

type Profile uint8

const (
	Balanced Profile = iota
	Economy
	Detailed
)

func (p Profile) Interval(base time.Duration) time.Duration {
	switch p {
	case Economy:
		return base * 3
	case Detailed:
		return base / 2
	default:
		return base
	}
}
