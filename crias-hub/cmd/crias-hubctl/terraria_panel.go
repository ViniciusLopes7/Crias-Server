package main

import (
	"archive/zip"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/gameadmin"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/instances"
	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
	"golang.org/x/sys/unix"
)

func terrariaMenu(root string, h instances.ResourceReport, ask func(string) string) (string, bool, error) {
	dir := filepath.Join(root, "terraria")
	tml := filepath.Join(root, "tmodloader")
	choices := numbered("Terraria oficial", "tModLoader • instalar ZIP ou abrir", "Abrir outra instalação", "Controlar terraria.service", "Preparar dependências do tModLoader")
	choice := pick("Terraria", "Escolha a instalação", choices, ask)
	switch choice {
	case "1":
	case "2":
		dir = tml
		if _, err := os.Lstat(dir); os.IsNotExist(err) {
			file, err := browse("", ".zip", false, ask)
			if err != nil || file == "" {
				return "", false, err
			}
			hash, err := controllerDigest(file)
			if err != nil {
				return "", false, err
			}
			if reviewInput(ask, fmt.Sprintf("Distribuição tModLoader %q\nSHA-256 %s\nDestino %q • requer .NET compatível. Use um pacote oficial de confiança.\n", file, hash, dir), "Digite instalar para extrair em pasta nova") != "instalar" {
				return "", false, nil
			}
			if err = installTML(file, dir, hash, h.Hardware); err != nil {
				return "", false, err
			}
		}
	case "3":
		var err error
		dir, err = browse("", "", true, ask)
		if err != nil || dir == "" {
			return "", false, err
		}
	case "5":
		args := []string{"-game", "terraria", "-tmodloader"}
		plan, err := dependencies(args)
		if err != nil {
			return "", false, err
		}
		if reviewInput(ask, fmt.Sprintln("Pacotes do Arch", strings.Join(plan.Packages, ", ")), "Digite instalar para conferir e instalar os pacotes ausentes com sudo") != "instalar" {
			return "", false, nil
		}
		return "", false, administrative(os.Stdin, append([]string{"host-install", "-apply"}, args...)...)
	case "4":
		op := pick("Terraria • systemd", "Unidade existente em /opt/terraria-server", numbered("Estado", "Iniciar", "Parar", "Reiniciar", "Logs recentes"), ask)
		if op == "1" {
			return "", false, reportChild("/proc/self/exe", true, "service-status", "terraria")
		}
		if op == "5" {
			return "", false, reportChild("/proc/self/exe", false, "logs", "terraria", "recent")
		}
		action := map[string]string{"2": "start", "3": "stop", "4": "restart"}[op]
		if action == "" {
			return "", false, nil
		}
		args := []string{"game-service", "-game", "terraria", "-action", action, "-confirm", "terraria.service"}
		if action != "stop" {
			memory := ask("MemoryMax previsto em MiB")
			if memory == "" {
				return "", false, nil
			}
			args = append(args, "-memory", memory)
		}
		if reviewInput(ask, "Terraria · "+action, "Digite confirmar para controlar terraria.service com sudo") != "confirmar" {
			return "", false, nil
		}
		return "", false, administrative(nil, args...)
	default:
		return "", false, nil
	}
	if _, err := os.Lstat(dir); err == nil {
		if err = safefs.SafeDir(dir, false); err != nil {
			return "", false, err
		}
		return "", false, panel([]string{"-game", "terraria", "-dir", dir})
	} else if !os.IsNotExist(err) {
		return "", false, err
	}
	return dir, true, nil
}

func installTML(file, dir, hash string, h instances.Hardware) error {
	if err := safefs.SafeDir(filepath.Dir(dir), false); err != nil {
		return err
	}
	raw, err := os.Open(file)
	if err != nil {
		return err
	}
	defer raw.Close()
	st, err := raw.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<30 {
		return errors.New("ZIP inválido ou maior que 1 GiB")
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".tml-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	path := filepath.Join(tmp, "source.zip")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(raw, (1<<30)+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if got, err := controllerDigest(path); err != nil || got != hash {
		return errors.New("pacote alterado")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	if len(z.File) > 40000 {
		return errors.New("ZIP com arquivos em excesso")
	}
	stage := filepath.Join(tmp, "game")
	for _, d := range []string{"server", "Worlds", "Mods", "config"} {
		if err = os.MkdirAll(filepath.Join(stage, d), 0700); err != nil {
			return err
		}
	}
	remaining := uint64(3 << 30)
	for _, entry := range z.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:") || entry.UncompressedSize64 > remaining {
			return errors.New("entrada inválida ou limite de 3 GiB excedido")
		}
		if entry.Mode().IsDir() {
			continue
		}
		if !entry.Mode().IsRegular() {
			return errors.New("link ou arquivo especial")
		}
		remaining -= entry.UncompressedSize64
		dest := filepath.Join(stage, "server", name)
		if err = os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0600)
		if name == "dotnet/dotnet" {
			mode = 0700
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		in, err := entry.Open()
		if err != nil {
			out.Close()
			return err
		}
		_, err = io.Copy(out, in)
		if err = errors.Join(err, in.Close(), out.Close()); err != nil {
			return err
		}
	}
	if info, err := os.Stat(filepath.Join(stage, "server/tModLoader.dll")); err != nil || info.Size() == 0 || !info.Mode().IsRegular() {
		return errors.New("o ZIP deve conter tModLoader.dll na raiz")
	}
	worlds := filepath.Join(dir, "Worlds")
	cfg := fmt.Sprintf("worldpath=%s\nworld=%s/world.wld\nworldname=world\nautocreate=1\nport=7777\nmaxplayers=%d\nnpcstream=%d\nsecure=1\nupnp=0\npassword=%s\n", worlds, worlds, h.TerrariaPlayers, h.TerrariaNPCStream, rand.Text())
	if err = os.WriteFile(filepath.Join(stage, "config/serverconfig.txt"), []byte(cfg), 0600); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(stage, "runtime.env"), []byte("TERRARIA_USE_TMODLOADER=true\n"), 0600); err != nil {
		return err
	}
	return unix.Renameat2(unix.AT_FDCWD, stage, unix.AT_FDCWD, dir, unix.RENAME_NOREPLACE)
}

func terrariaSession(dir string, ask func(string) string) error {
	for {
		l, err := gameadmin.TerrariaLaunch(dir, os.DirFS("/proc"))
		if err != nil {
			return err
		}
		if reviewInput(ask, fmt.Sprintf("Jogo %s • TCP %d • %q\n", l.Mode, l.Port, l.Args[0]), "Digite iniciar para executar o jogo e os mods desta pasta") != "iniciar" {
			return nil
		}
		log, err := os.OpenFile(filepath.Join(dir, "hub-console.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
		if err != nil {
			return err
		}
		cmd := exec.Command(l.Args[0], l.Args[1:]...)
		cmd.Dir = l.Directory
		cmd.Stdout = log
		cmd.Stderr = log
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
		in, err := cmd.StdinPipe()
		if err == nil {
			err = cmd.Start()
		}
		log.Close()
		if err != nil {
			return err
		}
		done := make(chan error, 1)
		finished := make(chan struct{})
		go func() { done <- cmd.Wait(); close(finished) }()
		restart := false
		running := true
		for running {
			select {
			case err = <-done:
				in.Close()
				showConsole(dir)
				return err
			default:
			}
			op := serverSessionChoice(l.Mode, cmd.Process.Pid, l.Port, finished, ask)
			if op == "ended" {
				in.Close()
				showConsole(dir)
				return <-done
			}
			var line string
			switch op {
			case "1":
				showConsole(dir)
				ask("Enter para voltar")
				continue
			case "2":
				line = "playing"
			case "3":
				line = "save"
			case "4":
				msg := ask("Mensagem")
				if msg == "" {
					continue
				}
				line = "say " + msg
			case "5":
				line = ask("Comando do servidor")
				if line == "" {
					continue
				}
			case "", "q", "6", "7":
				line = "exit"
				restart = op == "7"
				running = false
			default:
				continue
			}
			if _, err = fmt.Fprintln(in, line); err != nil {
				running = false
				restart = false
			}
			if running {
				time.Sleep(300 * time.Millisecond)
				showConsole(dir)
				ask("Enter para voltar")
			}
		}
		in.Close()
		fmt.Println("Aguardando o encerramento do jogo…")
		err = <-done
		if err != nil {
			showConsole(dir)
			return err
		}
		if !restart {
			if amethystUI() {
				return present("Terraria", "Sessão encerrada · Enter para voltar")
			}
			return nil
		}
	}
}

func showConsole(dir string) {
	f, err := os.OpenFile(filepath.Join(dir, "hub-console.log"), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return
	}
	b := make([]byte, 8192)
	n, _ := f.ReadAt(b, max(0, st.Size()-8192))
	lines := strings.Split(string(b[:n]), "\n")
	if amethystUI() {
		_ = showReport("Console · Enter para voltar", lines[max(0, len(lines)-20):])
		return
	}
	for _, l := range lines[max(0, len(lines)-20):] {
		fmt.Println(cleanText(l))
	}
}

func replaceLocal(path string, body []byte) error {
	dir := filepath.Dir(path)
	if err := safefs.SafeDir(dir, false); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".hub-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(body)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	return safefs.SyncDir(dir)
}

var modName = regexp.MustCompile(`^[A-Za-z0-9_]{1,100}$`)

func modMenu(dir string, ask func(string) string) error {
	mods := filepath.Join(dir, "Mods")
	if err := terrariaStopped(dir); err != nil {
		return err
	}
	if err := safefs.SafeDir(mods, false); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "server/tModLoader.dll")); err != nil {
		return errors.New("esta instalação não possui tModLoader")
	}
	path := filepath.Join(mods, "enabled.json")
	var active []string
	raw, err := safefs.Local(path, 1<<20)
	if err == nil {
		if json.Unmarshal(raw, &active) != nil {
			return errors.New("enabled.json inválido")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	entries, err := os.ReadDir(mods)
	if err != nil {
		return err
	}
	items := []option{{"+", "Adicionar arquivo .tmod", "Copiar sem substituir arquivos existentes"}}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".tmod")
		if !ok || !modName.MatchString(id) || !e.Type().IsRegular() {
			continue
		}
		state := "Ativar"
		if slices.Contains(active, id) {
			state = "Desativar"
		}
		items = append(items, option{id, state + "  " + id, "Use o nome interno do mod como nome do arquivo"})
	}
	op := pick("Mods locais", "Mudanças para a próxima partida", items, ask)
	if op == "" {
		return nil
	}
	if op == "+" {
		src, err := browse("", ".tmod", false, ask)
		if err != nil || src == "" {
			return err
		}
		id := ask("Nome interno do mod, sem extensão")
		if !modName.MatchString(id) {
			return errors.New("nome inválido")
		}
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		defer in.Close()
		tmp, err := os.CreateTemp(mods, ".new-")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		n, err := io.Copy(tmp, io.LimitReader(in, (1<<30)+1))
		if err = errors.Join(err, tmp.Close()); err != nil {
			return err
		}
		if n == 0 || n > 1<<30 {
			return errors.New("mod vazio ou maior que 1 GiB")
		}
		if reviewInput(ask, src+" → "+id+".tmod", "Digite copiar para adicionar o mod de confiança") != "copiar" {
			return nil
		}
		return os.Link(tmp.Name(), filepath.Join(mods, id+".tmod"))
	}
	if !modName.MatchString(op) || !slices.ContainsFunc(items, func(o option) bool { return o.key == op }) {
		return errors.New("selecione um mod instalado")
	}
	if slices.Contains(active, op) {
		active = slices.DeleteFunc(active, func(v string) bool { return v == op })
	} else {
		active = append(active, op)
	}
	if reviewInput(ask, "Mod · "+op+"\nAtivos após salvar · "+strings.Join(active, ", "), "Com o jogo parado, digite aplicar para alterar enabled.json") != "aplicar" {
		return nil
	}
	data, err := json.MarshalIndent(active, "", "  ")
	if err != nil {
		return err
	}
	return replaceLocal(path, data)
}

func restoreTT(dir string, ask func(string) string) error {
	src, err := browse("", ".zip", false, ask)
	if err != nil || src == "" {
		return err
	}
	mode := chooseValue("Modo do backup", []string{"vanilla", "tml"}, false, ask)
	if mode == "" {
		return nil
	}
	hash, err := controllerDigest(src)
	if err != nil {
		return err
	}
	dest := dir + "-restaurado-" + strconv.FormatInt(time.Now().Unix(), 10)
	args := []string{"-file", src, "-sha256", hash, "-mode", mode, "-output", dest}
	if err = reportChild("/proc/self/exe", true, append([]string{"terraria-restore"}, args...)...); err != nil {
		return err
	}
	if reviewInput(ask, fmt.Sprintln(src, "→", dest, "SHA-256", hash), "Digite restaurar para extrair em uma pasta nova") != "restaurar" {
		return nil
	}
	return reportChild("/proc/self/exe", true, append([]string{"terraria-restore"}, append(args, "-apply")...)...)
}

func terrariaStopped(dir string) error {
	port, err := gameadmin.Port(dir, "terraria")
	if err != nil {
		return err
	}
	if busy, err := gameadmin.Listening(os.DirFS("/proc"), port); err != nil || busy {
		return errors.New("pare o servidor e confira a porta antes de alterar")
	}
	return nil
}

func worldMenu(dir string, ask func(string) string) error {
	if err := safefs.SafeDir(dir, false); err != nil {
		return err
	}
	cfg := filepath.Join(dir, "config/serverconfig.txt")
	if err := safefs.SafeDir(filepath.Dir(cfg), false); err != nil {
		return err
	}
	raw, err := safefs.Local(cfg, 1<<20)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	fields := map[string]int{}
	for i, l := range lines {
		k, _, ok := strings.Cut(l, "=")
		k = strings.TrimSpace(k)
		if !ok || k != "world" && k != "worldpath" && k != "worldname" && k != "password" {
			continue
		}
		if _, found := fields[k]; found {
			return fmt.Errorf("campo duplicado %s", k)
		}
		fields[k] = i
	}
	val := func(key string) string {
		if i, ok := fields[key]; ok {
			_, v, _ := strings.Cut(lines[i], "=")
			return strings.TrimSpace(v)
		}
		return ""
	}
	set := func(key, v string) {
		l := key + "=" + v
		if i, ok := fields[key]; ok {
			lines[i] = l
		} else {
			lines = append(lines, l)
		}
	}
	op := pick("Mundo e senha", filepath.Base(val("world")), numbered("Escolher mundo existente", "Criar mundo na próxima partida", "Mostrar senha neste terminal", "Gerar nova senha"), ask)
	if op == "3" {
		if ask("Digite mostrar em um terminal privado") == "mostrar" {
			return present("Terraria · terminal privado", fmt.Sprintf("Senha %q", val("password")))
		}
		return nil
	}
	if op == "" {
		return nil
	}
	if err = terrariaStopped(dir); err != nil {
		return err
	}
	if op == "4" {
		set("password", rand.Text())
	} else {
		worlds := val("worldpath")
		if worlds != filepath.Join(dir, "Worlds") && worlds != filepath.Join(dir, "worlds") {
			return errors.New("confira worldpath")
		}
		if err = safefs.SafeDir(worlds, false); err != nil {
			return err
		}
		var name string
		switch op {
		case "1":
			entries, err := os.ReadDir(worlds)
			if err != nil {
				return err
			}
			var names []string
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".wld") && e.Type().IsRegular() && cleanText(e.Name()) == e.Name() {
					names = append(names, e.Name())
				}
			}
			if len(names) == 0 {
				return errors.New("nenhum .wld encontrado")
			}
			file := chooseValue("Mundos", names, false, ask)
			if file == "" {
				return nil
			}
			if !slices.Contains(names, file) {
				return errors.New("mundo inválido")
			}
			name = strings.TrimSuffix(file, ".wld")
		case "2":
			name = ask("Nome simples do mundo, sem extensão")
			if !modName.MatchString(name) {
				return errors.New("use letras, números e sublinhado")
			}
			for _, ext := range []string{".wld", ".twld"} {
				if _, err = os.Lstat(filepath.Join(worlds, name+ext)); !os.IsNotExist(err) {
					return errors.New("nome ocupado")
				}
			}
		default:
			return nil
		}
		set("world", filepath.Join(worlds, name+".wld"))
		set("worldname", name)
	}
	if reviewInput(ask, "Terraria · "+dir+"\n"+map[string]string{"1": "Usar mundo " + val("world"), "2": "Criar mundo " + val("world"), "4": "Substituir a senha atual"}[op], "Digite aplicar para alterar a configuração") != "aplicar" {
		return nil
	}
	now, err := safefs.Local(cfg, 1<<20)
	if err != nil || string(now) != string(raw) {
		return errors.New("configuração alterada")
	}
	return replaceLocal(cfg, []byte(strings.Join(lines, "\n")))
}
