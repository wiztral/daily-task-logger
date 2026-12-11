package storage

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// linksFile holds a workspace's saved links, one "- [title](url)" line
	// per link. Other lines (headings, notes, blank lines) are allowed and
	// ignored. The format is shared with external tools such as azdsync.
	linksFile = "links.md"
	// legacyLinksFile is the JSON links file written before links.md; it is
	// migrated on first use (see MigrateLinks).
	legacyLinksFile = "links.json"
)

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

// line returns the link as a links.md line, without a line ending.
func (l Link) line() string {
	return "- [" + escapeText(l.Title) + "](" + l.URL + ")"
}

// LinksPath returns the path of the current workspace's links file. It does
// not touch the filesystem.
func (s *Store) LinksPath() string {
	return filepath.Join(s.WorkspaceDir(), linksFile)
}

// MigrateLinks converts the current workspace's legacy links.json to
// links.md when links.md does not exist yet, then renames links.json to
// links.json.bak. If links.md already exists it wins and links.json is left
// alone. If links.json cannot be read or parsed, nothing is written.
func (s *Store) MigrateLinks() error {
	mdPath := s.LinksPath()
	jsonPath := filepath.Join(s.WorkspaceDir(), legacyLinksFile)
	if _, err := os.Stat(mdPath); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("migrate links: %w", err)
	}
	data, err := os.ReadFile(jsonPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migrate links: %w", err)
	}
	var links []Link
	if err := json.Unmarshal(data, &links); err != nil {
		return fmt.Errorf("migrate links: parse %s: %w", jsonPath, err)
	}
	if err := s.SaveLinks(links); err != nil {
		return fmt.Errorf("migrate links: %w", err)
	}
	backup := jsonPath + ".bak"
	if _, err := os.Stat(backup); err == nil {
		// Keep the older backup; links.md now wins over links.json.
		return nil
	}
	if err := os.Rename(jsonPath, backup); err != nil {
		return fmt.Errorf("migrate links: back up %s: %w", jsonPath, err)
	}
	return nil
}

// LoadLinks returns the links saved in the current workspace, ignoring
// malformed lines (see ReadLinks).
func (s *Store) LoadLinks() ([]Link, error) {
	links, _, err := s.ReadLinks()
	return links, err
}

// ReadLinks returns the links saved in the current workspace, after
// migrating a legacy links.json (see MigrateLinks). A missing links file
// yields an empty slice and no error. Lines that start like a link ("- [")
// but do not parse as one are skipped and reported in warnings as
// "links.md:N: not a link"; every other non-link line is ignored silently.
func (s *Store) ReadLinks() (links []Link, warnings []string, err error) {
	if err := s.MigrateLinks(); err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(s.LinksPath())
	if errors.Is(err, fs.ErrNotExist) {
		return []Link{}, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read links: %w", err)
	}
	links, warnings = ParseLinks(data)
	return links, warnings, nil
}

// ParseLinks parses links.md content. See ReadLinks for the rules.
func ParseLinks(data []byte) (links []Link, warnings []string) {
	links = []Link{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "- [") {
			continue
		}
		title, url := parseDescription(line[2:])
		if url == "" {
			warnings = append(warnings, fmt.Sprintf("%s:%d: not a link", linksFile, n))
			continue
		}
		links = append(links, Link{Title: title, URL: url})
	}
	return links, warnings
}

// SaveLinks atomically replaces the current workspace's links file with
// links, creating the workspace directory if needed. Any non-link lines in
// the file are lost; the app itself only appends (see AddLink).
func (s *Store) SaveLinks(links []Link) error {
	var b strings.Builder
	for _, l := range links {
		b.WriteString(l.line() + "\n")
	}
	if err := os.MkdirAll(s.WorkspaceDir(), dirPerm); err != nil {
		return fmt.Errorf("save links: create workspace dir: %w", err)
	}
	if err := writeFileAtomic(s.LinksPath(), []byte(b.String())); err != nil {
		return fmt.Errorf("save links: %w", err)
	}
	return nil
}

// AddLink appends link as one line to the current workspace's links file,
// leaving every existing line as it is. The file and workspace directory are
// created if needed. A file using CRLF line endings gets a CRLF line.
func (s *Store) AddLink(link Link) error {
	if err := s.EnsureLinksFile(); err != nil {
		return err
	}
	path := s.LinksPath()
	existing, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("add link: %w", err)
	}
	eol := "\n"
	if bytes.Contains(existing, []byte("\r\n")) {
		eol = "\r\n"
	}
	text := link.line() + eol
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		text = eol + text
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return fmt.Errorf("add link: %w", err)
	}
	if _, err := f.WriteString(text); err != nil {
		_ = f.Close()
		return fmt.Errorf("add link: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("add link: %w", err)
	}
	return nil
}

// EnsureLinksFile migrates a legacy links.json (see MigrateLinks) and
// creates an empty links file, and the workspace directory, if missing.
func (s *Store) EnsureLinksFile() error {
	if err := s.MigrateLinks(); err != nil {
		return err
	}
	if err := os.MkdirAll(s.WorkspaceDir(), dirPerm); err != nil {
		return fmt.Errorf("create workspace dir: %w", err)
	}
	f, err := os.OpenFile(s.LinksPath(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, filePerm)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create links file: %w", err)
	}
	return f.Close()
}
