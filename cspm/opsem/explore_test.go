package opsem

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cspm"
	"github.com/google/go-cmp/cmp"
)

// transitions writes each transition of l as "src -label-> dst", src and
// dst the labels of the states, in the order Explore gives them.
func transitions(l *LTS) []string {
	var lines []string
	for _, t := range l.Trans {
		lines = append(lines, l.States[t.Src]+" -"+t.Label.String()+"-> "+l.States[t.Dst])
	}
	return lines
}

func explore(t *testing.T, source, name string) *LTS {
	t.Helper()
	script, err := cspm.Parse("", source)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	env, err := Load(script)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	l, err := env.Explore(name, 1000)
	if err != nil {
		t.Fatalf("Explore: %v", err)
	}
	return l
}

func TestExploreFollowsTheFiringRules(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []string
	}{
		"STOP does nothing": {
			source: "P = STOP",
			want:   nil,
		},
		"a prefix does its event, and a name what its definition does": {
			source: "channel a, b\nP = a -> b -> P",
			want:   []string{"P -a-> b -> P", "b -> P -b-> P"},
		},
		"SKIP terminates": {
			source: "channel a\nP = a -> SKIP",
			want:   []string{"P -a-> SKIP", "SKIP -✓-> ✓"},
		},
		"an internal choice moves by τ to either side": {
			source: "channel a, b\nP = a -> P |~| b -> P",
			want:   []string{"P -τ-> a -> P", "P -τ-> b -> P", "a -> P -a-> P", "b -> P -b-> P"},
		},
		"an external choice is resolved by a visible event or ✓, not by τ": {
			source: "channel a, b\nP = (a -> STOP |~| STOP) [] (b -> STOP [] SKIP)",
			want: []string{
				"P -b-> STOP", "P -τ-> STOP [] (b -> STOP [] SKIP)", "P -τ-> a -> STOP [] (b -> STOP [] SKIP)", "P -✓-> ✓",
				"STOP [] (b -> STOP [] SKIP) -b-> STOP", "STOP [] (b -> STOP [] SKIP) -✓-> ✓",
				"a -> STOP [] (b -> STOP [] SKIP) -a-> STOP", "a -> STOP [] (b -> STOP [] SKIP) -b-> STOP", "a -> STOP [] (b -> STOP [] SKIP) -✓-> ✓",
			},
		},
		"a sequential composition passes to its right by τ when its left terminates": {
			source: "channel a, b\nP = (a -> SKIP) ; b -> STOP",
			want:   []string{"P -a-> SKIP ; b -> STOP", "SKIP ; b -> STOP -τ-> b -> STOP", "b -> STOP -b-> STOP"},
		},
		"an interleaving takes the events of either side alone": {
			source: "channel a, b\nP = a -> STOP ||| b -> STOP",
			want: []string{
				"P -a-> STOP ||| b -> STOP", "P -b-> a -> STOP ||| STOP",
				"STOP ||| b -> STOP -b-> STOP ||| STOP", "a -> STOP ||| STOP -a-> STOP ||| STOP",
			},
		},
		"a parallel composition terminates once both sides have, a side terminating by τ": {
			source: "P = SKIP ||| SKIP",
			want: []string{
				"P -τ-> SKIP ||| ✓", "P -τ-> ✓ ||| SKIP",
				"SKIP ||| ✓ -τ-> ✓ ||| ✓", "✓ ||| SKIP -τ-> ✓ ||| ✓", "✓ ||| ✓ -✓-> ✓",
			},
		},
		"a generalised parallel synchronises on its set and interleaves the rest": {
			source: "channel a, b\nP = a -> b -> STOP [| {a} |] a -> STOP [] b -> STOP",
			want: []string{
				"P -a-> b -> STOP [| {a} |] STOP", "P -b-> a -> b -> STOP [| {a} |] STOP",
				"b -> STOP [| {a} |] STOP -b-> STOP [| {a} |] STOP",
			},
		},
		"an alphabetised parallel lets a side take only the events of its alphabet": {
			source: "channel a\nP = a -> STOP [{} || {a}] a -> STOP",
			want:   []string{"P -a-> a -> STOP [{} || {a}] STOP"},
		},
		"a hiding turns the events of its set into τ": {
			source: "channel a, b\nA = {| a |}\nP = a -> b -> SKIP \\ A",
			want:   []string{"P -τ-> b -> SKIP \\ A", "b -> SKIP \\ A -b-> SKIP \\ A", "SKIP \\ A -✓-> ✓"},
		},
		"a renaming relates an event to each it is renamed to, and keeps the others": {
			source: "channel a, b, c\nP = (a -> b -> STOP) [[ a <- b, a <- c ]]",
			want: []string{
				"P -b-> (b -> STOP)[[a <- b, a <- c]]", "P -c-> (b -> STOP)[[a <- b, a <- c]]",
				"(b -> STOP)[[a <- b, a <- c]] -b-> STOP[[a <- b, a <- c]]",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			l := explore(t, tt.source, "P")

			// Verify
			if diff := cmp.Diff(tt.want, transitions(l)); diff != "" {
				t.Errorf("Explore mismatch (-want +got):\n%s", diff)
			}
			if l.States[l.Init] != "P" {
				t.Errorf("Init = %q, want P", l.States[l.Init])
			}
		})
	}
}

func TestLoadAndExploreRefuseWhatHasNoMeaning(t *testing.T) {
	tests := map[string]struct {
		source string
		want   string
	}{
		"a name not defined": {
			source: "P = Q",
			want:   "opsem.Load: in the definition of P: Q is not defined, at line 1, col 5",
		},
		"an event not declared": {
			source: "P = a -> STOP",
			want:   "opsem.Load: in the definition of P: a is not a channel declared, at line 1, col 5",
		},
		"a set as a process": {
			source: "channel a\nA = {a}\nP = a -> A",
			want:   "opsem.Load: in the definition of P: A is a set, not a process, at line 3, col 10",
		},
		"a set to explore": {
			source: "channel a\nA = {a}\nP = A",
			want:   "opsem.Explore: P is a set, not a process",
		},
		"a process as a set": {
			source: "P = STOP \\ P",
			want:   "opsem.Load: in the definition of P: expected a set of events at line 1, col 5",
		},
		"a definition repeated": {
			source: "P = STOP\nP = SKIP",
			want:   "opsem.Load: P is defined twice, again at line 2, col 1",
		},
		"the first definition refused, of several": {
			source: "P = Q\nR = S",
			want:   "opsem.Load: in the definition of P: Q is not defined, at line 1, col 5",
		},
		"unguarded recursion": {
			source: "channel a\nP = P [] a -> STOP",
			want:   "opsem.Explore: P is defined by unguarded recursion",
		},
		"more states than the limit": {
			source: "channel a\nP = a -> (P ||| P)",
			want:   "opsem.Explore: P reaches more than 1000 states",
		},
		"a process not defined, to explore": {
			source: "channel a\nQ = STOP",
			want:   "opsem.Explore: P is not a process defined",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			script, err := cspm.Parse("", tt.source)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			// Exercise
			env, err := Load(script)
			if err == nil {
				_, err = env.Explore("P", 1000)
			}

			// Verify
			if err == nil {
				t.Fatal("want an error")
			}
			if err.Error() != tt.want {
				t.Errorf("error = %q, want %q", err, tt.want)
			}
		})
	}
}
