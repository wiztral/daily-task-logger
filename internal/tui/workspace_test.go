package tui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCycleWorkspaceWraps(t *testing.T) {
	m, s := newTestModel(t)
	for _, name := range []string{"alpha", "beta", "gamma"} {
		if err := os.MkdirAll(filepath.Join(s.BaseDir(), name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	m.switchWorkspace("alpha")

	steps := []struct {
		key  string
		want string
	}{
		{"[", "gamma"},
		{"]", "alpha"},
		{"]", "beta"},
		{"]", "default"}, // the start workspace stays in the cycle
		{"]", "gamma"},
		{"]", "alpha"},
	}
	for _, step := range steps {
		m = press(t, m, step.key)
		if m.Error != nil {
			t.Fatalf("%s: unexpected error: %v", step.key, m.Error)
		}
		if got := s.Workspace(); got != step.want {
			t.Fatalf("after %s: workspace = %q, want %q", step.key, got, step.want)
		}
	}
}

func TestCycleWorkspaceReturnsToDirlessCurrent(t *testing.T) {
	m, s := newTestModel(t)
	if err := os.MkdirAll(filepath.Join(s.BaseDir(), "work"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := s.Workspace()
	if _, err := os.Stat(s.WorkspaceDir()); !os.IsNotExist(err) {
		t.Fatalf("setup: current workspace %q dir should not exist (err=%v)", start, err)
	}

	m = press(t, m, "]")
	if m.Error != nil || s.Workspace() != "work" {
		t.Fatalf("first ]: workspace = %q err=%v, want work", s.Workspace(), m.Error)
	}
	m = press(t, m, "]")
	if m.Error != nil || s.Workspace() != start {
		t.Fatalf("second ]: workspace = %q err=%v, want %q", s.Workspace(), m.Error, start)
	}
}
