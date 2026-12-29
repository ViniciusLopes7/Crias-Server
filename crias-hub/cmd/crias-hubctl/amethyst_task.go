package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/amethyst"
)

// The job is owned by the caller. Closing the UI never starts a second copy
// or lets a pending file operation outlive its caller.
type taskResult struct{ err error }
type taskTick time.Time
type taskView struct {
	title                  string
	done                   <-chan taskResult
	started                time.Time
	seconds, width, height int
	color                  bool
}

func waitTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return taskTick(t) })
}
func (t taskView) Init() tea.Cmd { return tea.Batch(waitTick(), func() tea.Msg { return <-t.done }) }
func (t taskView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		t.width, t.height = v.Width, v.Height
	case taskResult:
		return t, tea.Quit
	case taskTick:
		t.seconds = int(time.Time(v).Sub(t.started).Seconds())
		return t, waitTick()
	}
	return t, nil
}
func (t taskView) View() tea.View {
	f := amethyst.Frame{Width: max(0, min(112, t.width-1)), Color: t.color}
	if t.width < 30 || t.height < 6 {
		f.Text("Aguarde…")
	} else {
		f.Title(" ◆ " + t.title)
		f.Box("Em andamento", fmt.Sprintf("Aguarde · %d s", t.seconds))
	}
	return f.View()
}
func withProgress(label string, work func() error) error {
	if !amethystUI() {
		return work()
	}
	done := make(chan taskResult, 1)
	var result error
	finished := make(chan struct{})
	go func() { defer close(finished); result = work(); done <- taskResult{result} }()
	select {
	case <-finished:
		return result
	case <-time.After(300 * time.Millisecond):
		_, plain := os.LookupEnv("NO_COLOR")
		_, _ = tea.NewProgram(taskView{title: label, done: done, started: time.Now(), color: !plain}).Run()
		<-finished
		return result
	}
}

// Drain all child output even after reaching the display limit.
type displayBuffer struct {
	data      bytes.Buffer
	truncated bool
}

func (b *displayBuffer) Len() int      { return b.data.Len() }
func (b *displayBuffer) Bytes() []byte { return b.data.Bytes() }
func (b *displayBuffer) Write(p []byte) (int, error) {
	n := len(p)
	take := min(n, max(0, (1<<20)-b.Len()))
	b.truncated = b.truncated || take < n
	_, _ = b.data.Write(p[:take])
	return n, nil
}
func (b *displayBuffer) String() string {
	if b.truncated {
		return b.data.String() + "\n[Relatório limitado a 1 MiB]"
	}
	return b.data.String()
}
func taskReport(title string, cmd *exec.Cmd, structured bool) error {
	var out, diag displayBuffer
	cmd.Stdout = &out
	cmd.Stderr = &diag
	err := withProgress(title, cmd.Run)
	var body string
	if structured && out.Len() > 0 && !out.truncated {
		var formatted displayBuffer
		if e := renderJSON(&formatted, bytes.NewReader(out.Bytes())); e == nil {
			body = formatted.String()
		}
	}
	if body == "" {
		body = out.String()
	}
	if diag.Len() > 0 {
		body += "\n" + diag.String()
	}
	if err != nil {
		return fmt.Errorf("%s · %w\n%s", title, err, body)
	}
	if strings.TrimSpace(body) == "" {
		body = "Operação concluída."
	}
	return showReport(title, []string{body})
}
func toolOutput(name string, args ...string) error {
	if !amethystUI() {
		return child(name, args...)
	}
	return taskReport("Resultado", exec.Command(name, args...), false)
}
