package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
)

// This report describes the visible host, not a promise of global tuning.
type hostTuningReport struct {
	instances.ResourceReport
	Swappiness, VFSCachePressure *int
	SwapMiB, ZramSwapMiB         *int
	Governors, Schedulers        map[string]string
	ProcessOpenFiles             *uint64
	NewUnitOpenFiles             int
	GlobalChanges                bool
	Notes                        []string
}

func inspectHost(root fs.FS, r instances.ResourceReport) hostTuningReport {
	number := func(file string) *int {
		b, err := fs.ReadFile(root, file)
		if err != nil {
			return nil
		}
		v, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err != nil || v < 0 {
			return nil
		}
		return &v
	}
	scan := func(pattern string, scheduler bool) map[string]string {
		values := map[string]string{}
		names, _ := fs.Glob(root, pattern)
		for _, file := range names {
			b, err := fs.ReadFile(root, file)
			if err != nil {
				continue
			}
			key := path.Base(path.Dir(file))
			value := strings.TrimSpace(string(b))
			if scheduler {
				key = path.Base(path.Dir(path.Dir(file)))
				if strings.HasPrefix(key, "loop") || strings.HasPrefix(key, "ram") || strings.HasPrefix(key, "zram") {
					continue
				}
				_, rest, ok := strings.Cut(value, "[")
				if !ok {
					continue
				}
				value, _, ok = strings.Cut(rest, "]")
				if !ok {
					continue
				}
			}
			values[key] = value
		}
		return values
	}
	h := hostTuningReport{ResourceReport: r, Swappiness: number("proc/sys/vm/swappiness"), VFSCachePressure: number("proc/sys/vm/vfs_cache_pressure"), Governors: scan("sys/devices/system/cpu/cpufreq/policy*/scaling_governor", false), Schedulers: scan("sys/block/*/queue/scheduler", true), NewUnitOpenFiles: instances.UnitOpenFiles}
	if b, err := fs.ReadFile(root, "proc/swaps"); err == nil {
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		valid := strings.HasPrefix(lines[0], "Filename")
		total, zram := 0, 0
		for _, line := range lines[1:] {
			f := strings.Fields(line)
			if len(f) < 5 {
				valid = false
				break
			}
			size, e := strconv.Atoi(f[2])
			if e != nil || size < 0 {
				valid = false
				break
			}
			total += size
			if strings.HasPrefix(f[0], "/dev/zram") {
				zram += size
			}
		}
		if valid {
			total /= 1024
			zram /= 1024
			h.SwapMiB = &total
			h.ZramSwapMiB = &zram
		}
	}
	h.Notes = []string{"A reserva de RAM e as cotas de CPU consideram os limites visíveis. Swap não aumenta o orçamento dos jogos.", "O Hub não altera sysctl, ZRAM, governador de CPU ou escalonador de disco."}
	if h.SwapMiB != nil && *h.SwapMiB == 0 {
		h.Notes = append(h.Notes, "Sem swap ativa. Em máquinas com pouca RAM, avalie ZRAM antes de aumentar o heap.")
	}
	if r.AvailableMiB < r.GameBudgetMiB {
		h.Notes = append(h.Notes, "RAM disponível abaixo do orçamento teórico. Reduza o limite da sessão ou pare outros processos.")
	}
	return h
}

func hostTuning(args []string) error {
	if len(args) != 0 {
		return errors.New("use host-tuning sem argumentos")
	}
	r, err := instances.Resources()
	if err != nil {
		return err
	}
	h := inspectHost(os.DirFS("/"), r)
	var limit syscall.Rlimit
	if syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit) == nil {
		h.ProcessOpenFiles = &limit.Cur
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(h)
}
