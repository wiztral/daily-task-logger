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
