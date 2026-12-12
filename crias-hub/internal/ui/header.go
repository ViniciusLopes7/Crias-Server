package ui

import (
	"fmt"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
)

// Only CPU package readings with known driver semantics qualify for the
// header. Never substitute GPU, NVMe or an ambiguous ACPI zone.
func cpuTemperature(r metrics.Reading[metrics.Sensors]) string {
	if !r.State.Readable() {
		return "Temp CPU: " + availability(r.State)
	}
	best := metrics.Unavailable
	rank := func(state metrics.Availability) int {
		switch state {
		case metrics.Invalid:
			return 4
		case metrics.Permission:
			return 3
		case metrics.Stale:
			return 2
		case metrics.Waiting:
			return 1
		default:
			return 0
		}
	}
	for _, candidate := range []struct {
		driver string
		label  string
		title  string
		prefix bool
	}{
		{"k10temp", "Tdie", "CPU Tdie máx", false},
		{"coretemp", "Package id ", "CPU pacote máx", true},
		{"k10temp", "Tctl", "CPU Tctl máx", false},
	} {
		var highest metrics.Sample
		for _, v := range r.Data.Values {
			match := v.Label == candidate.label
			if candidate.prefix {
				match = strings.HasPrefix(v.Label, candidate.label)
			}
			if v.Driver != candidate.driver || !match {
				continue
			}
			state := v.Value.Diagnostic(metrics.Celsius)
			if rank(state) > rank(best) {
				best = state
			}
			if state != metrics.Available {
				continue
			}
			if !highest.Valid() || v.Value.Value > highest.Value {
				highest = v.Value
			}
		}
		if highest.Valid() {
			return fmt.Sprintf("%s%s: %.1f°C", candidate.title, partialSuffix(r.State), highest.Value)
		}
	}
	return "Temp CPU" + partialSuffix(r.State) + ": " + availability(best)
}

// Powercap domains may overlap. Only a single named package can be
// summarized, without implying whole-host power or summing domains.
func packagePower(r metrics.Reading[metrics.PowerDomains]) string {
	const label = "Pot. pacote CPU: "
	if r.State != metrics.Available {
		return label + availability(r.State)
	}
	var packages []metrics.PowerDomain
	for _, d := range r.Data.Values {
		if d.NameState == metrics.Available && strings.HasPrefix(d.Name, "package-") {
			packages = append(packages, d)
		}
	}
	if len(packages) > 1 {
		return label + "múltiplos (ver Hardware)"
	}
	if len(packages) == 0 {
		return label + "indisponível"
	}
	sample, average := packages[0].SummaryEvidence()
	if sample.State == metrics.Available || sample.State == metrics.Estimated {
		source, estimate := "instant.", ""
		if average {
			source = "média"
		}
		if sample.State == metrics.Estimated {
			estimate = "~"
		}
		return fmt.Sprintf("%s%s%.1f W (%s)", label, estimate, sample.Value, source)
	}
	return label + availability(sample.State)
}

func batteryHeader(r metrics.Reading[metrics.PowerSupplies]) string {
	label := "Bat" + partialSuffix(r.State) + ": "
	if !r.State.Readable() {
		return label + availability(r.State)
	}
	var batteries []metrics.Battery
	for _, b := range r.Data.Batteries {
		if b.Present.Valid() && b.Present.Unit == metrics.Boolean && b.Present.Value == 0 {
			continue
		}
		batteries = append(batteries, b)
	}
	switch len(batteries) {
	case 0:
		if r.State == metrics.Partial {
			return label + "indisponível"
		}
		return label + "ausente"
	case 1:
		b := batteries[0]
		return label + percent(b.Capacity)
	default:
		return label + "múltiplas"
	}
}

func hardwareHeader(s metrics.Snapshot) []line {
	h := s.Hardware
	return []line{
		{cpuTemperature(h.Sensors) + " | " + batteryHeader(h.Supplies), normal},
		{packagePower(h.Domains), normal},
	}
}
