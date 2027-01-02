package domain

import (
	"errors"
	"strings"
)

type Action struct {
	Name    string
	Version int64
	Reason  string
}

type Transition struct {
	From, To string
	Manager  bool
}

var transitions = map[string]Transition{
	"start":   {"OPEN", "IN_PROGRESS", false},
	"submit":  {"IN_PROGRESS", "IN_REVIEW", false},
	"correct": {"IN_REVIEW", "IN_PROGRESS", true},
	"approve": {"IN_REVIEW", "DONE", true},
}

func (a Action) Transition() (Transition, bool) {
	tr, ok := transitions[a.Name]
	if a.Name == "correct" {
		ok = strings.TrimSpace(a.Reason) != ""
	} else if a.Reason != "" {
		ok = false
	}
	return tr, ok && a.Version > 0
}

func (tr Transition) Allows(state string) bool { return tr.From == state }

var (
	ErrInvalidAction     = errors.New("invalid action")
	ErrForbidden         = errors.New("forbidden")
	ErrStaleVersion      = errors.New("stale version")
	ErrInvalidTransition = errors.New("invalid transition")
)

type Task struct {
	Status   string
	Version  int64
	Assignee int64
}

// Next checks a snapshot. The write must still compare the stored version.
func (t Task) Next(a Action, actor int64, manager bool) (string, error) {
	tr, ok := a.Transition()
	switch {
	case !ok:
		return "", ErrInvalidAction
	case tr.Manager && !manager, !tr.Manager && t.Assignee != actor:
		return "", ErrForbidden
	case t.Version != a.Version:
		return "", ErrStaleVersion
	case !tr.Allows(t.Status):
		return "", ErrInvalidTransition
	}
	return tr.To, nil
}
