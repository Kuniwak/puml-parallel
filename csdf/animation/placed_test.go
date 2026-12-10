package animation

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestPlacedNamesAFalseConjunctByItsPlaceQuotingItAsDisplayed(t *testing.T) {
	tests := map[string]struct {
		steps []string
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
			steps: []string{"[0, 0]", "select 0"},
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
				var err error
				if step == "select 0" {
					err = s.Select(0)
				} else {
					_, err = s.EnterValues(step)
				}
				if err != nil {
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
