package value

import "testing"

func TestTableGivesWhatWasPutUnderAnEqualList(t *testing.T) {
	var tb Table[string]
	tb.Put(State{Int(1), Set(str("a"), str("b"))}, "one")
	if got, ok := tb.Get(State{Int(1), Set(str("b"), str("a"))}); !ok || got != "one" {
		t.Errorf("Get of an equal list = %q, %v; want one, true", got, ok)
	}
	if _, ok := tb.Get(State{Bool(true), Set(str("a"), str("b"))}); ok {
		t.Error("Get of a list of another kind found it")
	}
}

func TestTableTellsApartListsOfOneHash(t *testing.T) {
	var tb Table[int]
	a, b := State{tupleOfHash(7, Int(1))}, State{tupleOfHash(7, Int(2))}
	tb.Put(a, 1)
	tb.Put(b, 2)
	if got, _ := tb.Get(b); got != 2 {
		t.Errorf("Get = %d, want 2", got)
	}
}
