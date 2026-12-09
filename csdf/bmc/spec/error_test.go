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

// raisedAt is what CatchAll at where makes of what f panics with, or nil.
func raisedAt(where string, f func()) (err error) {
	defer CatchAll(&err, where)
	f()
	return nil
}

func TestCatchAllGivesBackEveryPanicAsAnErrorNamingWhere(t *testing.T) {
	cases := []struct {
		name string
		f    func()
		want string
		kind bool
	}{
		{"an Error", func() { throw(TypeError, "bad") }, "d.puml:3: TypeError: bad", true},
		{"a panic of Go", func() { var m map[string]int; m["a"] = 1 }, "d.puml:3: assignment to entry in nil map", false},
		{"a panic of a value", func() { panic(42) }, "d.puml:3: 42", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := raisedAt("d.puml:3", c.f)
			if err == nil || err.Error() != c.want {
				t.Fatalf("raised %v, want %s", err, c.want)
			}
			if got := IsKind(err, TypeError); got != c.kind {
				t.Errorf("IsKind(%v, TypeError) = %v, want %v", err, got, c.kind)
			}
		})
	}
}

func TestCatchAllLeavesTheErrorOfNoPanicNil(t *testing.T) {
	if err := raisedAt("d.puml:3", func() {}); err != nil {
		t.Errorf("raised %v of no panic", err)
	}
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

func TestKindNamedIsTheKindOfItsNameAndNoneOfAnotherName(t *testing.T) {
	// Execute
	known, okKnown := KindNamed("TypeError")
	_, okOther := KindNamed("NoSuchError")

	// Verify
	if known != TypeError || !okKnown {
		t.Errorf("KindNamed(TypeError) = %v, %t; want TypeError, true", known, okKnown)
	}
	if okOther {
		t.Error("KindNamed(NoSuchError) ok = true, want false")
	}
}
