package instances

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var gameKeys = [4]string{"max-players", "view-distance", "simulation-distance", "difficulty"}

type GameSettings struct {
	Values     [4]string
	generation string
	digest     [32]byte
}

func ValidateGame(v [4]string) error {
	for i := 0; i < 3; i++ {
		n, e := strconv.Atoi(v[i])
		if e != nil || strconv.Itoa(n) != v[i] || i == 0 && (n < 1 || n > 1000) || i > 0 && (n < 3 || n > 32) {
			return fmt.Errorf("valor inválido para %s", gameKeys[i])
		}
	}
	switch v[3] {
	case "peaceful", "easy", "normal", "hard":
		return nil
	}
	return errors.New("use peaceful, easy, normal ou hard")
}

func (s *Store) gameFile(id string) (string, []byte, error) {
	dir, err := s.Path(id)
	if err != nil {
		return "", nil, err
	}
	path, err := canonical(filepath.Join(dir, "server.properties"))
	if err != nil {
		return "", nil, err
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return "", nil, errors.New("server.properties inválido ou acima de 1 MiB")
	}
	data, err := os.ReadFile(path)
	return path, data, err
}

func (s *Store) Game(id string) (GameSettings, error) {
	var g GameSettings
	_, data, err := s.gameFile(id)
	if err != nil {
		return g, err
	}
	g.generation = s.Entries[id].Current
	g.digest = sha256.Sum256(data)
	// Minecraft uses easy when the property is absent. An explicit empty value stays invalid.
	g.Values[3] = "easy"
	seen := [4]bool{}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if strings.Contains(text, "\r") {
		return g, errors.New("quebra de linha ambígua")
	}
	for _, line := range strings.Split(text, "\n") {
		key := propKey(line)
		if strings.Contains(key, "\\") || strings.HasSuffix(line, "\\") {
			return g, errors.New("propriedade ambígua")
		}
		for i, k := range gameKeys {
			if k != key {
				continue
			}
			if seen[i] || !strings.HasPrefix(line, k+"=") {
				return g, fmt.Errorf("confira %s", k)
			}
			seen[i] = true
			g.Values[i] = strings.TrimPrefix(line, k+"=")
		}
	}
	return g, nil
}

func (s *Store) SaveGame(ctx context.Context, id string, old GameSettings, values [4]string) (string, error) {
	if err := ValidateGame(values); err != nil {
		return "", err
	}
	current, err := s.Game(id)
	if err != nil {
		return "", err
	}
	if current != old || old.Values == values {
		return "", errors.New("arquivo alterado ou sem mudanças")
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	token, err := s.Snapshot("backup", id, "", "", nil)
	if err != nil {
		return "", err
	}
	file, data, err := s.gameFile(id)
	if err != nil {
		return "", err
	}
	if sha256.Sum256(data) != old.digest {
		return "", errors.New("arquivo mudou durante backup")
	}
	text := string(data)
	sep := "\n"
	if strings.Contains(text, "\r\n") {
		sep = "\r\n"
	}
	lines := strings.SplitAfter(text, "\n")
	for i, k := range gameKeys {
		if old.Values[i] == values[i] {
			continue
		}
		replacement := k + "=" + values[i]
		found := false
		for j, line := range lines {
			if strings.HasPrefix(line, k+"=") {
				lines[j] = replacement + line[len(strings.TrimRight(line, "\r\n")):]
				found = true
				break
			}
		}
		if !found {
			if !strings.HasSuffix(lines[len(lines)-1], "\n") && lines[len(lines)-1] != "" {
				lines = append(lines, sep)
			}
			lines = append(lines, replacement+sep)
		}
	}
	dir := filepath.Dir(file)
	tmp, err := os.CreateTemp(dir, ".game-")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(strings.Join(lines, ""))
	if err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = os.Rename(tmp.Name(), file); err != nil {
		return "", err
	}
	return token, syncDir(dir)
}
