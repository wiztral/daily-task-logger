package storage

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

var testDate = time.Date(2026, 3, 14, 0, 0, 0, 0, time.Local)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatalf("NewStoreAt: %v", err)
	}
	return s
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := newTestStore(t)
	want := []Task{
		{Description: "one", TimeMinutes: 15},
		{Done: true, Description: "two (Time: 3m)", URL: "https://x.y/(z)", TimeMinutes: 61},
		{Description: "[not](a link)"},
	}
	if err := s.SaveDay(testDate, want); err != nil {
		t.Fatalf("SaveDay: %v", err)
	}
	got, err := s.LoadDay(testDate)
	if err != nil {
		t.Fatalf("LoadDay: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	s := newTestStore(t)
	got, err := s.LoadDay(testDate)
	if err != nil || len(got) != 0 {
		t.Fatalf("LoadDay on missing file = %v, %v", got, err)
	}
	if _, err := os.Stat(s.WorkspaceDir()); !os.IsNotExist(err) {
		t.Fatalf("read path created workspace dir (err=%v)", err)
	}
}

func TestAtomicWriteLeavesNoTempFiles(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 3; i++ {
		if err := s.SaveDay(testDate, []Task{{Description: "t"}}); err != nil {
			t.Fatalf("SaveDay: %v", err)
		}
	}
	if err := s.SaveLinks([]Link{{Title: "a", URL: "b"}}); err != nil {
		t.Fatalf("SaveLinks: %v", err)
	}
	entries, err := os.ReadDir(s.WorkspaceDir())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{"2026-03-14.md", "links.json"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("workspace contents = %v, want %v", names, want)
	}
	links, err := s.LoadLinks()
	if err != nil || len(links) != 1 || links[0].URL != "b" {
		t.Fatalf("LoadLinks = %v, %v", links, err)
	}
}

func TestWorkspaceNameValidation(t *testing.T) {
	s := newTestStore(t)
	bad := []string{"", "..", ".", "../x", "../../x", "a/b", `a\b`, "/abs", `C:\x`, "C:", ".hidden", " pad", "a\x00b",
		"foo.", "foo ", "CON", "con", "Nul.txt", "com1", "LPT9.md", "aux .x", "conin$"}
	for _, name := range bad {
		if err := s.SetWorkspace(name); err == nil {
			t.Errorf("SetWorkspace(%q) succeeded, want error", name)
		}
		if s.Workspace() != "default" {
			t.Fatalf("SetWorkspace(%q) changed workspace to %q", name, s.Workspace())
		}
	}
	for _, name := range []string{"work", "my project", "a.b", "proj-2", "console", "com10", "nul-x"} {
		if err := s.SetWorkspace(name); err != nil {
			t.Errorf("SetWorkspace(%q) = %v", name, err)
		}
	}
	if fi, err := os.Stat(filepath.Join(s.BaseDir(), "proj-2")); err != nil || !fi.IsDir() {
		t.Fatalf("SetWorkspace did not create dir: %v", err)
	}
}

func TestLastWorkspaceValidatedOnStart(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".last_workspace"), []byte("../../etc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Workspace() != "default" {
		t.Fatalf("Workspace() = %q, want default", s.Workspace())
	}

	if err := s.SetWorkspace("work"); err != nil {
		t.Fatal(err)
	}
	s2, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s2.Workspace() != "work" {
		t.Fatalf("remembered workspace = %q, want work", s2.Workspace())
	}
}

func TestPreservesNonTaskLinesAndUppercaseX(t *testing.T) {
	s := newTestStore(t)
	content := strings.Join([]string{
		"# Friday",
		"",
		"- [X] shipped (Time: 1h)",
		"> a note about the first task",
		"- [ ] second",
		"",
		"## Notes",
		"free text",
	}, "\n") + "\n"
	path := s.FilePath(testDate)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tasks, err := s.LoadDay(testDate)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || !tasks[0].Done || tasks[0].TimeMinutes != 60 {
		t.Fatalf("tasks = %+v", tasks)
	}

	tasks[1].Done = true
	tasks = append(tasks, Task{Description: "third"})
	if err := s.SaveDay(testDate, tasks); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"# Friday",
		"",
		"- [x] shipped (Time: 1h)",
		"> a note about the first task",
		"- [x] second (Time: 0m)",
		"",
		"## Notes",
		"free text",
		"- [ ] third (Time: 0m)", // lines after the last task belong to it
	}, "\n") + "\n"
	if string(got) != want {
		t.Fatalf("saved file:\n%s\nwant:\n%s", got, want)
	}

	// Deleting every task must not drop the notes.
	if err := s.SaveDay(testDate, nil); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(path)
	for _, keep := range []string{"# Friday", "> a note about the first task", "## Notes", "free text"} {
		if !strings.Contains(string(got), keep) {
			t.Errorf("after clearing tasks, %q missing from:\n%s", keep, got)
		}
	}
}

func TestMigrationMovesOnlyLegacyLogs(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, data string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("2025-01-02.md", "legacy")
	write("2025-01-03.md", "root copy")
	write("default/2025-01-03.md", "workspace copy")
	write("README.md", "not a log")
	write("notes-2025-01-02.md", "not a log")

	s, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if w := s.Warnings(); len(w) != 1 || !strings.Contains(w[0], "2025-01-03.md") {
		t.Errorf("Warnings() = %q, want one about 2025-01-03.md", w)
	}

	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return "<missing>"
		}
		return string(b)
	}
	checks := map[string]string{
		"default/2025-01-02.md": "legacy",
		"2025-01-02.md":         "<missing>",
		"default/2025-01-03.md": "workspace copy",
		"2025-01-03.md":         "root copy",
		"README.md":             "not a log",
		"notes-2025-01-02.md":   "not a log",
		"default/README.md":     "<missing>",
	}
	for rel, want := range checks {
		if got := read(rel); got != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
}

func TestMigrationNoOpOnFreshDir(t *testing.T) {
	dir := t.TempDir()
	if _, err := NewStoreAt(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("fresh store created %d entries, want none", len(entries))
	}
}

func TestCRLFFileKeepsLinksAndTimes(t *testing.T) {
	s := newTestStore(t)
	path := s.FilePath(testDate)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# Day\r\n- [x] [docs](https://e.x) (Time: 1h 5m)\r\n- [ ] plain\r\nnote\r\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tasks, err := s.LoadDay(testDate)
	if err != nil {
		t.Fatal(err)
	}
	want := []Task{
		{Done: true, Description: "docs", URL: "https://e.x", TimeMinutes: 65},
		{Description: "plain"},
	}
	if !reflect.DeepEqual(tasks, want) {
		t.Fatalf("tasks = %+v, want %+v", tasks, want)
	}
	if err := s.SaveDay(testDate, tasks); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if strings.Contains(string(got), "\r") {
		t.Fatalf("saved file still contains CR:\n%q", got)
	}
	wantFile := "# Day\n- [x] [docs](https://e.x) (Time: 1h 5m)\n- [ ] plain (Time: 0m)\nnote\n"
	if string(got) != wantFile {
		t.Fatalf("saved file = %q, want %q", got, wantFile)
	}
}

func TestNotesFollowTheirTask(t *testing.T) {
	s := newTestStore(t)
	path := s.FilePath(testDate)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := strings.Join([]string{
		"# Top",
		"- [ ] a (Time: 0m)",
		"> note a",
		"- [ ] b (Time: 0m)",
		"> note b",
		"- [ ] c (Time: 0m)",
		"## End",
	}, "\n") + "\n"
	write := func() {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, tasks []Task, want ...string) {
		t.Helper()
		write()
		if err := s.SaveDay(testDate, tasks); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(path)
		if w := strings.Join(want, "\n") + "\n"; string(got) != w {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, w)
		}
	}
	a, b, c := Task{Description: "a"}, Task{Description: "b"}, Task{Description: "c"}

	// Lines after the last task belong to it and move with it.
	check("reorder", []Task{c, b, a},
		"# Top", "- [ ] c (Time: 0m)", "## End", "- [ ] b (Time: 0m)", "> note b", "- [ ] a (Time: 0m)", "> note a")
	check("delete last", []Task{a, b},
		"# Top", "- [ ] a (Time: 0m)", "> note a", "- [ ] b (Time: 0m)", "> note b", "## End")
	check("delete all", []Task{},
		"# Top", "> note a", "> note b", "## End")
	check("delete middle", []Task{a, c},
		"# Top", "- [ ] a (Time: 0m)", "> note a", "> note b", "- [ ] c (Time: 0m)", "## End")
	check("delete first", []Task{b, c},
		"# Top", "> note a", "- [ ] b (Time: 0m)", "> note b", "- [ ] c (Time: 0m)", "## End")
	check("edit in place", []Task{{Description: "a2"}, b, c},
		"# Top", "- [ ] a2 (Time: 0m)", "> note a", "- [ ] b (Time: 0m)", "> note b", "- [ ] c (Time: 0m)", "## End")
}

func TestNoteUnderLastTaskStaysAttached(t *testing.T) {
	s := newTestStore(t)
	path := s.FilePath(testDate)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "- [ ] a (Time: 0m)\n- [ ] b (Time: 0m)\n> note b\n"
	a, b, c := Task{Description: "a"}, Task{Description: "b"}, Task{Description: "c"}
	check := func(name string, do func() error, want ...string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := do(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, _ := os.ReadFile(path)
		if w := strings.Join(want, "\n") + "\n"; string(got) != w {
			t.Errorf("%s:\n%s\nwant:\n%s", name, got, w)
		}
	}

	check("add", func() error { return s.SaveDay(testDate, []Task{a, b, c}) },
		"- [ ] a (Time: 0m)", "- [ ] b (Time: 0m)", "> note b", "- [ ] c (Time: 0m)")
	check("rollover into day", func() error { return s.RollOver(testDate.AddDate(0, 0, -1), c) },
		"- [ ] a (Time: 0m)", "- [ ] b (Time: 0m)", "> note b", "- [ ] c (Time: 0m)")
	check("reorder last", func() error { return s.SaveDay(testDate, []Task{b, a}) },
		"- [ ] b (Time: 0m)", "> note b", "- [ ] a (Time: 0m)")
	check("delete last", func() error { return s.SaveDay(testDate, []Task{a}) },
		"- [ ] a (Time: 0m)", "> note b")
}

func TestWriteFileAtomicKeepsFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes are not supported on Windows")
	}
	path := filepath.Join(t.TempDir(), "f.md")
	if err := writeFileAtomic(path, []byte("one\n")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != filePerm {
		t.Fatalf("new file mode = %v, want %v", fi.Mode().Perm(), fs.FileMode(filePerm))
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(path, []byte("two\n")); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode after rewrite = %v, want 0600", fi.Mode().Perm())
	}
}

func TestWriteFileAtomicDoesNotRetryPermanentRenameError(t *testing.T) {
	calls := 0
	permanent := &os.LinkError{Op: "rename", Err: fs.ErrNotExist}
	orig := rename
	rename = func(oldpath, newpath string) error {
		calls++
		return permanent
	}
	t.Cleanup(func() { rename = orig })

	dir := t.TempDir()
	err := writeFileAtomic(filepath.Join(dir, "f.md"), []byte("x"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want wrapping ErrNotExist", err)
	}
	if calls != 1 {
		t.Fatalf("rename called %d times, want 1", calls)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("temp file left behind: %v", entries)
	}
}

func TestSetWorkspaceReusesExistingCase(t *testing.T) {
	s := newTestStore(t)
	if err := os.MkdirAll(filepath.Join(s.BaseDir(), "Work"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := s.SetWorkspace("WORK"); err != nil {
		t.Fatal(err)
	}
	if s.Workspace() != "Work" {
		t.Fatalf("Workspace() = %q, want Work", s.Workspace())
	}
	ws, err := s.ListWorkspaces()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ws, []string{"Work"}) {
		t.Fatalf("ListWorkspaces() = %v", ws)
	}
}

func TestSetWorkspaceNotRememberedStillSwitches(t *testing.T) {
	s := newTestStore(t)
	// A directory where the .last_workspace file should go makes the write fail.
	if err := os.MkdirAll(filepath.Join(s.BaseDir(), ".last_workspace", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := s.SetWorkspace("work")
	if !errors.Is(err, ErrWorkspaceNotRemembered) {
		t.Fatalf("SetWorkspace error = %v, want ErrWorkspaceNotRemembered", err)
	}
	if s.Workspace() != "work" {
		t.Fatalf("Workspace() = %q, want work", s.Workspace())
	}
}

func TestSetWorkspaceCreateFailureKeepsWorkspace(t *testing.T) {
	s := newTestStore(t)
	// A file where the workspace directory should go makes MkdirAll fail.
	if err := os.WriteFile(filepath.Join(s.BaseDir(), "blocked"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.SetWorkspace("blocked"); err == nil || errors.Is(err, ErrWorkspaceNotRemembered) {
		t.Fatalf("SetWorkspace error = %v, want a fatal error", err)
	}
	if s.Workspace() != "default" {
		t.Fatalf("Workspace() = %q, want default", s.Workspace())
	}
}

func TestListWorkspacesReportsReadError(t *testing.T) {
	s := newTestStore(t)
	if err := os.RemoveAll(s.BaseDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListWorkspaces(); err == nil {
		t.Fatal("ListWorkspaces on missing base dir succeeded, want error")
	}
}
