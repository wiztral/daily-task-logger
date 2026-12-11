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
