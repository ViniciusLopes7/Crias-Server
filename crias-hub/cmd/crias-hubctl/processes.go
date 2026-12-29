package main

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
)

type processInfo struct {
	pid              int
	name, state, uid string
	rssKiB           int64
}

func readProcesses(proc fs.FS) ([]processInfo, error) {
	entries, err := fs.ReadDir(proc, ".")
	if err != nil {
		return nil, err
	}
	var rows []processInfo
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if !entry.IsDir() || err != nil || pid < 1 {
			continue
		}
		// A process can exit between enumeration and the read. No cmdline or environment.
		raw, err := fs.ReadFile(proc, entry.Name()+"/status")
		if err != nil {
			continue
		}
		p := processInfo{pid: pid, rssKiB: -1, uid: "?", state: "?"}
		for _, line := range strings.Split(string(raw), "\n") {
			k, value, _ := strings.Cut(line, ":")
			fields := strings.Fields(value)
			if len(fields) == 0 {
				continue
			}
			switch k {
			case "Name":
				p.name = cleanText(strings.TrimSpace(value))
			case "State":
				p.state = fields[0]
			case "Uid":
				p.uid = fields[0]
			case "VmRSS":
				if n, e := strconv.ParseInt(fields[0], 10, 64); e == nil && n >= 0 && len(fields) == 2 && fields[1] == "kB" {
					p.rssKiB = n
				}
			}
		}
		if p.name != "" {
			rows = append(rows, p)
		}
	}
	slices.SortFunc(rows, func(a, b processInfo) int {
		if a.rssKiB > b.rssKiB {
			return -1
		}
		if a.rssKiB < b.rssKiB {
			return 1
		}
		return a.pid - b.pid
	})
	return rows, nil
}

func processMenu(ask func(string) string) error {
	for {
		rows, err := readProcesses(os.DirFS("/proc"))
		if err != nil {
			return err
		}
		opts := []option{{"refresh", "↻  Atualizar lista", "Nova leitura de /proc"}}
		for _, p := range rows {
			rss := "n/d"
			if p.rssKiB >= 0 {
				rss = fmt.Sprintf("%.1f MiB", float64(p.rssKiB)/1024)
			}
			opts = append(opts, option{strconv.Itoa(p.pid), fmt.Sprintf("%6d  %10s  %s", p.pid, rss, p.name), fmt.Sprintf("UID %s • estado %s • apenas consulta", p.uid, p.state)})
		}
		key := pick("Processos", fmt.Sprintf("%d visíveis • PID / RSS / nome • Esc volta", len(rows)), opts, ask)
		if key == "" {
			return nil
		}
		if key == "refresh" {
			continue
		}
		for i, p := range rows {
			if strconv.Itoa(p.pid) == key {
				pick("Processo • "+p.name, opts[i+1].label, []option{{"back", "Voltar à lista", opts[i+1].hint}}, ask)
				break
			}
		}
	}
}
