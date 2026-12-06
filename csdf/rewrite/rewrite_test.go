package rewrite_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
	"github.com/google/go-cmp/cmp"
)

func TestRewriteRaisesAMarkerVersionTheGlueStillReads(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"an older version with a marker and a builtin (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; @eq(n', n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\na --> a : e ; ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"the version the glue renders is left as it is (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"a bound name of version 1 is written as a bound hole (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", $k, csdfbuiltin.Eq($n', $k))\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", ?k, csdfbuiltin.Eq($n', ?k))\n@enduml\n",
		},
		"what follows the version on its line stays (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0  \nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2  \nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"CRLF line endings are kept (representative value)": {
			source: "@startuml\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : @eq(n', n)\r\n@enduml\r\n",
			want:   "@startuml\r\n' CSDF-LANGUAGE go 2\r\nstate \"A\" as a\r\na : n ; Nat\r\n[*] --> a : csdfbuiltin.Eq($n', $n)\r\n@enduml\r\n",
		},
		"a guard of a directive, placed at the directive (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a\nnote as constraints\n  constrain E?k ; @in(k, m)\nend note\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : m ; K ⇸ T\n[*] --> a : csdfbuiltin.AnyValue($m', \"K ⇸ T\")\nnote as constraints\n  constrain E?k ; csdfbuiltin.In($k, $m)\nend note\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(tt.source, gomarkers.Glue{}, []string{"0", "1", "2"})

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
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) ∧ @eq(n', n')\n@enduml\n",
			want:   "records no language",
		},
		"another language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE python 1\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n@enduml\n",
			want:   "records the language python",
		},
		"a marker version the glue no longer reads (boundary value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 0\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n@enduml\n",
			want:   "marker version 0",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := rewrite.Rewrite(tt.source, gomarkers.Glue{}, []string{"1"})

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
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n < 3 ∧ $n > 0 ; $n' == $n + 1\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0\na --> a : e ; $n < 3 && $n > 0 ; $n' == $n + 1\n@enduml\n",
		},
		"a conjunction beside a marker in a diagram recording the language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) ∧ $n > 0\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Eq($n', $n) && $n > 0\n@enduml\n",
		},
		"one atom is left as it is (boundary value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0 && $n' < 1\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' == 0 && $n' < 1\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(tt.source, gomarkers.Glue{}, []string{"2"})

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

func TestRewriteWritesAnAnyValueForEveryVariableAPostLeavesFree(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"a post naming one of two variables (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 ∧ $m' == 0\na --> a : e ; ; $n' == $n + 1\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 && $m' == 0\na --> a : e ; ; $n' == $n + 1 && csdfbuiltin.AnyValue($m', \"Nat\")\n@enduml\n",
		},
		"the variables of the target, not of the source (representative value)": {
			source: "@startuml\nstate \"A\" as a\nstate \"B\" as b\nb : n ; Nat\n[*] --> a\na --> b : e ; ; $n' == 0\nb --> a : f\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\nstate \"B\" as b\nb : n ; Nat\n[*] --> a\na --> b : e ; ; $n' == 0\nb --> a : f\n@enduml\n",
		},
		"no post written (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a\na --> a : e\na --> a : f ; $n > 0\na --> a : g ; $n > 1 ;\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : e ; ; csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : f ; $n > 0 ; csdfbuiltin.AnyValue($n', \"Nat\")\na --> a : g ; $n > 1 ; csdfbuiltin.AnyValue($n', \"Nat\")\n@enduml\n",
		},
		"a map of a global diagram, which promotion keeps, gets none (representative value)": {
			source: "@startuml\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  r : c ; Nat\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n}\n[*] --> r\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"R\" as r {\n  r : jobs ; K ⇸ J\n  r : c ; Nat\n  state \"jobs : (k : K) ⇸ J\" as rJobs <<promote>> {\n    !include local/JOB.puml\n  }\n}\n[*] --> r : csdfbuiltin.AnyValue($c', \"Nat\")\n@enduml\n",
		},
		"the post mode next-state-func, whose post leaves none free (boundary value)": {
			source: "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : start($n')\n@enduml\n",
			want:   "@startuml\n' CSDF-POST-MODE next-state-func\nstate \"A\" as a\na : n ; Nat\n[*] --> a : start($n')\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := rewrite.Rewrite(tt.source, gomarkers.Glue{}, []string{"2"})
			if err != nil {
				t.Fatal(err)
			}
			twice, err := rewrite.Rewrite(got, gomarkers.Glue{}, []string{"2"})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
			if d := cmp.Diff(got, twice); d != "" {
				t.Errorf("the rewrite of the rewrite differs (-once +twice):\n%s", d)
			}
		})
	}
}

func TestRewriteRefusesAnAnyValueTheGlueCannotCarry(t *testing.T) {
	// Setup
	source := "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $y \\@ 2\n@enduml\n"

	// Execute
	_, err := rewrite.Rewrite(source, gomarkers.Glue{}, []string{"2"})

	// Assert
	var r *rendering.Error
	if !errors.As(err, &r) || !strings.Contains(err.Error(), "carried only by a glue of that language") {
		t.Errorf("want a *rendering.Error saying the glue cannot carry it, got %v", err)
	}
}

func TestRewriteRefusesAFreeVariableOfNoType(t *testing.T) {
	// Setup
	source := "@startuml\nstate \"A\" as a\na : n\n[*] --> a\n@enduml\n"

	// Execute
	_, err := rewrite.Rewrite(source, gomarkers.Glue{}, []string{"2"})

	// Assert
	var r *rendering.Error
	if !errors.As(err, &r) || !strings.Contains(err.Error(), "the variable n of a has no type") {
		t.Errorf("want a *rendering.Error naming n, got %v", err)
	}
}
