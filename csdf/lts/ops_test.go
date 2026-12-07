package lts_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
)

func seq(labels ...string) *lts.LTS {
	l := lts.New(0)
	for i, a := range labels {
		l.Add(i, a, i+1)
	}
	return l
}

func TestOperatorsAgreeWithTheirCSPLaws(t *testing.T) {
	cases := []struct {
		name      string
		got, want *lts.LTS
	}{
		{
			"hiding a turns a → b → STOP into b → STOP",
			lts.Hide(seq("a", "b"), func(l string) bool { return l == "a" }),
			seq("b"),
		},
		{
			"renaming a to c",
			mustRename(t, seq("a", "b"), func(l string) []string {
				if l == "a" {
					return []string{"c"}
				}
				return []string{l}
			}),
			seq("c", "b"),
		},
		{
			"a → b → STOP [|{b}|] b → STOP is a → b → STOP",
			lts.Parallel([]*lts.LTS{seq("a", "b"), seq("b")}, []func(string) bool{
				func(l string) bool { return l == "a" || l == "b" },
				func(l string) bool { return l == "b" },
			}),
			seq("a", "b"),
		},
		{
			"one-to-many renaming offers every image",
			mustRename(t, seq("a"), func(string) []string { return []string{"c", "d"} }),
			fork("c", "d"),
		},
		{
			"a → STOP [|{a, b}|] b → STOP deadlocks",
			lts.Parallel([]*lts.LTS{seq("a"), seq("b")}, []func(string) bool{
				func(l string) bool { return l == "a" || l == "b" },
				func(l string) bool { return l == "a" || l == "b" },
			}),
			lts.New(0),
		},
		{
			"hiding never hides ✓: (a → SKIP) \\ {a, ✓} is τ → SKIP",
			lts.Hide(seq("a", lts.Tick), func(string) bool { return true }),
			seq(lts.Tau, lts.Tick),
		},
		{
			"one side terminating alone may deadlock the other: (a → STOP □ SKIP) [|{a}|] a → SKIP",
			lts.Parallel([]*lts.LTS{orSkip(), seq("a", lts.Tick)}, []func(string) bool{isA, isA}),
			fork("a", lts.Tau),
		},
		{
			"✓ happens once every side has terminated: SKIP ||| b → SKIP is b → SKIP",
			lts.Parallel([]*lts.LTS{seq(lts.Tick), seq("b", lts.Tick)}, []func(string) bool{isA, func(l string) bool { return l == "b" }}),
			seq("b", lts.Tick),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			equal := ltsrefine.StableFailuresEqual(c.got, c.want)

			// Assert
			if !equal {
				t.Errorf("not stable-failures equivalent: %#v", c.got.Trans)
			}
		})
	}
}

// orSkip is a → STOP □ SKIP.
func orSkip() *lts.LTS {
	l := lts.New(0)
	l.Add(0, "a", 1)
	l.Add(0, lts.Tick, 2)
	return l
}

func isA(l string) bool { return l == "a" }

// fork offers each of labels once, then stops.
func fork(labels ...string) *lts.LTS {
	l := lts.New(0)
	for _, a := range labels {
		l.Add(0, a, 1)
	}
	return l
}

func mustRename(t *testing.T, l *lts.LTS, to func(string) []string) *lts.LTS {
	t.Helper()
	r, err := lts.Rename(l, to)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRenameRefusesALabelWithoutAnImage(t *testing.T) {
	// Setup
	l := seq("a", "b")

	// Execute
	_, err := lts.Rename(l, func(label string) []string {
		if label == "a" {
			return []string{"c"}
		}
		return nil
	})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "b") {
		t.Errorf("err = %v, want one naming b, which has no image", err)
	}
}
