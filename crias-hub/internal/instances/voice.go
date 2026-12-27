package instances

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

const voiceConfig = "config/voicechat/voicechat-server.properties"

// Only Simple Voice Chat uses this path. Do not create files for unrelated mods.
func hasVoice(dir string) (bool, error) {
	path := filepath.Join(dir, "mods")
	if _, err := canonical(path); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	list, err := os.ReadDir(path)
	if err != nil {
		return false, err
	}
	for _, item := range list {
		n := strings.ToLower(item.Name())
		if item.Type().IsRegular() && (strings.HasPrefix(n, "voicechat-forge-") || strings.HasPrefix(n, "voicechat-neoforge-") || strings.HasPrefix(n, "voicechat-fabric-") || strings.HasPrefix(n, "voicechat-quilt-")) && strings.HasSuffix(n, ".jar") {
			return true, nil
		}
	}
	return false, nil
}

// Only rewrite the managed port in a private, unpublished candidate.
func voicePort(dir string, s Server, stage bool) (bool, error) {
	ok, err := hasVoice(dir)
	if !ok || err != nil {
		return ok, err
	}
	name := filepath.Join(dir, voiceConfig)
	parent := filepath.Dir(name)
	if stage {
		for _, p := range []string{filepath.Join(dir, "config"), parent} {
			if e := os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
				return true, e
			}
			if _, e := canonical(p); e != nil {
				return true, e
			}
		}
	}
	var text string
	if _, err = canonical(name); err == nil {
		b, e := safefs.Local(name, 1<<20)
		if e != nil {
			return true, e
		}
		text = strings.ReplaceAll(string(b), "\r\n", "\n")
	} else if !os.IsNotExist(err) {
		return true, err
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	found := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "!") {
			continue
		}
		key := propKey(line)
		if strings.Contains(key, "\\") || strings.HasSuffix(line, "\\") || strings.ContainsRune(line, '\r') {
			return true, errors.New("Voice Chat: configuração ambígua")
		}
		if key != "port" {
			continue
		}
		if found >= 0 || !strings.HasPrefix(trimmed, "port=") {
			return true, errors.New("Voice Chat: porta duplicada ou ambígua")
		}
		found = i
	}
	want := "port=" + strconv.Itoa(s.Voice)
	if found >= 0 && strings.TrimSpace(lines[found]) == want {
		return true, nil
	}
	if !stage {
		if found < 0 && s.Voice == 24454 {
			return true, nil
		}
		return true, fmt.Errorf("Voice Chat: defina %s em %s antes de iniciar", want, voiceConfig)
	}
	if found >= 0 {
		lines[found] = want
	} else {
		lines = append([]string{want}, lines...)
	}
	if err = os.Remove(name); err != nil && !os.IsNotExist(err) {
		return true, err
	}
	return true, os.WriteFile(name, []byte(strings.Join(lines, "\n")+"\n"), 0600)
}

func probeVoice(port int) error {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{Port: port})
	if err != nil {
		return fmt.Errorf("Voice Chat: UDP %d indisponível: %w", port, err)
	}
	return c.Close()
}

// CheckVoice checks the deployed instance without changing its configuration.
func CheckVoice(dir string, s Server) error {
	active, err := voicePort(dir, s, false)
	if err != nil || !active {
		return err
	}
	return probeVoice(s.Voice)
}
