package workflow

import "testing"

func TestTransitions(t *testing.T) {
	for _, tc := range []struct {
		name, from, to, reason string
		manager                bool
	}{
		{"start", "OPEN", "IN_PROGRESS", "", false},
		{"submit", "IN_PROGRESS", "IN_REVIEW", "", false},
		{"correct", "IN_REVIEW", "IN_PROGRESS", "Realign", true},
		{"approve", "IN_REVIEW", "DONE", "", true},
	} {
		for _, state := range []string{"OPEN", "IN_PROGRESS", "IN_REVIEW", "DONE"} {
			t.Run(tc.name+"/"+state, func(t *testing.T) {
				tr, ok := (Action{Name: tc.name, Version: 1, Reason: tc.reason}).Transition()
				if !ok || tr.Manager != tc.manager || tr.To != tc.to || tr.Allows(state) != (state == tc.from) {
					t.Fatal(tr, ok)
				}
			})
		}
	}
	for _, a := range []Action{{Name: "delete", Version: 1}, {Name: "start"}, {Name: "approve", Version: -1}, {Name: "correct", Version: 1, Reason: "  "}, {Name: "submit", Version: 2, Reason: "unexpected"}} {
		if _, ok := a.Transition(); ok {
			t.Errorf("accepted %+v", a)
		}
	}
}
