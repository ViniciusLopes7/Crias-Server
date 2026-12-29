// crias-tui-next starts read-only. Instance management requires explicit arguments.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/app"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/hubversion"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/metrics"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/ui"
	"golang.org/x/term"
)

type model struct {
	lab      *instances.Lab
	classic  bool
	state    app.State
	color    bool
	ascii    bool
	basic    bool
	engine   *metrics.Engine
	ctx      context.Context
	snapshot *metrics.Snapshot
	monitor  ui.MonitorView
}

type metricsUpdate struct{}

func (m model) waitMetrics() tea.Cmd {
	if m.engine == nil {
		return nil
	}
	return func() tea.Msg {
		// A single bounded wait batches independent collector notifications.
		// The freshness wakeup still covers blocked collectors.
		if !awaitMetrics(m.ctx, m.engine.Done(), m.engine.Changed(), metricsFreshnessWake, metricsBatchWindow) {
			return nil
		}
		return metricsUpdate{}
	}
}

func (m model) Init() tea.Cmd { return m.waitMetrics() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.MouseMsg:
		return m.monitorPointer(v)
	case metricsUpdate:
		if m.engine != nil {
			s := m.engine.Snapshot(time.Now())
			m.snapshot = &s
			m.refreshMonitor()
			return m, m.waitMetrics()
		}
	case tea.WindowSizeMsg:
		if m.lab != nil && m.lab.Pending {
			m.lab.Key("esc")
		}
		m.state = m.state.Resize(v.Width, v.Height)
	case tea.KeyPressMsg:
		if m.lab != nil && m.state.Tab == 1 && m.state.Overlay == app.OverlayNone && m.state.Focus != app.FocusContext {
			if m.state.Width >= 60 && m.state.Height >= 20 {
				if m.lab.Key(v.String()) {
					return m, nil
				}
			} else if v.String() == "enter" {
				return m, nil
			}
		}
		if m.monitorKey(v.String()) {
			return m, nil
		}
		next, quit := m.state.Key(v.String())
		if next.Tab != m.state.Tab || !next.Detail {
			m.monitor.HardwarePage = 0
		}
		m.state = next
		m.refreshMonitor()
		if quit {
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renders state only; no host reads or effects in the render loop.
func (m model) View() tea.View {
	if m.modernMonitor() {
		f := m.monitorFrame()
		return f.View()
	}
	var rows []string
	if m.lab != nil {
		rows = m.lab.Rows()
	}
	v := tea.NewView(ui.Render(m.state, ui.Options{LabRows: rows, Color: m.color, ASCII: m.ascii, Palette16: m.basic, Telemetry: m.snapshot, Monitor: m.monitor}))
	v.AltScreen = true
	return v
}

// terminalOptions avoids assuming truecolor on basic terminals. NO_COLOR
// takes precedence; the terminal renderer still negotiates its capabilities.
func terminalOptions(getenv func(string) string, lookup func(string) (string, bool)) ui.Options {
	termName := strings.ToLower(getenv("TERM"))
	_, noColor := lookup("NO_COLOR")
	ascii := getenv("CRIAS_HUB_ASCII") == "1"
	limited := termName == "linux" || termName == "ansi" ||
		getenv("CRIAS_HUB_COLOR") == "16"
	monochrome := termName == "vt100" || termName == "vt220" || termName == "dumb"
	return ui.Options{Color: !noColor && !monochrome, ASCII: ascii || monochrome, Palette16: limited}
}

const help = "crias-tui-next: painel C03 somente leitura por padrão\nUso: crias-tui-next [--help | --version | --telemetry | --instances-demo | --catalog REGISTRO]\nGerenciamento local: --instances PASTA live MiB ou session MiB.\nAssistente Minecraft: --instances PASTA setup auto (ou MiB).\nAdministração: crias-hubctl panel -game minecraft|terraria -dir DIR. Sem TTY: use crias-hubctl arch-validate."

func run(args []string, stdin, stdout *os.File, stderr io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			fmt.Fprintln(stdout, help)
			return 0
		case "--version":
			fmt.Fprintln(stdout, hubversion.String("crias-tui-next"))
			return 0
		}
	}
	telemetry := len(args) == 1 && args[0] == "--telemetry"
	demo := len(args) == 1 && args[0] == "--instances-demo"
	catalog := len(args) == 2 && args[0] == "--catalog"
	if len(args) != 0 && !telemetry && !demo && !catalog {
		fmt.Fprintln(stderr, help)
		return 2
	}
	if !term.IsTerminal(int(stdin.Fd())) || !term.IsTerminal(int(stdout.Fd())) ||
		os.Getenv("TERM") == "" || os.Getenv("TERM") == "dumb" {
		fmt.Fprintln(stderr, "Terminal interativo necessario; use crias-hubctl arch-validate.")
		return 2
	}
	if os.Geteuid() == 0 {
		fmt.Fprintln(stderr, "Hub C03: execute sem root.")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	options := terminalOptions(os.Getenv, os.LookupEnv)
	m := model{state: app.New(), classic: os.Getenv("HUB_UI") == "classic", color: options.Color, ascii: options.ASCII, basic: options.Palette16, ctx: ctx}
	if catalog {
		lab, err := instances.Catalog(args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		m.lab = lab
		m.state.Tab = 1
	}
	if demo {
		m.lab = instances.Demo()
		m.state.Tab = 1
	}
	if telemetry {
		m.engine = metrics.NewHostEngineWithServices(ctx, os.DirFS("/proc"), os.DirFS("/sys"), func(at time.Time) metrics.Capacity {
			return metrics.Space("/", at)
		})
		defer m.engine.Stop()
		s := m.engine.Snapshot(time.Now())
		m.snapshot = &s
		m.monitor.Window = time.Minute
		m.refreshMonitor()
	}
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(stdin), tea.WithOutput(stdout))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(stderr, "C03:", err)
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--instances" {
		if err := manage(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
