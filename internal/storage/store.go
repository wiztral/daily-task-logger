package storage

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	defaultWorkspace  = "default"
	lastWorkspaceFile = ".last_workspace"
	dirPerm           = 0o755
	filePerm          = 0o644
)

// legacyLogRegex matches daily-log files written before workspaces existed.
var legacyLogRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\.md$`)

// Store reads and writes daily logs and links under BaseDir, scoped to the
// current workspace (a subdirectory of BaseDir). It is the single source of
// truth for which workspace is active.
type Store struct {
	// BaseDir is the root directory holding one subdirectory per workspace.
	BaseDir   string
	workspace string
}

// Workspace returns the name of the current workspace.
func (s *Store) Workspace() string {
	return s.workspace
}

// NewStore opens the store rooted at $HOME/.daily_task_logger.
func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("locate home directory: %w", err)
	}
	return NewStoreAt(filepath.Join(home, ".daily_task_logger"))
}

// NewStoreAt opens the store rooted at baseDir, creating it if needed.
func NewStoreAt(baseDir string) (*Store, error) {
	if err := os.MkdirAll(baseDir, dirPerm); err != nil {
		return nil, fmt.Errorf("create base dir %s: %w", baseDir, err)
	}

	s := &Store{
		BaseDir:   baseDir,
		workspace: defaultWorkspace,
	}

	if last, err := os.ReadFile(filepath.Join(baseDir, lastWorkspaceFile)); err == nil {
		name := strings.TrimSpace(string(last))
		if ValidateWorkspaceName(name) == nil {
			s.workspace = name
		}
	}

	if err := s.migrateLegacyLogs(); err != nil {
		return nil, err
	}

	return s, nil
}

// migrateLegacyLogs moves pre-workspace daily logs (YYYY-MM-DD.md) from the
// base dir into the default workspace. It is a no-op when there are none, and
// never overwrites a file that already exists in the default workspace.
func (s *Store) migrateLegacyLogs() error {
	entries, err := os.ReadDir(s.BaseDir)
	if err != nil {
		return fmt.Errorf("read base dir: %w", err)
	}

	defaultDir := filepath.Join(s.BaseDir, defaultWorkspace)
	for _, e := range entries {
		if !e.Type().IsRegular() || !legacyLogRegex.MatchString(e.Name()) {
			continue
		}
		newPath := filepath.Join(defaultDir, e.Name())
		if _, err := os.Lstat(newPath); err == nil {
			continue // keep both; never clobber the workspace copy
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("migrate %s: %w", e.Name(), err)
		}
		if err := os.MkdirAll(defaultDir, dirPerm); err != nil {
			return fmt.Errorf("create default workspace: %w", err)
		}
		if err := os.Rename(filepath.Join(s.BaseDir, e.Name()), newPath); err != nil {
			return fmt.Errorf("migrate %s: %w", e.Name(), err)
		}
	}
	return nil
}

// ValidateWorkspaceName reports whether name is safe to use as a single
// directory name directly under the base dir.
func ValidateWorkspaceName(name string) error {
	switch {
	case name == "":
		return errors.New("workspace name is empty")
	case strings.TrimSpace(name) != name:
		return fmt.Errorf("invalid workspace name %q: leading or trailing whitespace", name)
	case strings.HasPrefix(name, "."):
		return fmt.Errorf("invalid workspace name %q: must not start with '.'", name)
	case strings.ContainsAny(name, `/\:*?"<>|`):
		return fmt.Errorf("invalid workspace name %q: contains a path separator or reserved character", name)
	case filepath.IsAbs(name) || filepath.VolumeName(name) != "" || filepath.Base(name) != name:
		return fmt.Errorf("invalid workspace name %q: must be a plain name", name)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("invalid workspace name %q: contains control characters", name)
		}
	}
	return nil
}

// WorkspaceDir returns the directory of the current workspace. It does not
// touch the filesystem.
func (s *Store) WorkspaceDir() string {
	return filepath.Join(s.BaseDir, s.workspace)
}

// FilePath returns the daily-log path for date in the current workspace. It
// does not touch the filesystem.
func (s *Store) FilePath(date time.Time) string {
	return filepath.Join(s.WorkspaceDir(), date.Format("2006-01-02")+".md")
}

// ListWorkspaces returns the names of all valid workspace directories under
// BaseDir, or just the default workspace if there are none or BaseDir cannot
// be read.
func (s *Store) ListWorkspaces() []string {
	var workspaces []string
	files, err := os.ReadDir(s.BaseDir)
	if err != nil {
		return []string{defaultWorkspace}
	}

	for _, f := range files {
		if f.IsDir() && ValidateWorkspaceName(f.Name()) == nil {
			workspaces = append(workspaces, f.Name())
		}
	}

	if len(workspaces) == 0 {
		return []string{defaultWorkspace}
	}
	return workspaces
}

// SetWorkspace switches to (and creates, if needed) the named workspace and
// remembers it for the next start. Invalid names are rejected.
func (s *Store) SetWorkspace(name string) error {
	if err := ValidateWorkspaceName(name); err != nil {
		return err
	}
	dir := filepath.Join(s.BaseDir, name)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create workspace %q: %w", name, err)
	}
	s.workspace = name
	if err := writeFileAtomic(filepath.Join(s.BaseDir, lastWorkspaceFile), []byte(name)); err != nil {
		return fmt.Errorf("remember workspace %q: %w", name, err)
	}
	return nil
}

// extraLine is a non-task line of a daily log (heading, note, blank line,
// hand-edited content) kept so that saving does not discard it.
type extraLine struct {
	afterTask int // number of tasks preceding this line in the file
	trailer   bool
	text      string
}

// readLog parses a daily log into tasks and the non-task lines around them.
// A missing file yields no tasks and no extras.
func readLog(path string) ([]Task, []extraLine, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return []Task{}, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	tasks := []Task{}
	var extras []extraLine
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if task := ParseLine(line); task != nil {
			tasks = append(tasks, *task)
			continue
		}
		extras = append(extras, extraLine{afterTask: len(tasks), text: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	// Lines after the last task stay at the end of the file.
	for i := range extras {
		if extras[i].afterTask == len(tasks) && len(tasks) > 0 {
			extras[i].trailer = true
		}
	}
	return tasks, extras, nil
}

// LoadDay returns the tasks in the daily log for date in the current
// workspace. A missing log yields an empty slice and no error.
func (s *Store) LoadDay(date time.Time) ([]Task, error) {
	tasks, _, err := readLog(s.FilePath(date))
	if err != nil {
		return nil, fmt.Errorf("load tasks: %w", err)
	}
	return tasks, nil
}

// SaveDay atomically writes tasks to the daily log for date. Non-task lines
// already present in the file are preserved, anchored to the number of tasks
// that preceded them.
func (s *Store) SaveDay(date time.Time, tasks []Task) error {
	path := s.FilePath(date)
	_, extras, err := readLog(path)
	if err != nil {
		return fmt.Errorf("save tasks: %w", err)
	}

	var buf bytes.Buffer
	ei := 0
	emitUpTo := func(n int) {
		for ei < len(extras) && !extras[ei].trailer && extras[ei].afterTask <= n {
			buf.WriteString(extras[ei].text + "\n")
			ei++
		}
	}
	for i, task := range tasks {
		emitUpTo(i)
		buf.WriteString(task.String() + "\n")
	}
	emitUpTo(math.MaxInt)
	for ; ei < len(extras); ei++ {
		buf.WriteString(extras[ei].text + "\n")
	}

	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("save tasks: create workspace dir: %w", err)
	}
	if err := writeFileAtomic(path, buf.Bytes()); err != nil {
		return fmt.Errorf("save tasks: %w", err)
	}
	return nil
}

// writeFileAtomic writes data to a temp file in the target directory and
// renames it over path, so readers never observe a truncated file.
func writeFileAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", path, err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("write %s: %w", tmpName, err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync %s: %w", tmpName, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpName, err)
	}
	if err = os.Chmod(tmpName, filePerm); err != nil {
		return fmt.Errorf("chmod %s: %w", tmpName, err)
	}
	if err = os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmpName, path, err)
	}
	return nil
}
