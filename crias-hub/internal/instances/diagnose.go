package instances

import (
	"fmt"
)

type Check struct{ Name, Issue string }

func (s *Store) Diagnose(id string) ([]Check, error) {
	dir, err := s.Path(id)
	if err != nil {
		return nil, err
	}
	spec := s.Entries[id].Server
	var checks []Check
	add := func(name string, e error) {
		c := Check{Name: name}
		if e != nil {
			c.Issue = e.Error()
		}
		checks = append(checks, c)
	}
	binary, err := spec.localJava()
	label := spec.JavaLabel()
	if spec.JavaMajor == 0 {
		label = "do PATH"
		if err == nil {
			var major int
			major, err = JavaVersion(binary)
			if err == nil {
				label = fmt.Sprintf("%d (PATH)", major)
			}
		}
	}
	add("Java "+label, err)
	_, err = s.Entries[id].localArgs(dir)
	add("Inicialização Java", err)
	if active, e := voicePort(dir, spec, false); active || e != nil {
		if e == nil {
			e = probeVoice(spec.Voice)
		}
		add(fmt.Sprintf("Voice Chat UDP %d", spec.Voice), e)
	}
	add("EULA", checkEULA(dir))
	add("Perfil e rede", properties(dir, spec, true))
	g, err := s.Game(id)
	if err == nil {
		err = ValidateGame(g.Values)
	}
	add("Opções do jogo", err)
	add(fmt.Sprintf("Porta TCP local %d", spec.Game), ProbeGame(spec.Game))
	var space error
	if s.Fleet(0).Budget.FreeDisk < 1024 {
		space = fmt.Errorf("menos de 1 GiB livre")
	}
	add("Espaço local", space)
	host, err := Resources()
	if err == nil {
		err = host.CheckStart(spec.Limit, spec.CPU)
	}
	add("RAM e CPU para iniciar agora", err)
	return checks, nil
}
