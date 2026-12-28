package instances

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// ProvisionFiles returns a preview only. Validate the entire simultaneous
// workload before rendering any file. Paths are relative to a new private root.
func ProvisionFiles(servers []Server, budget Budget) (map[string]string, error) {
	f := Fleet{Servers: servers, Mode: Parallel, Budget: budget, Running: map[string]bool{}}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	for _, s := range servers[1:] {
		f.Running[s.ID] = true
	}
	if _, err := f.Switch(servers[0].ID); err != nil {
		return nil, err
	}
	files := map[string]string{}
	for _, s := range servers {
		name := "crias-" + s.ID + ".conf"
		files["etc/systemd/system/"+s.Unit()] = s.UnitText()
		files["etc/sysusers.d/"+name] = fmt.Sprintf("u %s - \"Minecraft %s\" %s /usr/bin/nologin\n", s.User(), s.ID, s.Root())
		files["etc/tmpfiles.d/"+name] = fmt.Sprintf("d %s 0700 %s %s -\nd %s 0700 root root -\n", s.Root(), s.User(), s.User(), s.Backup())
		var lines []string
		for k, v := range fields(s) {
			lines = append(lines, k+"="+v)
		}
		slices.Sort(lines)
		dir := strings.TrimPrefix(s.Root(), "/")
		files[filepath.Join(dir, "server.properties")] = strings.Join(lines, "\n") + "\n"
		files[filepath.Join(dir, "config/voicechat/voicechat-server.properties")] = fmt.Sprintf("port=%d\nbind_address=%s\n", s.Voice, s.IP())
	}
	return files, nil
}

// ProvisionRoot is separate from mutable game snapshots and host services.
func (s *Store) ProvisionRoot() string { return filepath.Join(s.root, "provision") }
