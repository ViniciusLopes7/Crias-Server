package instances

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/safefs"
)

// An interrupted installation can restore editable inputs, never approval,
// Java selection, a download URL, or the contents of a running generation.
type SetupDraft struct {
	Source, Input     string
	Optional          bool
	Game, Heap, Limit int
	CPU               int `json:",omitempty"`
}

func draftName(id string) string { return ".setup-" + id + ".json" }
func (s *Store) SaveDraft(id string, d SetupDraft) error {
	if s.root == "" || !idPattern.MatchString(id) || s.Entries[id] != nil {
		return errors.New("ID inválido ou ocupado")
	}
	return s.saveJSON(draftName(id), d)
}
func (s *Store) ReadDraft(id string) (*SetupDraft, error) {
	if s.root == "" || !idPattern.MatchString(id) || s.Entries[id] != nil {
		return nil, nil
	}
	b, err := safefs.Local(filepath.Join(s.root, draftName(id)), 32<<10)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d SetupDraft
	if err = json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	return &d, nil
}
func (s *Store) ClearDraft(id string) error {
	if s.root == "" || !idPattern.MatchString(id) {
		return errors.New("ID inválido")
	}
	if err := os.Remove(filepath.Join(s.root, draftName(id))); err != nil {
		return err
	}
	return syncDir(s.root)
}
