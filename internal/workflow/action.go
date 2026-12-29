package workflow

import "strings"

type Action struct {
	Name    string `json:"action"`
	Version int64  `json:"version"`
	Reason  string `json:"reason"`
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
