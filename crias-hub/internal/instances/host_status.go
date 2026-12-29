package instances

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
)

func ProfileGovernor(name string) string {
	switch name {
	case "eco":
		return "powersave"
	case "balanced":
		return "schedutil"
	case "performance":
		return "performance"
	}
	return ""
}

type HostStatus struct {
	HubRSSMiB        *float64
	MemoryPressure10 *float64
	HottestSensorC   *float64
}

func HostSignals(root fs.FS) HostStatus {
	var s HostStatus
	if b, e := fs.ReadFile(root, "proc/self/status"); e == nil {
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) == 3 && f[0] == "VmRSS:" && f[2] == "kB" {
				if n, e := strconv.ParseUint(f[1], 10, 64); e == nil {
					v := float64(n) / 1024
					s.HubRSSMiB = &v
				}
				break
			}
		}
	}
	if b, e := fs.ReadFile(root, "proc/pressure/memory"); e == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "some ") {
				continue
			}
			for _, f := range strings.Fields(line) {
				if raw, ok := strings.CutPrefix(f, "avg10="); ok {
					if v, e := strconv.ParseFloat(raw, 64); e == nil && !math.IsNaN(v) && v >= 0 && v <= 100 {
						s.MemoryPressure10 = &v
					}
				}
			}
		}
	}
	if sys, e := fs.Sub(root, "sys"); e == nil {
		now := time.Now()
		for _, group := range []metrics.Sensors{metrics.ReadSensors(sys, now), metrics.ReadThermalZones(sys, now)} {
			for _, sensor := range group.Values {
				v := sensor.Value
				if v.Diagnostic(metrics.Celsius) == metrics.Available && (s.HottestSensorC == nil || v.Value > *s.HottestSensorC) {
					x := v.Value
					s.HottestSensorC = &x
				}
			}
		}
	}
	return s
}

func HostLines() []string { return HostLinesForPanel(true) }
func HostLinesForPanel(classic bool) []string {
	r, err := Resources()
	if err != nil {
		return []string{"Recursos indisponíveis", err.Error()}
	}
	h := HostSignals(os.DirFS("/"))
	show := func(n *float64, unit string) string {
		if n == nil {
			return "n/d"
		}
		return fmt.Sprintf("%.2f%s", *n, unit)
	}
	reserve := "Reserva base"
	if r.CustomReserveMiB > 0 {
		reserve = "Reserva manual"
	}
	lines := []string{fmt.Sprintf("RAM %d MiB  |  disponível %d MiB", r.MemoryMiB, r.AvailableMiB),
		fmt.Sprintf("%s %d MiB | folga na partida %d MiB", reserve, r.HostReserve(), r.StartMargin()),
		"Inclui sistema, Hub, SSH e serviços auxiliares.",
		fmt.Sprintf("Jogos %d MiB  |  teto de partida %d MiB", r.GameBudgetMiB, r.StartBudget()),
		"Outras instâncias também consomem o orçamento.",
		"Pressão de RAM (10 s) " + show(h.MemoryPressure10, "%"),
		"Sensor mais quente " + show(h.HottestSensorC, " °C"), "Hub neste processo (RSS) " + show(h.HubRSSMiB, " MiB"),
	}
	if !classic {
		return append(lines, "", "Perfis de CPU · conforme o suporte do processador", "Econômico       powersave", "Equilibrado     schedutil", "Desempenho      performance")
	}
	return append(append([]string{"HOST  /  ARCH MINIMAL"}, lines...), "Prévia de CPU com crias-hubctl host-tuning -profile",
		"eco          Econômico      powersave",
		"balanced     Equilibrado    schedutil",
		"performance  Desempenho     performance",
		"Escolha conforme o suporte do processador.")
}
