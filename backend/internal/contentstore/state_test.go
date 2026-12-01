package contentstore

import (
	"errors"
	"testing"
)

func TestTransitionTable(t *testing.T) {
	states := []State{StateNone, StateDraft, StateInReview, StatePublished, StateUnpublished, StateSuperseded}
	actions := []Action{ActionEdit, ActionSubmit, ActionReturn, ActionPublish, ActionUnpublish}

	valid := map[State]map[Action]State{
		StateNone:        {ActionEdit: StateDraft},
		StateDraft:       {ActionEdit: StateDraft, ActionSubmit: StateInReview},
		StateInReview:    {ActionReturn: StateDraft, ActionPublish: StatePublished},
		StatePublished:   {ActionEdit: StateDraft, ActionUnpublish: StateUnpublished},
		StateUnpublished: {ActionEdit: StateDraft},
	}
	for _, from := range states {
		for _, action := range actions {
			want, ok := valid[from][action]
			got, err := Transition(from, action)
			if ok {
				if err != nil || got != want {
					t.Errorf("Transition(%q, %s) = %q, %v; want %q", from, action, got, err, want)
				}
				continue
			}
			var inv *InvalidTransitionError
			if !errors.Is(err, ErrInvalidTransition) || !errors.As(err, &inv) {
				t.Errorf("Transition(%q, %s) err = %v; want invalid_transition", from, action, err)
				continue
			}
			if inv.From != from || inv.Action != action || got != from {
				t.Errorf("Transition(%q, %s) = %q, %+v; state must not change", from, action, got, inv)
			}
		}
	}
	if InvalidTransitionCode != "invalid_transition" || ErrInvalidTransition.Error() != "invalid_transition" {
		t.Error("the stable error code changed")
	}
}

// The spec's full cycle, step by step.
func TestTransitionFullCycle(t *testing.T) {
	s := StateNone
	for _, a := range []Action{ActionEdit, ActionSubmit, ActionPublish, ActionUnpublish} {
		var err error
		if s, err = Transition(s, a); err != nil {
			t.Fatalf("%s: %v", a, err)
		}
	}
	if s != StateUnpublished {
		t.Errorf("end state = %q", s)
	}
}

func TestDiffLines(t *testing.T) {
	got := diffLines("a\nb\nc\n", "a\nx\nc\nd\n")
	want := []DiffLine{{DiffSame, "a"}, {DiffRemoved, "b"}, {DiffAdded, "x"}, {DiffSame, "c"}, {DiffAdded, "d"}}
	if len(got) != len(want) {
		t.Fatalf("diff = %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("diff = %v; want %v", got, want)
		}
	}
}
