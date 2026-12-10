package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const linksFile = "links.json"

// Link is a saved external link (title and URL) that can be attached to tasks.
type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// NewTask returns an unfinished task, with no time logged, whose description
// and URL are the link's title and URL.
func (l Link) NewTask() Task {
	return Task{Description: l.Title, URL: l.URL}
}

// AddLink appends link to the current workspace's saved links. If the
// existing links cannot be read, nothing is written, so an unreadable links
// file is never overwritten.
func (s *Store) AddLink(link Link) error {
	links, err := s.LoadLinks()
	if err != nil {
		return err
	}
	return s.SaveLinks(append(links, link))
}

// LoadLinks returns the links saved in the current workspace. A missing links
// file yields an empty slice and no error.
func (s *Store) LoadLinks() ([]Link, error) {
	path := filepath.Join(s.WorkspaceDir(), linksFile)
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

// SaveLinks atomically writes links to the current workspace's links file,
// creating the workspace directory if needed.
func (s *Store) SaveLinks(links []Link) error {
	dir := s.WorkspaceDir()
	data, err := json.MarshalIndent(links, "", "  ")
	if err != nil {
		return fmt.Errorf("encode links: %w", err)
	}
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("save links: create workspace dir: %w", err)
	}
	if err := writeFileAtomic(filepath.Join(dir, linksFile), data); err != nil {
		return fmt.Errorf("save links: %w", err)
	}
	return nil
}
