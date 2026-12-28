package instances

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Do not queue answers across sudo. Its PTY can consume or discard input
// meant for the next wizard prompt. Only accept the expected sequence.
func guidedDialogue(output io.Reader, input io.Writer, mode string) error {
	reader := bufio.NewReader(output)
	step := 0
	for {
		line, err := reader.ReadString('>')
		if len(line) > 0 {
			fmt.Print(line)
		}
		if err == io.EOF && step == 4 {
			return nil
		}
		if err != nil {
			return fmt.Errorf("guided %s stopped at step %d: %w", mode, step, err)
		}
		if !strings.HasSuffix(line, " >") {
			continue
		}
		answer := ""
		switch {
		case step == 0 && strings.Contains(line, "3 Terraria"):
			answer = "3"
		case step == 1 && strings.Contains(line, "Digite detalhes"):
		case step == 2 && strings.Contains(line, "Digite preparar") && (mode == "install" || mode == "skip"):
			if mode == "install" {
				answer = "preparar"
			}
		case step == 2 && mode == "upgrade" && strings.Contains(line, "Digite atualizar"):
			answer = "atualizar"
		case (step == 3 || step == 2 && mode == "repeat") && strings.Contains(line, "[3/5]"):
			// Host-dependent questions can be absent. Exit at the first prompt
			// after the administrative action, including the final game review.
			answer = "q"
			step = 3
		default:
			return fmt.Errorf("unexpected guided prompt in %s at step %d", mode, step)
		}
		if _, err := fmt.Fprintln(input, answer); err != nil {
			return err
		}
		step++
	}
}

func TestArchGuided(t *testing.T) {
	mode := os.Getenv("CRIAS_GUIDED_CASE")
	if mode == "" {
		t.Skip("disposable Arch guest only")
	}
	host, err := os.Hostname()
	if err != nil || host != "crias-ci" || os.Getuid() == 0 || !filepath.IsAbs(os.Getenv("QUICK_ROOT")) {
		t.Fatal("unexpected guest")
	}
	command := `exec /tmp/crias-install -root "$QUICK_ROOT" -guided`
	switch mode {
	case "install":
		command = `exec "$QUICK_ROOT/native/bin/crias-hubctl" welcome -root "$QUICK_ROOT" -guided`
	case "upgrade":
		command = `exec /tmp/crias-install -root "$QUICK_ROOT" -update -guided`
	case "skip", "repeat":
	default:
		t.Fatal("unexpected guided case")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/script", "-qefc", command, "/dev/null")
	// This prompt-by-prompt driver uses line mode, independent of the runner TTY.
	cmd.Env = append(os.Environ(), "TERM=dumb")
	cmd.Stderr = os.Stderr
	in, e := cmd.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	err = guidedDialogue(out, in, mode)
	in.Close()
	if err != nil {
		cancel()
	}
	exit := cmd.Wait()
	fmt.Println()
	if err != nil || exit != nil {
		t.Fatal(mode, err, exit)
	}
}

func TestGuidedDialogue(t *testing.T) {
	for _, tc := range []struct{ mode, prompt, reply string }{
		{"skip", "Digite preparar >", "\n"}, {"install", "Digite preparar >", "preparar\n"}, {"upgrade", "Digite atualizar >", "atualizar\n"}, {"repeat", "", ""},
	} {
		for _, next := range []string{"Digite continuar", "Grupos separados", "CPU temporária", "Digite zram"} {
			log := "3 Terraria >Digite detalhes >" + tc.prompt + "\r\n[3/5] Limpeza\r\n" + next + " >"
			var replies strings.Builder
			if e := guidedDialogue(strings.NewReader(log), &replies, tc.mode); e != nil || replies.String() != "3\n\n"+tc.reply+"q\n" {
				t.Fatal(tc, e, replies.String())
			}
		}
	}
	for _, log := range []string{"3 Terraria >Digite detalhes >Digite preparar >", "3 Terraria >Digite detalhes >Digite atualizar >", "3 Terraria >Digite detalhes >Digite preparar >Digite instalar >"} {
		if guidedDialogue(strings.NewReader(log), io.Discard, "install") == nil {
			t.Fatal("accepted invalid dialogue")
		}
	}
}
