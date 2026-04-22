package artifacts

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	Root  string
	RunID string
}

func New(repoPath, runID string) Store {
	return Store{
		Root:  filepath.Join(repoPath, ".pipeline", "runs", runID),
		RunID: runID,
	}
}

func (s Store) Ensure() error {
	return os.MkdirAll(s.Root, 0o755)
}

func (s Store) Path(name string) string {
	return filepath.Join(s.Root, name)
}

func (s Store) WriteText(name, content string) error {
	if err := s.Ensure(); err != nil {
		return err
	}
	return os.WriteFile(s.Path(name), []byte(content), 0o644)
}

func (s Store) WriteJSON(name string, value any) error {
	if err := s.Ensure(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", name, err)
	}
	data = append(data, '\n')
	return os.WriteFile(s.Path(name), data, 0o644)
}
