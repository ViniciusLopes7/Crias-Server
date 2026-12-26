package instances

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// UnitProfile projects the active pack into the separate provisioning catalog.
// Never persist the projection back to an instance or its backups.
func (s *Store) UnitProfile(id string) (Server, error) {
	e := s.Entries[id]
	if e == nil {
		return Server{}, errors.New("instância ausente")
	}
	v := e.Server
	v.UnitLoader = ""
	idx, err := e.launchIndex()
	if err != nil {
		return Server{}, err
	}
	if idx.Native {
		for k, version := range idx.Dependencies {
			if k == "minecraft" {
				continue
			}
			if v.UnitLoader != "" {
				return Server{}, errors.New("múltiplos loaders")
			}
			v.UnitLoader = k + ":" + idx.Dependencies["minecraft"] + ":" + version
		}
	}
	_, err = v.unitLaunch()
	return v, err
}

func (s *Store) UnitFleet(memory int) (Fleet, error) {
	f := s.Fleet(memory)
	for i, v := range f.Servers {
		p, err := s.UnitProfile(v.ID)
		if err != nil {
			return Fleet{}, err
		}
		f.Servers[i] = p
	}
	return f, nil
}

type unitCommand struct {
	args          []string
	required      []string
	mode, version string
	major         int
}

var unitVersion = regexp.MustCompile("^[0-9]{1,5}([.][0-9]{1,5}){1,3}(-beta)?$")

func ValidLoaderVersion(v string) bool { return unitVersion.MatchString(v) }

func forgeFile(mode, mc, version string) string {
	if mode == "forge" {
		return "libraries/net/minecraftforge/forge/" + mc + "-" + version + "/unix_args.txt"
	}
	return "libraries/net/neoforged/neoforge/" + version + "/unix_args.txt"
}

func (s Server) unitLaunch() (unitCommand, error) {
	c := unitCommand{args: s.javaArgs(), required: []string{"server.jar"}}
	if s.UnitLoader == "" {
		return c, nil
	}
	parts := strings.Split(s.UnitLoader, ":")
	if len(parts) != 3 || !ValidLoaderVersion(parts[2]) {
		return unitCommand{}, errors.New("descritor de loader inválido")
	}
	mode, mc, v := parts[0], parts[1], parts[2]
	major, err := RecommendedJava(mc)
	if err != nil {
		return unitCommand{}, err
	}
	if s.JavaMajor != 0 && s.JavaMajor != major {
		return unitCommand{}, fmt.Errorf("%s exige Java %d", mc, major)
	}
	c.mode, c.version, c.major = mode, v, major
	switch mode {
	case "fabric-loader":
	case "quilt-loader":
		c.args = append(s.heapArgs(), "-jar", "quilt-server-launch.jar", "nogui")
		c.required = append(c.required, "quilt-server-launch.jar", "libraries/org/quiltmc/quilt-loader/"+v+"/quilt-loader-"+v+".jar")
	case "forge", "neoforge":
		if major < 9 {
			return unitCommand{}, errors.New("loader exige Java 9 ou superior")
		}
		file := forgeFile(mode, mc, v)

		c.args = append(s.heapArgs(), "@"+file, "nogui")
		c.required = []string{file, universalFile(mode, file)}
	default:
		return unitCommand{}, errors.New("loader desconhecido")
	}
	return c, nil
}

func (s Server) UnitJavaMajor() int {
	c, _ := s.unitLaunch()
	if c.major != 0 {
		return c.major
	}
	return s.JavaMajor
}
func (s Server) CheckUnitFiles(dir string) error {
	c, err := s.unitLaunch()
	if err != nil {
		return err
	}
	switch c.mode {
	case "quilt-loader":
		_, err = QuiltArgs(dir, c.version)
	case "forge", "neoforge":
		// A unit uses only the pinned file, never optional user JVM overrides.
		for _, name := range c.required {
			path := filepath.Join(dir, name)
			if _, err = canonical(path); err != nil {
				return err
			}
		}
		data, e := safefs.Local(filepath.Join(dir, c.required[0]), 2<<20)
		if e != nil {
			return e
		}
		if e = checkJVMFile(data, true); e != nil {
			return e
		}
		err = checkUniversal(dir, c.required[1])
	default:
		err = CheckJar(dir)
	}
	return err
}
