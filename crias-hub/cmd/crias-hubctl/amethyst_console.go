package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/journal"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/rcon"
)

func rconPanel(dir string, port int) error {
	for {
		cmd, ok := field("Console RCON", "Comando Minecraft · sem barra", fmt.Sprintf("%s · porta %d", dir, port), "", false, false)
		if !ok || strings.TrimSpace(cmd) == "" {
			return nil
		}
		if reviewInput(nil, cmd, "Digite enviar para executar no Minecraft") != "enviar" {
			continue
		}
		var out displayBuffer
		err := withProgress("Console RCON", func() error { return rcon.Console(context.Background(), dir, port, strings.NewReader(cmd+"\n"), &out) })
		if err != nil {
			return err
		}
		if err = present("Console RCON", strings.TrimSuffix(out.String(), "minecraft> ")); err != nil {
			return err
		}
	}
}

type journalTail struct {
	mu    sync.Mutex
	data  []byte
	ended bool
}

func (t *journalTail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	const limit = 32 << 10
	n := len(p)
	if n >= limit {
		t.data = append(t.data[:0], p[n-limit:]...)
	} else {
		t.data = append(t.data[max(0, len(t.data)+n-limit):], p...)
	}
	return n, nil
}

type journalScreen struct {
	tail   *journalTail
	title  string
	report amethyst.Report
	follow bool
}

func (m journalScreen) Init() tea.Cmd  { return waitTick() }
func (m journalScreen) View() tea.View { return m.report.View() }
func (m journalScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(taskTick); ok {
		m.tail.mu.Lock()
		text, ended := string(m.tail.data), m.tail.ended
		m.tail.mu.Unlock()
		if m.follow {
			m.report.Body = []string{text}
			m.report.Resize(m.report.Width, m.report.Height)
			n, _ := m.report.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
			m.report = n.(amethyst.Report)
		}
		if ended && m.follow {
			m.report.Title = m.title + " · encerrado"
			return m, nil
		}
		return m, waitTick()
	}
	switch v := msg.(type) {
	case tea.KeyPressMsg:
		switch v.String() {
		case "end":
			m.follow = true
		case "up", "pgup", "home":
			m.follow = false
		}
	case tea.MouseWheelMsg:
		if amethyst.MouseMode() != tea.MouseModeNone {
			m.follow = false
		}
	case tea.MouseClickMsg:
		if amethyst.MouseMode() != tea.MouseModeNone {
			m.follow = false
		}
	}
	if m.follow {
		m.report.Title = m.title + " · ao vivo"
	} else {
		m.report.Title = m.title + " · pausado · End retoma"
	}
	n, c := m.report.Update(msg)
	m.report = n.(amethyst.Report)
	return m, c
}
func followPanel(id string) error {
	return followOutput("Diário · "+id, func(ctx context.Context, t *journalTail) error {
		return journal.Read(ctx, "minecraft@"+id+".service", "follow", t, t)
	})
}
func chunkyPanel(dir, port, period string) error {
	p, err := strconv.Atoi(port)
	if err != nil || p < 1024 || p > 65535 {
		return fmt.Errorf("porta RCON inválida")
	}
	seconds, err := strconv.Atoi(period)
	if err != nil {
		return err
	}
	return followOutput("Chunky", func(ctx context.Context, t *journalTail) error { return rcon.Chunky(ctx, dir, p, seconds, t) })
}
func followOutput(title string, read func(context.Context, *journalTail) error) error {
	ctx, cancel := context.WithCancel(context.Background())
	tail := new(journalTail)
	done := make(chan error, 1)
	go func() {
		err := read(ctx, tail)
		if err != nil {
			fmt.Fprintln(tail, err)
		}
		tail.mu.Lock()
		tail.ended = true
		tail.mu.Unlock()
		done <- err
	}()
	_, plain := os.LookupEnv("NO_COLOR")
	_, err := tea.NewProgram(journalScreen{title: title, tail: tail, report: amethyst.Report{Title: title, Color: !plain}, follow: true}).Run()
	cancel()
	e := <-done
	if err != nil {
		return err
	}
	return e
}
