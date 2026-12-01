package lts

import (
	"slices"
	"testing"
)

func TestStableFailuresEqual(t *testing.T) {
	// a → (b → STOP ⊓ c → STOP), with ⊓ as two τ steps
	internalAfter := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(1, Tau, 2)
		l.Add(1, Tau, 3)
		l.Add(2, "b", 4)
		l.Add(3, "c", 5)
		return l
	}
	// (a → b → STOP) ⊓ (a → c → STOP)
	internalBefore := func() *LTS {
		l := New(0)
		l.Add(0, Tau, 1)
		l.Add(0, Tau, 2)
		l.Add(1, "a", 3)
		l.Add(2, "a", 4)
		l.Add(3, "b", 5)
		l.Add(4, "c", 6)
		return l
	}
	// a → (b → STOP □ c → STOP)
	external := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(1, "b", 2)
		l.Add(1, "c", 3)
		return l
	}
	// a → b → STOP
	onlyB := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(1, "b", 2)
		return l
	}
	// a → b → STOP, where the state after a also has a τ self-loop: it is
	// never stable, so after a there is no stable failure
	diverging := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(1, Tau, 1)
		l.Add(1, "b", 2)
		return l
	}
	// a → STOP □ SKIP
	orSkip := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(0, Tick, 2)
		return l
	}
	// (a → STOP □ SKIP) ⊓ SKIP
	orSkipOrSkip := func() *LTS {
		l := New(0)
		l.Add(0, Tau, 1)
		l.Add(0, Tau, 2)
		l.Add(1, "a", 3)
		l.Add(1, Tick, 4)
		l.Add(2, Tick, 5)
		return l
	}
	cases := []struct {
		name string
		a, b *LTS
		want bool
	}{
		{"the law a → (P ⊓ Q) = (a → P) ⊓ (a → Q)", internalAfter(), internalBefore(), true},
		{"internal and external choice differ in failures", internalAfter(), external(), false},
		{"different traces differ", external(), onlyB(), false},
		{"a state that only diverges has no stable failure", diverging(), onlyB(), false},
		{"a process equals itself", external(), external(), true},
		{"a state that can terminate refuses every event but ✓ (F4)", orSkip(), orSkipOrSkip(), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got := StableFailuresEqual(c.a, c.b)

			// Assert
			if got != c.want {
				t.Errorf("StableFailuresEqual = %v, want %v", got, c.want)
			}
		})
	}
}

func TestRefines(t *testing.T) {
	// a → STOP □ b → STOP
	both := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		l.Add(0, "b", 2)
		return l
	}
	// a → STOP ⊓ b → STOP
	either := func() *LTS {
		l := New(0)
		l.Add(0, Tau, 1)
		l.Add(0, Tau, 2)
		l.Add(1, "a", 3)
		l.Add(2, "b", 4)
		return l
	}
	// a → STOP
	onlyA := func() *LTS {
		l := New(0)
		l.Add(0, "a", 1)
		return l
	}
	// STOP
	stop := func() *LTS { return New(0) }
	cases := []struct {
		name         string
		spec, impl   *LTS
		traces, fail bool
	}{
		{"a process refines itself", both(), both(), true, true},
		{"resolving an internal choice refines it", either(), onlyA(), true, true},
		{"an external choice refines the internal one", either(), both(), true, true},
		{"the internal choice refines the external one in traces only", both(), either(), true, false},
		{"fewer traces refine in traces, and refuse more", both(), onlyA(), true, false},
		{"more traces refine in neither", onlyA(), both(), false, false},
		{"STOP refines every process in traces", both(), stop(), true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			traces, fail := TracesRefines(c.spec, c.impl), StableFailuresRefines(c.spec, c.impl)

			// Assert
			if traces != c.traces || fail != c.fail {
				t.Errorf("TracesRefines = %v, StableFailuresRefines = %v, want %v, %v", traces, fail, c.traces, c.fail)
			}
		})
	}
}

func TestCheckTrace(t *testing.T) {
	// a → (τ → b → STOP)
	l := New(0)
	l.Add(0, "a", 1)
	l.Add(1, Tau, 2)
	l.Add(2, "b", 3)
	cases := []struct {
		name  string
		trace []string
		want  string
	}{
		{"the empty trace", nil, ""},
		{"a trace through a τ step", []string{"a", "b"}, ""},
		{"an event the process cannot take there", []string{"a", "a"}, "a, after [a], is no event of the process"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			err := l.CheckTrace(c.trace)

			// Assert
			if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}

func TestCheckRefusal(t *testing.T) {
	// (a → STOP □ b → STOP) ⊓ SKIP, after which a, b and ✓ may each be refused,
	// but not a and ✓ together nor b and ✓ together
	l := New(0)
	l.Add(0, Tau, 1)
	l.Add(0, Tau, 2)
	l.Add(1, "a", 3)
	l.Add(1, "b", 4)
	l.Add(2, Tick, 5)
	in := func(labels ...string) func(string) bool {
		return func(l string) bool { return slices.Contains(labels, l) }
	}
	cases := []struct {
		name    string
		trace   []string
		refuses func(string) bool
		want    string
	}{
		{"every event but ✓, where ✓ can happen", nil, in("a", "b"), ""},
		{"✓ where some stable state cannot terminate", nil, in(Tick), ""},
		{"no more than some stable state refuses", nil, in("a", Tick), "after [], the process refuses no set that refuses all of a, ✓"},
		{"everything after the end", []string{Tick}, in("a", "b", Tick), ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			err := l.CheckRefusal(c.trace, c.refuses)

			// Assert
			if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}
