package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Preserve the machine-readable CLI. Only panel actions with a known output
// contract go through the report renderer. Interactive children keep their TTY.
func panelRun(root string, args []string) error {
	switch args[0] {
	case "hardware", "optimize", "java", "search", "releases", "fetch":
		return reportChild(filepath.Join(root, "native/bin", controller), true, append([]string{"hub"}, args...)...)
	}
	return dispatch(root, args, true)
}

func reportChild(path string, structured bool, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.Stderr = os.Stderr
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	// Stop progress as soon as data arrives, before printing any result.
	reader := bufio.NewReader(pipe)
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		start := time.Now()
		for {
			select {
			case <-done:
				return
			case now := <-ticker.C:
				fmt.Fprintf(os.Stderr, "\rEm andamento  •  %ds", int(now.Sub(start).Seconds()))
			}
		}
	}()
	_, first := reader.Peek(1)
	close(done)
	<-stopped
	if interactiveMenu() {
		fmt.Fprint(os.Stderr, "\r\x1b[2K")
	}
	if first == nil {
		if structured {
			err = renderJSON(os.Stdout, reader)
		} else {
			_, err = io.Copy(os.Stdout, reader)
		}
	} else if first != io.EOF {
		err = first
	}
	if err != nil {
		_, _ = io.Copy(io.Discard, reader)
	}
	return errors.Join(err, cmd.Wait())
}

var reportLabels = map[string]string{
	"MemoryMiB": "Memória total (MiB)", "AvailableMiB": "Disponível agora (MiB)", "GameBudgetMiB": "Orçamento de jogos (MiB)",
	"CPUPercent": "CPU disponível (%)", "Tier": "Perfil", "MinecraftPlayers": "Jogadores Minecraft", "ViewDistance": "Visão (chunks)",
	"SimulationDistance": "Simulação (chunks)", "TerrariaPlayers": "Jogadores Terraria", "TerrariaNPCStream": "Terraria NPC stream",
	"Recommended": "Java recomendado", "Available": "Versões disponíveis", "DefaultPath": "Executável padrão", "DefaultMajor": "Versão padrão",
	"Suggested": "Sugestão", "Major": "Versão", "Path": "Caminho", "Selector": "Seletor", "Name": "Nome", "World": "Mundo",
	"Game": "Porta do jogo", "Voice": "Porta de voz", "Heap": "Heap (MiB)", "Limit": "Limite (MiB)", "CPU": "CPU (%)",
	"current": "Geração atual", "history": "Histórico", "backups": "Backups", "backupOrder": "Ordem dos backups", "backupPacks": "Pacotes dos backups",
	"server": "Servidor", "pack": "Modpack", "copies": "Cópias", "kind": "Tipo", "currentBytes": "Geração atual (bytes)",
	"historyBytes": "Histórico (bytes)", "backupBytes": "Backups (bytes)", "bytes": "Bytes", "name": "Nome", "path": "Caminho",
	"title": "Título", "description": "Descrição", "version": "Versão", "Active": "Ativo", "Loaded": "Carregado", "State": "Estado",
	"Unit": "Unidade", "Changes": "Alterações", "Applied": "Aplicado", "Confirm": "Código de confirmação", "confirm": "Código de confirmação",
	"Before": "Antes", "After": "Depois", "Value": "Valor", "Packages": "Pacotes", "Processes": "Processos", "Archive": "Arquivo",
	"Size": "Tamanho", "Dir": "Diretório", "File": "Arquivo", "Port": "Porta", "OK": "Verificado", "Message": "Mensagem", "Issue": "Problema",
}

// Decode incrementally so large inventories never need a second object tree.
// UseNumber preserves exact counters and identifiers.
func renderJSON(w io.Writer, src io.Reader) error {
	d := json.NewDecoder(src)
	d.UseNumber()
	out := bufio.NewWriter(w)
	var value func(string, int) error
	value = func(label string, level int) error {
		if level > 64 {
			return errors.New("relatório excede a profundidade permitida")
		}
		token, e := d.Token()
		if e != nil {
			return e
		}
		indent := strings.Repeat("  ", min(level, 6))
		if translated, ok := reportLabels[label]; ok {
			label = translated
		}
		label = cleanText(label)
		if delim, ok := token.(json.Delim); ok {
			if !d.More() {
				if label == "" {
					label = "Resultado"
				}
				fmt.Fprintln(out, indent+label+"  ·  nenhum item")
			} else if label != "" {
				fmt.Fprintln(out, indent+label)
			}
			childLevel := level + 1
			if level == 0 && label == "" {
				childLevel = 0
			}
			for i := 1; d.More(); i++ {
				key := fmt.Sprintf("• %d", i)
				if delim == '{' {
					k, err := d.Token()
					if err != nil {
						return err
					}
					key = k.(string)
				}
				if err := value(key, childLevel); err != nil {
					return err
				}
			}
			_, e = d.Token()
			return e
		}
		if label == "Problema" && token == "" {
			fmt.Fprintln(out, indent+"Estado  ·  OK")
			return nil
		}
		text := fmt.Sprint(token)
		switch token {
		case nil, "":
			text = "—"
		case true:
			text = "sim"
		case false:
			text = "não"
		}
		fmt.Fprintln(out, indent+label+"  ·  "+cleanText(text))
		return nil
	}
	if err := value("", 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("dados extras no relatório")
	}
	return out.Flush()
}
