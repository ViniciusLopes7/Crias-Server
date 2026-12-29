package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

var discordName = regexp.MustCompile(`^discord-[0-9]+$`)

func discordPanel(root string, ask func(string) string) error {
	op := pick("Discord local", "Serviços do usuário · uma integração ativa por porta", numbered("Preparar a partir de uma cópia local do repositório", "Consultar estado", "Ativar e iniciar agente e bot", "Parar e desativar", "Painel de aplicativos do Discord", "Revisar autorização de serviço com visudo"), ask)
	if op == "" {
		return nil
	}
	if op == "5" {
		return externalPage("https://discord.com/developers/applications", ask)
	}
	if op == "6" {
		if reviewInput(ask, "O editor do sistema abrirá /etc/sudoers.d/crias-discord. Permita apenas start, stop e restart de /usr/bin/systemctl para a unidade específica. A permissão alcança todos os processos da conta. Não use curingas.", "Digite revisar para abrir o visudo") == "revisar" {
			return child("/usr/bin/sudo", "--", "/usr/bin/visudo", "-f", "/etc/sudoers.d/crias-discord")
		}
		return nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && discordName.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return errors.New("gere a configuração do Discord primeiro")
	}
	id := chooseValue("Configuração privada", names, false, ask)
	if id == "" {
		return nil
	}
	if !discordName.MatchString(id) {
		return errors.New("configuração desconhecida")
	}
	dir := filepath.Join(root, id)
	if os.Geteuid() == 0 {
		return errors.New("use uma conta comum para o Discord")
	}
	if err = safefs.SafeDir(dir, false); err != nil {
		return err
	}
	if op == "1" || op == "3" {
		for _, file := range []string{"agent.yaml", ".env"} {
			st, e := os.Lstat(filepath.Join(dir, file))
			if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || st.Size() == 0 {
				return errors.New("gere novamente a configuração privada do Discord")
			}
		}
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dst := filepath.Join(config, "systemd/user")
	agent, bot, err := discordUnits(dir)
	if err != nil {
		return err
	}
	a, b := "crias-"+id+"-agent.service", "crias-"+id+"-bot.service"
	units := map[string]string{a: agent, b: bot}
	if op == "1" {
		src, e := browse("", "", true, ask)
		if e != nil || src == "" {
			return e
		}
		if reviewInput(ask, "Origem · "+src+"\nDestino · "+dir+"\nApenas código de confiança. Executa Make e instala dependências da internet como seu usuário. Requer Go, Make, protoc e Python 3.12+. A ativação é separada.", "Digite instalar") != "instalar" {
			return nil
		}
		if err = safefs.SafeDir(dst, true); err != nil {
			return err
		}
		if err = withProgress("Preparando agente e bot", func() error { return buildDiscord(src, dir) }); err != nil {
			return err
		}
		for name, body := range units {
			path := filepath.Join(dst, name)
			if _, e := os.Lstat(path); os.IsNotExist(e) {
				if err = publishDefinition(path, body); err != nil {
					return err
				}
			}
		}
	}
	for name, body := range units {
		if err = checkDefinition(dst, filepath.Join(dst, name), body); err != nil {
			return err
		}
	}
	switch op {
	case "1":
		return toolOutput(systemctl, "--user", "daemon-reload")
	case "2":
		return toolOutput(systemctl, "--user", "show", "-p", "Id,UnitFileState,ActiveState,SubState,Result", a, b)
	case "3", "4":
		action, word, detail := "enable", "ativar", "O bot vai conectar ao Discord e poderá enviar mensagens. Inicia com a sessão do usuário."
		if op == "4" {
			action, word, detail = "disable", "parar", "Interrompe agente e bot e preserva as configurações."
		}
		if reviewInput(ask, dir+"\n"+detail, "Digite "+word) == word {
			return toolOutput(systemctl, "--user", action, "--now", a, b)
		}
	}
	return nil
}

func discordUnits(dir string) (string, string, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || !regexp.MustCompile(`^/[a-zA-Z0-9/_.-]+$`).MatchString(dir) || !discordName.MatchString(filepath.Base(dir)) {
		return "", "", errors.New("use caminho absoluto simples para a integração")
	}
	base := dir + "/runtime"
	const tail = "\nRestart=on-failure\nRestartSec=10\nUMask=0077\n\n[Install]\nWantedBy=default.target\n"
	agent := "[Unit]\nDescription=Crias Discord agent\n[Service]\nExecStart=" + base + "/discord-agent/build/crias-agent-linux-amd64 -config " + dir + "/agent.yaml" + tail
	bot := "[Unit]\nDescription=Crias Discord bot\nAfter=crias-" + filepath.Base(dir) + "-agent.service\n[Service]\nEnvironmentFile=" + dir + "/.env\nWorkingDirectory=" + base + "/discord-bot/src\nExecStart=" + base + "/venv/bin/python -m crias_bot" + tail
	return agent, bot, nil
}

// Never relocate the venv after creation. Remove only a fresh, incomplete build.
func buildDiscord(src, dir string) (err error) {
	base := filepath.Join(dir, "runtime")
	if err = os.Mkdir(base, 0700); err != nil {
		if os.IsExist(err) {
			return checkDefinition(dir, filepath.Join(base, ".ready"), "1\n")
		}
		return err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(base)
		}
	}()
	for _, name := range []string{"discord-agent", "discord-bot"} {
		path := filepath.Join(src, name)
		if rel, e := filepath.Rel(path, dir); e != nil || filepath.IsLocal(rel) {
			return errors.New("escolha a raiz de outra cópia do Crias-Server")
		}
		if real, e := filepath.EvalSymlinks(path); e != nil || real != path {
			return errors.New("escolha uma cópia local com discord-agent e discord-bot sem links")
		}
		if err = filepath.WalkDir(path, func(_ string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() && !d.Type().IsRegular() {
				return errors.New("use uma cópia limpa do repositório, sem links nem arquivos especiais")
			}
			return nil
		}); err != nil {
			return err
		}
		if err = os.CopyFS(filepath.Join(base, name), os.DirFS(path)); err != nil {
			return err
		}
	}
	plugins := filepath.Join(base, "bin")
	if err = os.Mkdir(plugins, 0700); err != nil {
		return err
	}
	run := func(cwd, name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.Dir = cwd
		cmd.Env = append(os.Environ(), "GOBIN="+plugins, "PATH="+plugins+":"+os.Getenv("PATH"))
		var diag displayBuffer
		cmd.Stderr = &diag
		if e := cmd.Run(); e != nil {
			return fmt.Errorf("%s · %w\n%s", filepath.Base(name), e, diag.String())
		}
		return nil
	}
	agent := base + "/discord-agent"
	for _, target := range []string{"install-deps", "proto", "build"} {
		if err = run(agent, "make", target); err != nil {
			return err
		}
	}
	py := "python3"
	if _, e := exec.LookPath("python3.12"); e == nil {
		py = "python3.12"
	}
	if err = run(base, py, "-m", "venv", "venv"); err != nil {
		return err
	}
	py = base + "/venv/bin/python"
	if err = run(base, py, "-m", "pip", "install", "-r", "discord-bot/requirements.txt"); err != nil {
		return err
	}
	gen := base + "/discord-bot/src/crias_bot/grpc_gen"
	if err = os.MkdirAll(gen, 0700); err != nil {
		return err
	}
	if err = run(agent, py, "-m", "grpc_tools.protoc", "-Iproto", "--python_out="+gen, "--grpc_python_out="+gen, "proto/crias.proto"); err != nil {
		return err
	}
	path := gen + "/crias_pb2_grpc.py"
	raw, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(raw), "import crias_pb2 as", "from . import crias_pb2 as", 1)), 0600); err != nil {
		return err
	}
	if err = os.WriteFile(gen+"/__init__.py", nil, 0600); err != nil {
		return err
	}
	if err = run(base+"/discord-bot/src", py, "-c", "from crias_bot.grpc_gen import crias_pb2_grpc; import crias_bot.__main__"); err != nil {
		return err
	}
	return publishDefinition(base+"/.ready", "1\n")
}
