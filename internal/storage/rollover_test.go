package storage

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRollOverCopiesUnfinishedTaskWithTimeReset(t *testing.T) {
	s := newTestStore(t)
	next := testDate.AddDate(0, 0, 1)
	existing := []Task{{Description: "already there", TimeMinutes: 5}}
	if err := s.SaveDay(next, existing); err != nil {
		t.Fatal(err)
	}

	task := Task{Description: "carry me", URL: "https://example.com", TimeMinutes: 30}
	if err := s.RollOver(testDate, task); err != nil {
		t.Fatalf("RollOver: %v", err)
	}
	got, err := s.LoadDay(next)
	if err != nil {
		t.Fatal(err)
	}
	want := append(existing, Task{Description: "carry me", URL: "https://example.com"})
	if !reflect.DeepEqual(got, want) {
		t.Errorf("next day:\n got %+v\nwant %+v", got, want)
	}
}

func TestRollOverRefusesDoneTask(t *testing.T) {
	s := newTestStore(t)
	err := s.RollOver(testDate, Task{Done: true, Description: "finished"})
	if !errors.Is(err, ErrTaskDone) {
		t.Fatalf("err = %v, want ErrTaskDone", err)
	}
	if _, err := os.Stat(s.FilePath(testDate.AddDate(0, 0, 1))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("next day's log was written (stat err %v)", err)
	}
}

func TestRollOverTwiceDoesNotDuplicate(t *testing.T) {
	s := newTestStore(t)
	task := Task{Description: "carry me", TimeMinutes: 10}
	if err := s.RollOver(testDate, task); err != nil {
		t.Fatalf("first RollOver: %v", err)
	}
	err := s.RollOver(testDate, task)
	if !errors.Is(err, ErrAlreadyRolledOver) {
		t.Fatalf("err = %v, want ErrAlreadyRolledOver", err)
	}
	if !strings.Contains(err.Error(), "already rolled over to") {
		t.Errorf("message %q does not name the day", err)
	}
	got, err := s.LoadDay(testDate.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("next day has %d tasks, want 1: %+v", len(got), got)
	}

	// The same description with a different URL is a different task.
	if err := s.RollOver(testDate, Task{Description: "carry me", URL: "https://x.y"}); err != nil {
		t.Errorf("RollOver with different URL: %v", err)
	}
}

func TestRollOverNeverOverwritesUnreadableLog(t *testing.T) {
	s := newTestStore(t)
	path := s.FilePath(testDate.AddDate(0, 0, 1))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	// A line longer than the scanner limit makes the log unreadable.
	unreadable := []byte("- [ ] " + strings.Repeat("x", 2*1024*1024) + "\n")
	if err := os.WriteFile(path, unreadable, 0o644); err != nil {
		t.Fatal(err)
	}

	err := s.RollOver(testDate, Task{Description: "carry me"})
	if err == nil || errors.Is(err, ErrTaskDone) || errors.Is(err, ErrAlreadyRolledOver) {
		t.Fatalf("err = %v, want the read error", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(unreadable) {
		t.Error("unreadable log was overwritten")
	}
}
