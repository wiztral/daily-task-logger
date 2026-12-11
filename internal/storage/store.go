package storage

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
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

// ErrWorkspaceNotRemembered is wrapped by SetWorkspace when the switch itself
// succeeded but the choice could not be persisted for the next start. Callers
// should treat such an error as a warning: the workspace has been switched.
var ErrWorkspaceNotRemembered = errors.New("workspace switched but not remembered for next start")

// Store reads and writes daily logs and links under its base directory,
// scoped to the current workspace (a subdirectory of the base directory). It
// is the single source of truth for which workspace is active.
type Store struct {
	baseDir   string // root directory holding one subdirectory per workspace
	workspace string
	warnings  []string
}

// BaseDir returns the root directory holding one subdirectory per workspace.
func (s *Store) BaseDir() string {
	return s.baseDir
}

// Workspace returns the name of the current workspace.
func (s *Store) Workspace() string {
	return s.workspace
}

// Warnings returns non-fatal problems found while opening the store, such as
// legacy logs that could not be migrated because a file of the same name
// already exists in the default workspace.
func (s *Store) Warnings() []string {
	return s.warnings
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
		baseDir:   baseDir,
		workspace: defaultWorkspace,
	}

	if last, err := os.ReadFile(filepath.Join(baseDir, lastWorkspaceFile)); err == nil {
		name := strings.TrimSpace(string(last))
		if ValidateWorkspaceName(name) == nil {
			s.workspace = s.canonicalName(name)
		}
	}

	if err := s.migrateLegacyLogs(); err != nil {
		return nil, err
	}

	return s, nil
}

// migrateLegacyLogs moves pre-workspace daily logs (YYYY-MM-DD.md) from the
// base dir into the default workspace. It is a no-op when there are none, and
// never overwrites a file that already exists in the default workspace; such
// clashes are recorded in Warnings and the legacy file is left in place.
func (s *Store) migrateLegacyLogs() error {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return fmt.Errorf("read base dir: %w", err)
	}

	defaultDir := filepath.Join(s.baseDir, defaultWorkspace)
	for _, e := range entries {
		if !e.Type().IsRegular() || !legacyLogRegex.MatchString(e.Name()) {
			continue
		}
		oldPath := filepath.Join(s.baseDir, e.Name())
		newPath := filepath.Join(defaultDir, e.Name())
		if _, err := os.Lstat(newPath); err == nil {
			s.warnings = append(s.warnings, fmt.Sprintf(
				"legacy log %s not migrated: %s already exists; merge them by hand", oldPath, newPath))
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("migrate %s: %w", e.Name(), err)
		}
		if err := os.MkdirAll(defaultDir, dirPerm); err != nil {
			return fmt.Errorf("create default workspace: %w", err)
		}
		if err := os.Rename(oldPath, newPath); err != nil {
			return fmt.Errorf("migrate %s: %w", e.Name(), err)
		}
	}
	return nil
}

// reservedDeviceNames are names Windows maps to devices regardless of case or
// extension. They are rejected on every OS so workspaces stay portable.
var reservedDeviceNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"CONIN$": true, "CONOUT$": true,
}

func isReservedDeviceName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	if reservedDeviceNames[base] {
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if rest, ok := strings.CutPrefix(base, prefix); ok {
			switch rest {
			case "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³":
				return true
			}
		}
	}
	return false
}

// ValidateWorkspaceName reports whether name is safe to use as a single
// directory name directly under the base dir on any supported OS.
func ValidateWorkspaceName(name string) error {
	switch {
	case name == "":
		return errors.New("workspace name is empty")
	case strings.TrimSpace(name) != name:
		return fmt.Errorf("invalid workspace name %q: leading or trailing whitespace", name)
	case strings.HasPrefix(name, "."):
		return fmt.Errorf("invalid workspace name %q: must not start with '.'", name)
	case strings.HasSuffix(name, "."):
		return fmt.Errorf("invalid workspace name %q: must not end with '.'", name)
	case strings.ContainsAny(name, `/\:*?"<>|`):
		return fmt.Errorf("invalid workspace name %q: contains a path separator or reserved character", name)
	case filepath.IsAbs(name) || filepath.VolumeName(name) != "" || filepath.Base(name) != name:
		return fmt.Errorf("invalid workspace name %q: must be a plain name", name)
	case isReservedDeviceName(name):
		return fmt.Errorf("invalid workspace name %q: reserved device name", name)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("invalid workspace name %q: contains control characters", name)
		}
	}
	return nil
}

// canonicalName returns the name of an existing workspace directory that
// matches name case-insensitively (preferring an exact match), or name itself
// if there is none. This keeps "WORK" and "work" from becoming two names for
// one directory on case-insensitive filesystems.
func (s *Store) canonicalName(name string) string {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return name
	}
	match := ""
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if e.Name() == name {
			return name
		}
		if match == "" && strings.EqualFold(e.Name(), name) {
			match = e.Name()
		}
	}
	if match != "" {
		return match
	}
	return name
}

// WorkspaceDir returns the directory of the current workspace. It does not
// touch the filesystem.
func (s *Store) WorkspaceDir() string {
	return filepath.Join(s.baseDir, s.workspace)
}

// FilePath returns the daily-log path for date in the current workspace. It
// does not touch the filesystem.
func (s *Store) FilePath(date time.Time) string {
	return filepath.Join(s.WorkspaceDir(), date.Format("2006-01-02")+".md")
}

// ListWorkspaces returns the names of all valid workspace directories under
// the base dir, or just the default workspace if there are none. It returns
// an error if the base dir cannot be read.
func (s *Store) ListWorkspaces() ([]string, error) {
	files, err := os.ReadDir(s.baseDir)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}

	var workspaces []string
	for _, f := range files {
		if f.IsDir() && ValidateWorkspaceName(f.Name()) == nil {
			workspaces = append(workspaces, f.Name())
		}
	}

	if len(workspaces) == 0 {
		return []string{defaultWorkspace}, nil
	}
	return workspaces, nil
}

// SetWorkspace switches to (and creates, if needed) the named workspace and
// remembers it for the next start. If name matches an existing workspace
// directory case-insensitively, that directory's name is used.
//
// The switch is all-or-nothing: on an invalid name or a failure to create the
// directory, the current workspace is unchanged. If only remembering the
// choice fails, the switch stands and the returned error wraps
// ErrWorkspaceNotRemembered.
func (s *Store) SetWorkspace(name string) error {
	if err := ValidateWorkspaceName(name); err != nil {
		return err
	}
	name = s.canonicalName(name)
	if err := os.MkdirAll(filepath.Join(s.baseDir, name), dirPerm); err != nil {
		return fmt.Errorf("create workspace %q: %w", name, err)
	}
	s.workspace = name
	if err := writeFileAtomic(filepath.Join(s.baseDir, lastWorkspaceFile), []byte(name)); err != nil {
		return fmt.Errorf("%w: %w", ErrWorkspaceNotRemembered, err)
	}
	return nil
}

// extraLine is a non-task line of a daily log (heading, note, blank line,
// hand-edited content) kept so that saving does not discard it.
type extraLine struct {
	afterTask int // index of the task line preceding this line, or -1 if none
	text      string
}

// readLog parses a daily log into tasks and the non-task lines around them.
// CRLF line endings are accepted. A missing file yields no tasks and no
// extras.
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
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if task := ParseLine(line); task != nil {
			tasks = append(tasks, *task)
			continue
		}
		extras = append(extras, extraLine{afterTask: len(tasks) - 1, text: line})
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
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

// taskKey identifies a task across edits for anchoring non-task lines.
type taskKey struct{ desc, url string }

// matchTasks maps each index of old to the index of the same task in new, or
// -1 if it no longer exists. Tasks are matched by description and URL (in
// order, for duplicates); tasks still unmatched at the same index are then
// paired, so editing a task's text in place keeps its notes.
func matchTasks(old, new []Task) []int {
	oldToNew := make([]int, len(old))
	newUsed := make([]bool, len(new))
	byKey := map[taskKey][]int{}
	for j, t := range new {
		k := taskKey{t.Description, t.URL}
		byKey[k] = append(byKey[k], j)
	}
	for i, t := range old {
		k := taskKey{t.Description, t.URL}
		oldToNew[i] = -1
		if js := byKey[k]; len(js) > 0 {
			oldToNew[i], byKey[k] = js[0], js[1:]
			newUsed[js[0]] = true
		}
	}
	for i := range old {
		if oldToNew[i] == -1 && i < len(new) && !newUsed[i] {
			oldToNew[i] = i
			newUsed[i] = true
		}
	}
	return oldToNew
}

// SaveDay atomically writes tasks to the daily log for date. Non-task lines
// already present in the file are preserved: lines before the first task stay
// at the top, and every other line (including lines after the last task)
// follows the task it followed before (matched by description and URL), so a
// task's notes move with it and new tasks are written after them. If that
// task was removed, the line follows the nearest earlier surviving task, or
// goes to the top if there is none.
func (s *Store) SaveDay(date time.Time, tasks []Task) error {
	path := s.FilePath(date)
	oldTasks, extras, err := readLog(path)
	if err != nil {
		return fmt.Errorf("save tasks: %w", err)
	}

	oldToNew := matchTasks(oldTasks, tasks)
	var top []string
	after := make([][]string, len(tasks))
	for _, e := range extras {
		anchor := -1
		for i := e.afterTask; i >= 0; i-- {
			if oldToNew[i] >= 0 {
				anchor = oldToNew[i]
				break
			}
		}
		if anchor < 0 {
			top = append(top, e.text)
		} else {
			after[anchor] = append(after[anchor], e.text)
		}
	}

	var buf bytes.Buffer
	writeLines := func(lines []string) {
		for _, l := range lines {
			buf.WriteString(l + "\n")
		}
	}
	writeLines(top)
	for i, task := range tasks {
		buf.WriteString(task.String() + "\n")
		writeLines(after[i])
	}

	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("save tasks: create workspace dir: %w", err)
	}
	if err := writeFileAtomic(path, buf.Bytes()); err != nil {
		return fmt.Errorf("save tasks: %w", err)
	}
	return nil
}

// renameRetryDelays are the pauses between attempts to rename a temp file
// over its target after a transient failure (see isTransientRenameErr). On
// Windows a rename fails while another process (an editor, a virus scanner, a
// sync client) has the target open, which is usually brief. The total is kept
// small because saves run on the UI goroutine.
var renameRetryDelays = []time.Duration{
	50 * time.Millisecond, 50 * time.Millisecond, 50 * time.Millisecond,
}

// rename is os.Rename, replaceable in tests.
var rename = os.Rename

// writeFileAtomic writes data to a temp file in the target directory and
// renames it over path, so readers never observe a truncated file. The mode
// of an existing target is kept; a new file gets filePerm. A rename that
// fails transiently is retried briefly; the temp file is removed if writing
// fails.
func writeFileAtomic(path string, data []byte) (err error) {
	perm := fs.FileMode(filePerm)
	if fi, statErr := os.Stat(path); statErr == nil {
		perm = fi.Mode().Perm()
	}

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
	if err = os.Chmod(tmpName, perm); err != nil {
		return fmt.Errorf("chmod %s: %w", tmpName, err)
	}
	for attempt := 0; ; attempt++ {
		if err = rename(tmpName, path); err == nil {
			break
		}
		if attempt == len(renameRetryDelays) || !isTransientRenameErr(err) {
			return fmt.Errorf("rename %s to %s: %w", tmpName, path, err)
		}
		time.Sleep(renameRetryDelays[attempt])
	}
	syncDir(dir)
	return nil
}

// syncDir flushes a directory entry change (such as a rename) to disk on
// POSIX systems. Windows does not support syncing directories, and errors
// are ignored everywhere: the data itself has already been synced.
func syncDir(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
