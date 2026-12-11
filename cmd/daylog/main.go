package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wiztral/daily-task-logger/internal/storage"
	"github.com/wiztral/daily-task-logger/internal/tui"
)

func main() {
	store, err := storage.NewStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing store: %v\n", err)
		os.Exit(1)
	}
	for _, w := range store.Warnings() {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}

	m := tui.NewModel(store)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
