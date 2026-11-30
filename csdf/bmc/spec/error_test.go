package spec

import (
	"errors"
	"testing"
)

func TestCatchGivesBackAnErrorRaised(t *testing.T) {
	err := raised(func() { throw(ValueError, "x is %d", 1) })
	if err == nil || err.Error() != "ValueError: x is 1" {
		t.Errorf("raised %v, want ValueError: x is 1", err)
	}
}

func TestCatchLeavesOtherPanicsToGoOn(t *testing.T) {
	defer func() {
		if r := recover(); r != "other" {
			t.Errorf("recovered %v, want the panic other", r)
		}
	}()
	_ = raised(func() { panic("other") })
	t.Error("a panic with no Error was caught")
}

func TestIsKindTellsTheKindOfAnError(t *testing.T) {
	missing := raised(func() { throw(KeyError, "k") })
	cases := []struct {
		name string
		err  error
		k    Kind
		want bool
	}{
		{"its kind", missing, KeyError, true},
		{"another kind", missing, TypeError, false},
		{"an error of no kind", errors.New("KeyError: k"), KeyError, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsKind(c.err, c.k); got != c.want {
				t.Errorf("IsKind(%v, %v) = %v, want %v", c.err, c.k, got, c.want)
			}
		})
	}
}
