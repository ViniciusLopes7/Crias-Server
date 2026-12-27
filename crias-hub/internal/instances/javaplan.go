package instances

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
)

var gameVersion = regexp.MustCompile(`^([1-9][0-9]?)\.([0-9]{1,3})(?:\.([0-9]{1,3}))?$`)

func RecommendedJava(version string) (int, error) {
	m := gameVersion.FindStringSubmatch(version)
	if m == nil {
		return 0, errors.New("informe uma versão estável de Minecraft, como 1.20.1")
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	switch {
	case major >= 26:
		return 25, nil
	case major != 1:
		return 0, errors.New("série de Minecraft desconhecida")
	case minor <= 16:
		return 8, nil
	case minor == 17:
		return 16, nil
	case minor < 20 || minor == 20 && patch <= 4:
		return 17, nil
	default:
		return 21, nil
	}
}

type JavaCandidate struct {
	Major    int
	Layout   string
	Path     string
	Selector string
}
type JavaPlan struct {
	Minecraft    string
	Recommended  int
	DefaultPath  string
	DefaultMajor int
	Available    []JavaCandidate
	Suggested    *JavaCandidate
}

// Only known, reproducible system layouts are eligible for a fixed profile.
// PATH is reported separately, and is never used to infer a privileged path.
func PlanJava(version string) JavaPlan {
	path, _ := exec.LookPath("java")
	return planJava(version, path, JavaVersion)
}
func planJava(version, path string, read func(string) (int, error)) JavaPlan {
	p := JavaPlan{Minecraft: version, DefaultPath: path, Available: []JavaCandidate{}}
	p.Recommended, _ = RecommendedJava(version)
	if path != "" {
		p.DefaultMajor, _ = read(path)
	}
	for _, major := range []int{8, 16, 17, 21, 25} {
		for _, layout := range []string{"", "debian-amd64"} {
			spec := Server{JavaMajor: major, JavaLayout: layout}
			binary, _ := spec.JavaPath()
			if n, err := read(binary); err == nil && n == major {
				c := JavaCandidate{major, layout, binary, spec.JavaLabel()}
				p.Available = append(p.Available, c)
				if p.Recommended == major && p.Suggested == nil {
					p.Suggested = &c
				}
			}
		}
	}
	return p
}

func PackJava(file string) (JavaPlan, error) {
	idx, err := checkPack(file)
	if err != nil {
		return JavaPlan{}, err
	}
	return PlanJava(idx.Dependencies["minecraft"]), nil
}

// Auto-select exclusively for a fresh panel profile. Existing installations,
// updates and explicit profile files retain the operator's selection.
func (p *Proposal) SelectSuggested() bool {
	if p.Current != "" || p.Spec.JavaMajor != 0 || p.Java.Suggested == nil {
		return false
	}
	c := p.Java.Suggested
	p.Spec.JavaMajor, p.Spec.JavaLayout = c.Major, c.Layout
	return true
}
func (p *Proposal) JavaReview() string {
	selected := p.Spec.JavaMajor
	label := p.Spec.JavaLabel()
	if selected == 0 {
		selected = p.Java.DefaultMajor
		label = "PATH"
		if selected != 0 {
			label += fmt.Sprintf(" (%d)", selected)
		}
	} else {
		found := false
		for _, c := range p.Java.Available {
			if c.Selector == label {
				found = true
			}
		}
		if !found {
			label += " ausente"
		}
	}
	rec := "indefinido"
	if p.Java.Recommended != 0 {
		rec = strconv.Itoa(p.Java.Recommended)
		if selected != p.Java.Recommended {
			rec += " | confira"
		}
	}
	return "Java " + label + " | recomendado " + rec
}

// LocalRuntime allows a matching user JDK without persisting PATH in a unit.
func (p JavaPlan) LocalRuntime() *JavaCandidate {
	if p.Suggested != nil {
		return p.Suggested
	}
	if os.Geteuid() == 0 || os.Geteuid() != os.Getuid() || p.Recommended == 0 || p.DefaultMajor != p.Recommended || !filepath.IsAbs(p.DefaultPath) {
		return nil
	}
	return &JavaCandidate{Major: p.DefaultMajor, Path: p.DefaultPath, Selector: "0"}
}
