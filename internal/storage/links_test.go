package storage

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadLinksMissingFile(t *testing.T) {
	s := newTestStore(t)
	got, err := s.LoadLinks()
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("LoadLinks on missing file = %#v, %v; want empty slice, nil", got, err)
	}
	if _, err := os.Stat(s.WorkspaceDir()); !os.IsNotExist(err) {
		t.Fatalf("LoadLinks created workspace dir (err=%v)", err)
	}
}

func TestSaveLoadLinksRoundTrip(t *testing.T) {
	s := newTestStore(t)
	want := []Link{
		{Title: "Docs", URL: "https://example.com/docs"},
		{Title: "Wiki (old)", URL: "https://e.x/wiki/Foo_(bar)"},
	}
	if err := s.SaveLinks(want); err != nil {
		t.Fatalf("SaveLinks: %v", err)
	}
	got, err := s.LoadLinks()
	if err != nil {
		t.Fatalf("LoadLinks: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", got, want)
	}
}

func TestLinksAreScopedToWorkspace(t *testing.T) {
	s := newTestStore(t)
	if err := s.SaveLinks([]Link{{Title: "a", URL: "u"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetWorkspace("other"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoadLinks(); err != nil || len(got) != 0 {
		t.Fatalf("LoadLinks in other workspace = %v, %v; want empty", got, err)
	}
	if err := s.SetWorkspace("default"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoadLinks(); err != nil || len(got) != 1 {
		t.Fatalf("LoadLinks back in default = %v, %v; want 1 link", got, err)
	}
}

func TestLinkNewTask(t *testing.T) {
	got := Link{Title: "Docs", URL: "https://example.com"}.NewTask()
	want := Task{Description: "Docs", URL: "https://example.com"}
	if got != want {
		t.Fatalf("NewTask = %+v, want %+v", got, want)
	}
}

func writeWorkspaceFile(t *testing.T, s *Store, name, content string) string {
	t.Helper()
	if err := os.MkdirAll(s.WorkspaceDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.WorkspaceDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadLinksIgnoresNotesAndWarnsOnMalformed(t *testing.T) {
	s := newTestStore(t)
	writeWorkspaceFile(t, s, "links.md", "# Work items\r\n\r\n"+
		"- [Docs](https://example.com/docs)\r\n"+
		"some note\r\n"+
		"- [broken link\r\n"+
		"  - [Esc \\[x\\]](https://e.x/a_(b))\r\n"+
		"- [Docs](https://example.com/docs)\r\n")
	links, warnings, err := s.ReadLinks()
	if err != nil {
		t.Fatal(err)
	}
	want := []Link{
		{Title: "Docs", URL: "https://example.com/docs"},
		{Title: "Esc [x]", URL: "https://e.x/a_(b)"},
		{Title: "Docs", URL: "https://example.com/docs"},
	}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("links:\n got %+v\nwant %+v", links, want)
	}
	if wantW := []string{"links.md:5: not a link"}; !reflect.DeepEqual(warnings, wantW) {
		t.Fatalf("warnings = %q, want %q", warnings, wantW)
	}
}

func TestAddLinkKeepsOtherLines(t *testing.T) {
	s := newTestStore(t)
	path := writeWorkspaceFile(t, s, "links.md", "# Notes\r\nkeep me\r\n- [A](https://a.x)")
	if err := s.AddLink(Link{Title: "B [1]", URL: "https://b.x"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Notes\r\nkeep me\r\n- [A](https://a.x)\r\n- [B \\[1\\]](https://b.x)\r\n"
	if string(data) != want {
		t.Fatalf("links.md = %q, want %q", data, want)
	}
}

func TestMigrateLinksFromJSON(t *testing.T) {
	s := newTestStore(t)
	jsonPath := writeWorkspaceFile(t, s, "links.json", `[{"title":"Docs","url":"https://example.com/docs"}]`)
	links, err := s.LoadLinks()
	if err != nil {
		t.Fatal(err)
	}
	if want := []Link{{Title: "Docs", URL: "https://example.com/docs"}}; !reflect.DeepEqual(links, want) {
		t.Fatalf("links = %+v, want %+v", links, want)
	}
	if _, err := os.Stat(jsonPath); !os.IsNotExist(err) {
		t.Fatalf("links.json still present (err=%v)", err)
	}
	if _, err := os.Stat(jsonPath + ".bak"); err != nil {
		t.Fatalf("links.json.bak missing: %v", err)
	}
	data, _ := os.ReadFile(s.LinksPath())
	if string(data) != "- [Docs](https://example.com/docs)\n" {
		t.Fatalf("links.md = %q", data)
	}
}

func TestMigrateLinksMarkdownWins(t *testing.T) {
	s := newTestStore(t)
	jsonPath := writeWorkspaceFile(t, s, "links.json", `[{"title":"Old","url":"https://old.x"}]`)
	writeWorkspaceFile(t, s, "links.md", "- [New](https://new.x)\n")
	links, err := s.LoadLinks()
	if err != nil || len(links) != 1 || links[0].Title != "New" {
		t.Fatalf("LoadLinks = %+v, %v; want only New", links, err)
	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("links.json was touched: %v", err)
	}
}

func TestMigrateLinksCorruptJSONWritesNothing(t *testing.T) {
	s := newTestStore(t)
	writeWorkspaceFile(t, s, "links.json", "{not json")
	if _, err := s.LoadLinks(); err == nil {
		t.Fatal("LoadLinks with corrupt links.json succeeded, want error")
	}
	if _, err := os.Stat(s.LinksPath()); !os.IsNotExist(err) {
		t.Fatalf("links.md was created (err=%v)", err)
	}
}

func TestEnsureLinksFileCreatesEmptyAndKeepsExisting(t *testing.T) {
	s := newTestStore(t)
	if err := s.EnsureLinksFile(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(s.LinksPath()); err != nil || len(data) != 0 {
		t.Fatalf("links.md = %q, %v; want empty file", data, err)
	}
	writeWorkspaceFile(t, s, "links.md", "x\n")
	if err := s.EnsureLinksFile(); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(s.LinksPath()); string(data) != "x\n" {
		t.Fatalf("existing links.md changed: %q", data)
	}
}
