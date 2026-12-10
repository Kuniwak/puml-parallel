package animation

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestPlacedNamesAFalseConjunctByItsPlaceQuotingItAsDisplayed(t *testing.T) {
	tests := map[string]struct {
		steps []func(*Session) error
		enter string
		want  RefusedValuesError
	}{
		"a conjunct of the start edge's post": {
			enter: "[1, 0]",
			want: RefusedValuesError{
				Reason: "conjunct 1 of the post does not hold of these values: @EQ(X', 0)",
				Code:   "post_conjunct_false",
				Args:   map[string]string{"clause": "post", "index": "1", "conjunct": "@EQ(X', 0)"},
			},
		},
		"a variable the post keeps": {
			steps: []func(*Session) error{
				func(s *Session) error { _, err := s.EnterValues("[0, 0]"); return err },
				func(s *Session) error { return s.Select(0) },
			},
			enter: "[1, 2]",
			want: RefusedValuesError{
				Reason: "the post keeps y, which these values change",
				Code:   "kept_changed",
				Args:   map[string]string{"variable": "y"},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			s := newSession(t, displayedDiagram)
			for _, step := range tt.steps {
				if err := step(s); err != nil {
					t.Fatal(err)
				}
			}
			display, err := DisplayOf(s.Diagram(), core.Spelling(upper))
			if err != nil {
				t.Fatal(err)
			}
			_, refusal := s.EnterValues(tt.enter)

			// Execute
			got := display.Placed(s.Pending(), refusal)

			// Assert
			var refused *RefusedValuesError
			if !errors.As(got, &refused) {
				t.Fatalf("Placed() = %v, want a refusal", got)
			}
			if diff := cmp.Diff(tt.want, *refused, cmpIgnoreFalse); diff != "" {
				t.Errorf("Placed() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// cmpIgnoreFalse compares refusals but for the conjunct false they carry.
var cmpIgnoreFalse = cmpopts.IgnoreFields(RefusedValuesError{}, "False")

func TestPendingConjunctsAreTheConjunctsBehindTheLinesPendingGives(t *testing.T) {
	// Setup
	s := newSession(t, displayedDiagram)
	if _, err := s.EnterValues("[0, 0]"); err != nil {
		t.Fatal(err)
	}
	if err := s.Select(0); err != nil {
		t.Fatal(err)
	}
	display, err := DisplayOf(s.Diagram(), core.Spelling(upper))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	guard, frame := display.PendingConjuncts(s.Pending())

	// Assert
	lines, want := display.Pending(s.Pending())
	if diff := cmp.Diff(lines, ShownLines(guard)); diff != "" {
		t.Errorf("guard mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(want.RestLines, ShownLines(frame.Rest)); diff != "" {
		t.Errorf("post mismatch (-want +got):\n%s", diff)
	}
}

func TestPlacedRefusesNoLongerAConjunctNoLineShows(t *testing.T) {
	// Setup
	s := newSession(t, displayedDiagram)
	display, err := DisplayOf(s.Diagram(), core.Spelling(upper))
	if err != nil {
		t.Fatal(err)
	}
	refusal := &RefusedValuesError{Reason: "r", False: &FalseConjunct{Role: core.RoleGuard, Formula: clause.TextAtom("p")}}

	// Execute
	got := display.Placed(s.Pending(), refusal)

	// Assert
	var refused *RefusedValuesError
	if got == nil || errors.As(got, &refused) {
		t.Errorf("Placed() = %v, want an error that is no refusal", got)
	}
}

func TestDisplayEntersValuesRefusingThemNamedByThePlaceOfTheConjunctFalse(t *testing.T) {
	// Setup
	s := newSession(t, displayedDiagram)
	display, err := DisplayOf(s.Diagram(), core.Spelling(upper))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = display.EnterValues(s, "[1, 0]")

	// Assert
	var refused *RefusedValuesError
	if !errors.As(err, &refused) || refused.Code != "post_conjunct_false" {
		t.Errorf("EnterValues() = %v, want a refusal of code post_conjunct_false", err)
	}
}
