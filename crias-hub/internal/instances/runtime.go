package instances

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// JavaPath is deterministic across machines. A provisioned unit must not
// change merely because the local selection of installed JDKs changed.
func (s Server) JavaPath() (string, error) {
	if s.JavaMajor == 0 && s.JavaLayout == "" {
		return "/usr/bin/java", nil
	}
	switch s.JavaMajor {
	case 8, 16, 17, 21, 25:
	default:
		return "", errors.New("Java inválido: use 0, 8, 16, 17, 21 ou 25")
	}
	suffix := ""
	switch s.JavaLayout {
	case "":
	case "debian-amd64":
		suffix = "-amd64"
	default:
		return "", errors.New("layout Java inválido")
	}
	return fmt.Sprintf("/usr/lib/jvm/java-%d-openjdk%s/bin/java", s.JavaMajor, suffix), nil
}

func (s Server) JavaLabel() string {
	if s.JavaMajor == 0 {
		return "0"
	}
	v := strconv.Itoa(s.JavaMajor)
	if s.JavaLayout == "debian-amd64" {
		v += "-deb"
	}
	return v
}

func (s Server) localJava() (string, error) {
	path, err := s.JavaPath()
	if err != nil {
		return "", err
	}
	if s.JavaMajor == 0 {
		return exec.LookPath("java")
	}
	return verifyJava(path, s.JavaMajor)
}

func verifyJava(path string, want int) (string, error) {
	n, err := JavaVersion(path)
	if err != nil {
		return "", fmt.Errorf("Java %d indisponível: %w", want, err)
	}
	if n != want {
		return "", fmt.Errorf("Java %d exigido, encontrado %d", want, n)
	}
	return path, nil
}

func (s Server) javaEnv(cmd *exec.Cmd, path string) {
	if s.JavaMajor == 0 {
		return
	}
	bin := filepath.Dir(path)
	cmd.Env = append(os.Environ(), "JAVA_HOME="+filepath.Dir(bin), "PATH="+bin+":"+os.Getenv("PATH"))
}

func JavaVersion(path string) (int, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return 0, err
	}
	if _, err = exec.LookPath(resolved); err != nil {
		return 0, err
	}
	release := filepath.Join(filepath.Dir(resolved), "..", "release")
	raw, err := safefs.Local(release, 128<<10)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if v, ok := strings.CutPrefix(line, "JAVA_VERSION="); ok {
			v = strings.TrimPrefix(strings.Trim(v, "\""), "1.")
			major, _, _ := strings.Cut(v, ".")
			if n, e := strconv.Atoi(major); e == nil && n > 0 {
				return n, nil
			}
		}
	}
	return 0, errors.New("versão Java não identificada")
}
