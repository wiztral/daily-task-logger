package storage

import (
	"errors"
	"fmt"
	"time"
)

// ErrTaskDone is returned by RollOver for a task that is already done.
var ErrTaskDone = errors.New("task is already done; only unfinished tasks are rolled over")

// ErrAlreadyRolledOver is wrapped by RollOver when the next day already has
// the task (same description and URL).
var ErrAlreadyRolledOver = errors.New("task was already rolled over")

// RollOver copies the unfinished task from the log for date to the end of
// the next day's log, not done and with its time reset. It returns
// ErrTaskDone for a done task and an error wrapping ErrAlreadyRolledOver if
// the next day already has the task. If the next day's log cannot be read,
// it returns that error and writes nothing.
func (s *Store) RollOver(date time.Time, task Task) error {
	if task.Done {
		return ErrTaskDone
	}

	next := date.AddDate(0, 0, 1)
	nextTasks, err := s.LoadDay(next)
	if err != nil {
		// Never overwrite a log we could not read.
		return err
	}
	for _, t := range nextTasks {
		if t.Description == task.Description && t.URL == task.URL {
			return fmt.Errorf("%w to %s", ErrAlreadyRolledOver, next.Format("Mon, Jan 2"))
		}
	}

	task.Done = false
	task.TimeMinutes = 0
	return s.SaveDay(next, append(nextTasks, task))
}
