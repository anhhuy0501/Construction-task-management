package domain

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

func TestNext(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		action      Action
		actor       int64
		manager     bool
		want        string
		err         error
	}{
		{"start", "OPEN", Action{"start", 2, ""}, 1, false, "IN_PROGRESS", nil},
		{"submit", "IN_PROGRESS", Action{"submit", 2, ""}, 1, false, "IN_REVIEW", nil},
		{"approve", "IN_REVIEW", Action{"approve", 2, ""}, 2, true, "DONE", nil},
		{"correct", "IN_REVIEW", Action{"correct", 2, "repair"}, 2, true, "IN_PROGRESS", nil},
		{"reason before permission", "OPEN", Action{"correct", 1, " "}, 1, false, "", ErrInvalidAction},
		{"permission before version", "OPEN", Action{"approve", 1, ""}, 1, false, "", ErrForbidden},
		{"manager cannot start for assignee", "OPEN", Action{"start", 2, ""}, 2, true, "", ErrForbidden},
		{"version before state", "DONE", Action{"approve", 1, ""}, 2, true, "", ErrStaleVersion},
		{"invalid state", "DONE", Action{"approve", 2, ""}, 2, true, "", ErrInvalidTransition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := Task{Status: tc.state, Version: 2, Assignee: 1}
			got, err := task.Next(tc.action, tc.actor, tc.manager)
			if got != tc.want || err != tc.err {
				t.Fatalf("Next = %q, %v; want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
}
