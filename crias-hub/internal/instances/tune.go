package instances

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
)

type Hardware struct {
	MemoryMiB, CPUPercent                              int
	CgroupV2                                           bool
	Tier                                               string
	MinecraftPlayers, ViewDistance, SimulationDistance int
	TerrariaPlayers, TerrariaNPCStream                 int
}

func DetectHardware() (Hardware, error) {
	return detectHardware(os.DirFS("/"), runtime.NumCPU())
}

func detectHardware(root fs.FS, cores int) (Hardware, error) {
	h := Hardware{CPUPercent: cores * 100}
	raw, e := fs.ReadFile(root, "proc/meminfo")
	if e != nil {
		return h, e
	}
	var kb int
	if _, e = fmt.Sscanf(string(raw), "MemTotal: %d kB", &kb); e != nil || kb <= 0 {
		return h, errors.New("RAM indisponível")
	}
	h.MemoryMiB = kb / 1024
	const base = "sys/fs/cgroup"
	if _, e = fs.Stat(root, base+"/cgroup.controllers"); e == nil {
		h.CgroupV2 = true
		raw, e = fs.ReadFile(root, "proc/self/cgroup")
		if e != nil {
			return h, e
		}
		rel := ""
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "0::/") {
				rel = line[3:]
				break
			}
		}
		if rel == "" || path.Clean(rel) != rel {
			return h, errors.New("cgroup inválido")
		}
		for dir := base + strings.TrimSuffix(rel, "/"); ; dir = path.Dir(dir) {
			if _, e = fs.Stat(root, dir); e != nil {
				return h, e
			}
			for _, key := range []string{"memory.max", "cpu.max"} {
				b, err := fs.ReadFile(root, dir+"/"+key)
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				if err != nil {
					return h, err
				}
				parts := strings.Fields(string(b))
				if key == "memory.max" && len(parts) != 1 || key == "cpu.max" && len(parts) != 2 {
					return h, errors.New("limite cgroup inválido")
				}
				if parts[0] == "max" {
					continue
				}
				n, err := strconv.ParseInt(parts[0], 10, 64)
				if err != nil || n < 0 {
					return h, errors.New("cota inválida")
				}
				if key == "memory.max" {
					h.MemoryMiB = min(h.MemoryMiB, int(n>>20))
				} else {
					period, err := strconv.ParseInt(parts[1], 10, 64)
					if err != nil || period <= 0 || n > 1<<55 {
						return h, errors.New("período ou cota inválida")
					}
					h.CPUPercent = min(h.CPUPercent, int(n*100/period))
				}
			}
			if dir == base {
				break
			}
		}
	} else if !errors.Is(e, fs.ErrNotExist) {
		return h, e
	}
	if h.MemoryMiB < 1 || h.CPUPercent < 1 {
		return h, errors.New("recursos insuficientes")
	}
	switch {
	case h.MemoryMiB < 3072 || h.CPUPercent <= 200:
		h.Tier = "LOW"
		h.MinecraftPlayers, h.ViewDistance, h.SimulationDistance = 6, 4, 3
		h.TerrariaPlayers, h.TerrariaNPCStream = 8, 30
	case h.MemoryMiB < 12288 || h.CPUPercent <= 600:
		h.Tier = "MID"
		h.MinecraftPlayers, h.ViewDistance, h.SimulationDistance = 16, 8, 5
		h.TerrariaPlayers, h.TerrariaNPCStream = 16, 60
	default:
		h.Tier = "HIGH"
		h.MinecraftPlayers, h.ViewDistance, h.SimulationDistance = 40, 12, 8
		h.TerrariaPlayers, h.TerrariaNPCStream = 64, 90
	}
	return h, nil
}

type TunePlan struct {
	Host                           Hardware
	ReserveMiB, OtherMiB, OtherCPU int
	Before, After                  Server
	Confirm                        string
	Applied                        bool
}

func (s *Store) Tune(id string, h Hardware, confirm string) (TunePlan, error) {
	p := TunePlan{Host: h}
	entry := s.Entries[id]
	if entry == nil {
		return p, errors.New("instância ausente")
	}
	p.Before = entry.Server
	p.After = p.Before
	for key, other := range s.Entries {
		if key != id {
			p.OtherMiB += other.Server.Limit
			p.OtherCPU += other.Server.CPU
		}
	}
	p.ReserveMiB = max(512, h.MemoryMiB/10)
	budget := h.MemoryMiB - p.ReserveMiB
	count := len(s.Entries)
	p.After.Limit = min(16384, budget/count, budget-p.OtherMiB)
	p.After.CPU = min(400, h.CPUPercent/count, h.CPUPercent-p.OtherCPU)
	if p.After.Limit < 1024 || p.After.CPU < 1 {
		return p, errors.New("sem capacidade para os perfis simultâneos")
	}
	p.After.Heap = p.After.Limit - max(512, p.After.Limit/4)
	if e := (Fleet{Servers: []Server{p.After}}).Validate(); e != nil {
		return p, e
	}
	if p.Before == p.After {
		if confirm != "" {
			return p, errors.New("perfil já ajustado")
		}
		return p, nil
	}
	data, e := json.Marshal(p)
	if e != nil {
		return p, e
	}
	p.Confirm = fmt.Sprintf("%x", sha256.Sum256(append(data, []byte(s.root+"\x00"+entry.Current)...)))
	if confirm == "" {
		return p, nil
	}
	if p.Confirm != confirm {
		return p, errors.New("recalcule o plano antes de confirmar")
	}
	if e = s.Configure(p.Before, p.After); e != nil {
		return p, e
	}
	p.Applied = true
	p.Confirm = ""
	return p, nil
}
