package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

func LoadLinks(workspaceDir string) ([]Link, error) {
	path := filepath.Join(workspaceDir, "links.json")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return []Link{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read links: %w", err)
	}

	var links []Link
	if err := json.Unmarshal(data, &links); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	return links, nil
}

// SaveLinks atomically writes links to workspaceDir/links.json, creating the
// workspace directory if needed.
func SaveLinks(workspaceDir string, links []Link) error {
	path := filepath.Join(workspaceDir, "links.json")
	data, err := json.MarshalIndent(links, "", "  ")
	if err != nil {
		return fmt.Errorf("encode links: %w", err)
	}
	if err := os.MkdirAll(workspaceDir, dirPerm); err != nil {
		return fmt.Errorf("save links: create workspace dir: %w", err)
	}
	if err := writeFileAtomic(path, data); err != nil {
		return fmt.Errorf("save links: %w", err)
	}
	return nil
}
