package main

import (
	"fmt"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"strings"
)

func chart(samples []instances.Reading, limit float64, cpu bool) string {
	levels := []rune("▁▂▃▄▅▆▇█")
	var line strings.Builder
	for _, r := range samples {
		value := float64(r.RSSBytes) / (1 << 20)
		if cpu {
			if r.CPUPercent == nil {
				line.WriteRune('·')
				continue
			}
			value = *r.CPUPercent
		}
		line.WriteRune(levels[min(len(levels)-1, int(value/limit*float64(len(levels))))])
	}
	return line.String()
}
func (m liveModel) historyLines() []string {
	s := m.fleet.Servers[m.index]
	rows := m.readings
	lines := []string{"HISTÓRICO LOCAL | " + s.ID, "Esc volta | últimas 60 leituras"}
	if len(rows) == 0 {
		return append(lines, "Aguardando dados da JVM...")
	}
	last := rows[len(rows)-1]
	var cpuSum, cpuMax, memSum, memMax float64
	var n int
	for _, r := range rows {
		if r.CPUPercent != nil {
			cpuSum += *r.CPUPercent
			cpuMax = max(cpuMax, *r.CPUPercent)
			n++
		}
		mem := float64(r.RSSBytes) / (1 << 20)
		memSum += mem
		memMax = max(memMax, mem)
	}
	cpu := "CPU | aguardando segunda leitura"
	if n > 0 && last.CPUPercent != nil {
		cpu = fmt.Sprintf("CPU %%   atual %.1f  média %.1f  pico %.1f", *last.CPUPercent, cpuSum/float64(n), cpuMax)
	}
	alert := "Sem alerta sustentado"
	if last.Alert != "" {
		alert = "ALERTA | " + last.Alert
	}
	return append(lines, fmt.Sprintf("PID %d | %d amostras | %s", last.PID, len(rows), last.At.Format("15:04:05")), "", cpu, chart(rows, float64(s.CPU), true), "", fmt.Sprintf("RSS MiB atual %.1f  média %.1f  pico %.1f", float64(last.RSSBytes)/(1<<20), memSum/float64(len(rows)), memMax), chart(rows, float64(s.Limit), false), "", fmt.Sprintf("Escala planejada | CPU %d%% | RAM %d MiB", s.CPU, s.Limit), alert, "Alerta a partir de 90% por 3 leituras consecutivas.")
}
