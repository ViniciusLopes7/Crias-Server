package instances

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"sort"
)

// Catalog loads the offline metadata only. No files inside a game are opened.
func Catalog(path string) (*Lab, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return nil, errors.New("registro inválido")
	}
	var db struct {
		Schema    int
		Instances map[string]struct{ Server Server }
	}
	b, e := io.ReadAll(io.LimitReader(f, 4<<20+1))
	if e != nil {
		return nil, e
	}
	if len(b) > 4<<20 || json.Unmarshal(b, &db) != nil || db.Schema != 1 {
		return nil, errors.New("registro inválido")
	}
	l := Demo()
	l.Servers = nil
	l.Running = map[string]bool{}
	for id, entry := range db.Instances {
		if entry.Server.ID != id {
			return nil, errors.New("ID divergente")
		}
		l.Servers = append(l.Servers, entry.Server)
	}
	sort.Slice(l.Servers, func(i, j int) bool { return l.Servers[i].ID < l.Servers[j].ID })
	if err := l.Validate(); err != nil {
		return nil, err
	}
	return l, nil
}
