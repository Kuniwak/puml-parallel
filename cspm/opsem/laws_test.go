package opsem

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
)

// toLTS is l as csdf/lts has it, whose τ and ✓ Label.String writes.
func toLTS(l *LTS) *lts.LTS {
	out := lts.New(l.Init)
	for _, t := range l.Trans {
		out.Add(t.Src, t.Label.String(), t.Dst)
	}
	return out
}

// TestExploreKeepsTheLawsOfCSP checks the LTS Explore gives against laws of
// The Theory and Practice of Concurrency, in the stable failures model, or
// in the traces model where only that holds.
func TestExploreKeepsTheLawsOfCSP(t *testing.T) {
	const channels = "channel a, b, c\n"
	tests := map[string]struct {
		lhs, rhs string
		// failuresDiffer says the law holds in the traces model alone.
		failuresDiffer bool
	}{
		"[]-sym":                        {lhs: "a -> STOP [] b -> STOP", rhs: "b -> STOP [] a -> STOP"},
		"[]-unit":                       {lhs: "a -> STOP [] STOP", rhs: "a -> STOP"},
		"|~|-idem":                      {lhs: "a -> STOP |~| a -> STOP", rhs: "a -> STOP"},
		"|~| and [] differ in failures": {lhs: "a -> STOP |~| b -> STOP", rhs: "a -> STOP [] b -> STOP", failuresDiffer: true},
		"[]-step":                       {lhs: "a -> STOP [] a -> b -> STOP", rhs: "a -> (STOP |~| b -> STOP)"},
		";-unit-l":                      {lhs: "SKIP ; a -> STOP", rhs: "a -> STOP"},
		";-unit-r":                      {lhs: "a -> SKIP ; SKIP", rhs: "a -> SKIP"},
		";-zero-l":                      {lhs: "STOP ; a -> STOP", rhs: "STOP"},
		"|||-unit":                      {lhs: "a -> SKIP ||| SKIP", rhs: "a -> SKIP"},
		"|||-step":                      {lhs: "a -> STOP ||| b -> STOP", rhs: "a -> b -> STOP [] b -> a -> STOP"},
		"[|X|]-sync":                    {lhs: "a -> b -> STOP [| {a} |] a -> c -> STOP", rhs: "a -> (b -> c -> STOP [] c -> b -> STOP)"},
		"[|X|]-deadlock":                {lhs: "a -> STOP [| {a, b} |] b -> STOP", rhs: "STOP"},
		"[X||Y] as [|X∩Y|] with each side in its alphabet": {lhs: "a -> c -> STOP [{a, c} || {b, c}] b -> c -> STOP", rhs: "a -> c -> STOP [| {c} |] b -> c -> STOP"},
		"hide-step":                          {lhs: "a -> b -> STOP \\ {a}", rhs: "b -> STOP"},
		"hide-[] resolved by a hidden event": {lhs: "(a -> STOP [] b -> STOP) \\ {a}", rhs: "STOP |~| (STOP [] b -> STOP)"},
		"[]-SKIP: a process that can terminate may refuse every event (F4)": {lhs: "a -> SKIP [] SKIP", rhs: "(a -> SKIP [] SKIP) |~| SKIP"},
		"hide-SKIP":               {lhs: "SKIP \\ {a}", rhs: "SKIP"},
		"[[R]]-step, one to many": {lhs: "(a -> STOP) [[ a <- b, a <- c ]]", rhs: "b -> STOP [] c -> STOP"},
		"[[R]] keeps the events it does not rename": {lhs: "(b -> STOP) [[ a <- c ]]", rhs: "b -> STOP"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			script := channels + "L = " + tt.lhs + "\nR = " + tt.rhs + "\n"
			l, r := toLTS(explore(t, script, "L")), toLTS(explore(t, script, "R"))

			// Verify
			if !ltsrefine.TracesRefines(l, r) || !ltsrefine.TracesRefines(r, l) {
				t.Errorf("the traces of %s and of %s differ", tt.lhs, tt.rhs)
			}
			if got := ltsrefine.StableFailuresEqual(l, r); got == tt.failuresDiffer {
				t.Errorf("StableFailuresEqual(%s, %s) = %v, want %v", tt.lhs, tt.rhs, got, !tt.failuresDiffer)
			}
		})
	}
}
