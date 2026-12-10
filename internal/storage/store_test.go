package storage

import (
	"os"
	"path/filepath"
	"reflect"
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
	if err := s.SaveTasks(testDate, want); err != nil {
		t.Fatalf("SaveTasks: %v", err)
	}
	got, err := s.LoadTasks(testDate)
	if err != nil {
		t.Fatalf("LoadTasks: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	s := newTestStore(t)
	got, err := s.LoadTasks(testDate)
	if err != nil || len(got) != 0 {
		t.Fatalf("LoadTasks on missing file = %v, %v", got, err)
	}
	if _, err := os.Stat(s.WorkspaceDir()); !os.IsNotExist(err) {
		t.Fatalf("read path created workspace dir (err=%v)", err)
	}
}

func TestAtomicWriteLeavesNoTempFiles(t *testing.T) {
	s := newTestStore(t)
	for i := 0; i < 3; i++ {
		if err := s.SaveTasks(testDate, []Task{{Description: "t"}}); err != nil {
			t.Fatalf("SaveTasks: %v", err)
		}
	}
	if err := SaveLinks(s.WorkspaceDir(), []Link{{Title: "a", URL: "b"}}); err != nil {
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
	links, err := LoadLinks(s.WorkspaceDir())
	if err != nil || len(links) != 1 || links[0].URL != "b" {
		t.Fatalf("LoadLinks = %v, %v", links, err)
	}
}

func TestWorkspaceNameValidation(t *testing.T) {
	s := newTestStore(t)
	bad := []string{"", "..", ".", "../x", "../../x", "a/b", `a\b`, "/abs", `C:\x`, "C:", ".hidden", " pad", "a\x00b"}
	for _, name := range bad {
		if err := s.SetWorkspace(name); err == nil {
			t.Errorf("SetWorkspace(%q) succeeded, want error", name)
		}
		if s.CurrentWorkspace != "default" {
			t.Fatalf("SetWorkspace(%q) changed workspace to %q", name, s.CurrentWorkspace)
		}
	}
	for _, name := range []string{"work", "my project", "a.b", "proj-2"} {
		if err := s.SetWorkspace(name); err != nil {
			t.Errorf("SetWorkspace(%q) = %v", name, err)
		}
	}
	if fi, err := os.Stat(filepath.Join(s.BaseDir, "proj-2")); err != nil || !fi.IsDir() {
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
	if s.CurrentWorkspace != "default" {
		t.Fatalf("CurrentWorkspace = %q, want default", s.CurrentWorkspace)
	}

	if err := s.SetWorkspace("work"); err != nil {
		t.Fatal(err)
	}
	s2, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s2.CurrentWorkspace != "work" {
		t.Fatalf("remembered workspace = %q, want work", s2.CurrentWorkspace)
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

	tasks, err := s.LoadTasks(testDate)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || !tasks[0].Done || tasks[0].TimeMinutes != 60 {
		t.Fatalf("tasks = %+v", tasks)
	}

	tasks[1].Done = true
	tasks = append(tasks, Task{Description: "third"})
	if err := s.SaveTasks(testDate, tasks); err != nil {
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
		"- [ ] third (Time: 0m)",
		"",
		"## Notes",
		"free text",
	}, "\n") + "\n"
	if string(got) != want {
		t.Fatalf("saved file:\n%s\nwant:\n%s", got, want)
	}

	// Deleting every task must not drop the notes.
	if err := s.SaveTasks(testDate, nil); err != nil {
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

	if _, err := NewStoreAt(dir); err != nil {
		t.Fatal(err)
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
