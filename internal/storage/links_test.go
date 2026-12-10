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

func TestLoadLinksCorruptFile(t *testing.T) {
	s := newTestStore(t)
	if err := os.MkdirAll(s.WorkspaceDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.WorkspaceDir(), "links.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadLinks(); err == nil {
		t.Fatal("LoadLinks on corrupt file succeeded, want error")
	}
}

func TestAddLinkAppends(t *testing.T) {
	s := newTestStore(t)
	first := Link{Title: "Docs", URL: "https://example.com/docs"}
	second := Link{Title: "Wiki", URL: "https://example.com/wiki"}
	for _, l := range []Link{first, second} {
		if err := s.AddLink(l); err != nil {
			t.Fatalf("AddLink(%+v): %v", l, err)
		}
	}
	got, err := s.LoadLinks()
	if err != nil {
		t.Fatalf("LoadLinks: %v", err)
	}
	if want := []Link{first, second}; !reflect.DeepEqual(got, want) {
		t.Fatalf("after AddLink:\n got %+v\nwant %+v", got, want)
	}
}

func TestAddLinkDoesNotOverwriteUnreadableFile(t *testing.T) {
	s := newTestStore(t)
	if err := os.MkdirAll(s.WorkspaceDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(s.WorkspaceDir(), linksFile)
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.AddLink(Link{Title: "Docs", URL: "https://example.com"}); err == nil {
		t.Fatal("AddLink on corrupt links file: want error, got nil")
	}
	if data, _ := os.ReadFile(path); string(data) != "not json" {
		t.Fatalf("links file was overwritten: %q", data)
	}
}

func TestLinkNewTask(t *testing.T) {
	got := Link{Title: "Docs", URL: "https://example.com"}.NewTask()
	want := Task{Description: "Docs", URL: "https://example.com"}
	if got != want {
		t.Fatalf("NewTask = %+v, want %+v", got, want)
	}
}
