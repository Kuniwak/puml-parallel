package animation

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFrameOfShouldSeparateTheUnchangedVariablesLeavingWhatAPostEmptiesInTheRest(t *testing.T) {
	// Setup
	c := post(t, `@empty(a') ∧ @eq(b', b) ∧ @eq(c, c') ∧ @eq(d', "on") ∧ @eq(e', f)`)

	// Execute
	got := FrameOf(c)

	// Assert
	want := Frame{Rest: `@empty(a') ∧ @eq(d', "on") ∧ @eq(e', f)`, RestLines: []string{"@empty(a')", `@eq(d', "on")`, "@eq(e', f)"}, Unchanged: []string{"b", "c"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FrameOf() mismatch (-want +got):\n%s", diff)
	}
}

func TestFrameOfShouldLeaveNoneWhenAllIsFrame(t *testing.T) {
	// Setup
	c := post(t, `@eq(a, a') ∧ @eq(b', b)`)

	// Execute
	got := FrameOf(c)

	// Assert
	want := Frame{Rest: "(none)", Unchanged: []string{"a", "b"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("FrameOf() mismatch (-want +got):\n%s", diff)
	}
}
