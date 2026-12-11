package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/google/go-cmp/cmp"
)

func TestRewriteRaisesAMarkerVersionTheGlueStillReads(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"an older version with a marker and a builtin (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; @eq(n', n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"the version the glue renders is left as it is (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a bound name of version 1 is written as a bound hole (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", $k, csdfbuiltin.Eq($n', $k))\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", ?k, csdfbuiltin.Eq($n', ?k))\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"what follows the version on its line stays (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0  \nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2  \nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"CRLF line endings are kept (representative value)": {
			source: "@startuml\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : @eq(n', n)\r\n' CSDF-POST-MODE predicate\r\n@enduml\r\n",
			want:   "@startuml\r\n' CSDF-LANGUAGE go 2\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : csdfbuiltin.Eq($n', $n)\r\n' CSDF-POST-MODE predicate\r\n@enduml\r\n",
		},
		"a clause written with an escape of Creole is found, and written back escaped": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : @eq(n', 0)\na --> a : e ; ; @eq(n', n) ∧ g($n ~** 2 ** 3)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\na --> a : e ; ; csdfbuiltin.Eq($n', $n) && g($n ~** 2 ** 3)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a guard of a directive, placed at the directive (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a\nnote as constraints\n  constrain E?k ; @in(k, m)\nend note\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a : csdfbuiltin.AnyValue($m', \"K ⇸ T\")\nnote as constraints\n  constrain E?k ; csdfbuiltin.In($k, $m)\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"0", "1", "2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRewriteRefusesWhatTheGlueCannotRewrite(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"a marker in a diagram recording no language (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) ∧ @eq(n', n')\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "records no language",
		},
		"another language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE python 1\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "records the language python, but the glue given reads go",
		},
		"a marker version the glue no longer reads (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "marker version 0",
		},
		"a post the glue cannot carry with its any_value (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $y \\@ 2\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "carried only by a glue of that language",
		},
		"a free variable of no type (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "the variable n of a has no type",
		},
		"a free variable of a type that does not parse": {
			source: "@startuml\nstate \"A\" as a\na : n ; (\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "the variable n of a:",
		},
		"a <<promote>> block whose title names no map": {
			source: "@startuml\nstate \"R\" as r {\n  r : c ; Nat\n  state \"jobs\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n}\n[*] --> r\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "names no map",
		},
		"a builtin applying a function of the environment to an argument, to be written by hand": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : @eq(n', 0)\na --> a : e ; ; @eq(n', next(n))\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "line 5: the eq applies the function next in an argument, which no construct holds: write it by hand as an atom of the glue's language calling next",
		},
		"a literal hole, to be written by hand": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : @eq(n', 0)\na --> a : e ; ; $n' == ${3}\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "line 5: the hole ${3} holds a literal, which no construct writes: write it by hand in the glue's language",
		},
		"an edge with no post whose label goes on past its line": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e /' a\n comment '/\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "goes on past its line",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"1"}, core.PostModePredicate)

			// Assert
			var r *rendering.Error
			if !errors.As(err, &r) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("want a *rendering.Error saying %q, got %v", tt.want, err)
			}
		})
	}
}

func TestRewriteWritesAConjunctionAsTheGluesAnd(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"a conjunction of atoms in a diagram recording no language (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n < 3 ∧ $n > 0 ; $n' == $n + 1\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n < 3 && $n > 0 ; $n' == $n + 1\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a conjunction beside a marker in a diagram recording the language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) ∧ $n > 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) && $n > 0\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"one atom is left as it is, the language recorded (boundary value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0 && $n' < 1\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0 && $n' < 1\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

// anyValueCases are diagrams whose posts leave variables free, and their
// rewrites.
var anyValueCases = map[string]struct{ source, want string }{
	"a post naming one of two variables (representative value)": {
		source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 ∧ $m' == 0\na --> a : e ; ; $n' == $n + 1\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 && $m' == 0\na --> a : e ; ; $n' == $n + 1 && csdfbuiltin.AnyValue($m', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"the variables of the target, not of the source (representative value)": {
		source: "@startuml\nstate \"A\" as a\nstate \"B\" as b\nb : n ; Nat\n[*] --> a\na --> b : e ; ; $n' == 0\nb --> a : f\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\nstate \"B\" as b\nb : n ; Nat\n[*] --> a\na --> b : e ; ; $n' == 0\nb --> a : f\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written (lower boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a\na --> a : e\na --> a : f ; $n > 0\na --> a : g ; $n > 1 ;\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : f ; $n > 0 ; csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : g ; $n > 1 ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: an event alone (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: one separator (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ;\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: two separators (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ;\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: a guard (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n > 0\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n > 0 ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: a guard and a separator (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n > 0 ;\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n > 0 ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: one separator and trailing spaces (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ;   \n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"no post written: two separators and trailing spaces (boundary value)": {
		source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ;  \n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"a map of a global diagram, which promotion keeps, gets none (representative value)": {
		source: "@startuml\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  r : c ; Nat\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n}\n[*] --> r\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  r : c ; Nat\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n}\n[*] --> r : csdfbuiltin.AnyValue($c', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"a variable named as a map, of a state no mode, gets one (boundary value)": {
		source: "@startuml\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n  state \"I\" as i\n  i : jobs ; Nat\n}\n[*] --> r\nr --> i : e\n' CSDF-POST-MODE predicate\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n  state \"I\" as i\n  i : jobs ; Nat\n}\n[*] --> r\nr --> i : e ; ; csdfbuiltin.AnyValue($jobs', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"the post mode next-state-func, whose post leaves none free (boundary value)": {
		source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : start($n')\n@enduml\n",
		want:   "@startuml\n' CSDF-LANGUAGE go 2\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : start($n')\n@enduml\n",
	},
}

func TestRewriteWritesAnAnyValueForEveryVariableAPostLeavesFree(t *testing.T) {
	for name, tt := range anyValueCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRewriteOfAnAnyValueRewriteIsItself(t *testing.T) {
	for name, tt := range anyValueCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			twice, err := rewrite.Rewrite(strings.NewReader(tt.want), gomarkers.Glue{}, []string{"2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, twice); d != "" {
				t.Errorf("the rewrite of the rewrite differs (-once +twice):\n%s", d)
			}
		})
	}
}

func TestRewriteRecordsTheModeGivenInADiagramRecordingNone(t *testing.T) {
	tests := map[string]struct {
		source string
		mode   core.PostMode
		want   string
	}{
		"a diagram recording no post mode (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n@enduml\n",
			mode:   core.PostModePredicate,
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a diagram recording no post mode in CRLF lines, given the line so ended (boundary value)": {
			source: "@startuml\r\n' CSDF-LANGUAGE go 2\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\r\n@enduml\r\n",
			mode:   core.PostModePredicate,
			want:   "@startuml\r\n' CSDF-LANGUAGE go 2\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\r\n' CSDF-POST-MODE predicate\r\n@enduml\r\n",
		},
		"a diagram recording no post mode, given next-state-func (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\n[*] --> a : Start()\n@enduml\n",
			mode:   core.PostModeNextStateFunc,
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\n[*] --> a : Start()\n' CSDF-POST-MODE next-state-func\n@enduml\n",
		},
		"a diagram recording predicate is left as it is (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n' CSDF-POST-MODE predicate\n@enduml\n",
			mode:   core.PostModePredicate,
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"a diagram recording next-state-func keeps it, given predicate (boundary value)": {
			source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : Start()\n@enduml\n",
			mode:   core.PostModePredicate,
			want:   "@startuml\n' CSDF-LANGUAGE go 2\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : Start()\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"2"}, tt.mode)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRewriteWritesAnAtomHoldingAnAccessHoleAsALetNamingTheHoleByTheAccessesLastName(t *testing.T) {
	tests := map[string]struct{ post, want string }{
		"a field of an entry (representative value)": {
			post: "g($n, ${m[k].prio})",
			want: "csdfbuiltin.Let(g($n, $prio), $prio, csdfbuiltin.Field(csdfbuiltin.Index($m, $k), \"prio\"))",
		},
		"an entry, named by its map renamed apart from it (boundary value)": {
			post: "g(${m[k]})",
			want: "csdfbuiltin.Let(g($m2), $m2, csdfbuiltin.Index($m, $k))",
		},
		"an access after the step, its hole primed (representative value)": {
			post: "g(${m'[k].prio})",
			want: "csdfbuiltin.Let(g($prio'), $prio', csdfbuiltin.Field(csdfbuiltin.Index($m', $k), \"prio\"))",
		},
		"a function of the environment, the language's call of it (representative value)": {
			post: "$n' == ${next(n)}",
			want: "$n' == next($n)",
		},
		"a function of the environment given an access, its argument a let's hole (boundary value)": {
			post: "g(${next(m[k])})",
			want: "csdfbuiltin.Let(g(next($m2)), $m2, csdfbuiltin.Index($m, $k))",
		},
		"a name another hole has, renamed apart (boundary value)": {
			post: "g($prio, ${m[k].prio})",
			want: "csdfbuiltin.Let(g($prio, $prio2), $prio2, csdfbuiltin.Field(csdfbuiltin.Index($m, $k), \"prio\"))",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : m ; K ⇸ T\na : k ; K\na : n ; Nat\na : prio ; Nat\n[*] --> a : " + tt.post + "\n' CSDF-POST-MODE predicate\n@enduml\n"

			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(source), gomarkers.Glue{}, []string{"0", "1", "2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, "[*] --> a : "+tt.want+" && ") {
				t.Errorf("Rewrite() = %q, want the post written %q", got, tt.want)
			}
		})
	}
}

func TestRewriteRecordsTheGluesLanguageInADiagramHoldingAClause(t *testing.T) {
	tests := map[string]struct {
		source string
		want   string
	}{
		"a clause holding no marker (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"no clause, events alone (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a\na --> a : e\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\n[*] --> a\na --> a : e\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(strings.NewReader(tt.source), gomarkers.Glue{}, []string{"2"}, core.PostModePredicate)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("(-want +got):\n%s", cmp.Diff(tt.want, got))
			}
		})
	}
}
