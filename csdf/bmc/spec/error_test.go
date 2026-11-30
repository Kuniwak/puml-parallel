package spec

import (
	"errors"
	"testing"
)

func TestCatchGivesBackAnErrorRaisedAndLeavesOtherPanicsToGoOn(t *testing.T) {
	err := raised(func() { throw(ValueError, "x is %d", 1) })
	if err == nil || err.Error() != "ValueError: x is 1" {
		t.Errorf("raised %v, want ValueError: x is 1", err)
	}
	defer func() {
		if r := recover(); r != "other" {
			t.Errorf("recovered %v, want the panic other", r)
		}
	}()
	_ = raised(func() { panic("other") })
	t.Error("a panic with no Error was caught")
}

func TestIsKindTellsTheKindOfAnError(t *testing.T) {
	err := raised(func() { throw(Missing, "k") })
	if !IsKind(err, Missing) || IsKind(err, TypeError) || IsKind(errors.New("Missing: k"), Missing) {
		t.Errorf("IsKind told the kind of %v wrong", err)
	}
}
