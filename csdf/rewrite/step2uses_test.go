package rewrite

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/google/go-cmp/cmp"
)

func TestStep2UsesAreTheBuiltinsAndEscapesOfEveryClause(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []step2Use
	}{
		"no clause holds the @ syntax (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   nil,
		},
		"a builtin in a ∃ body, an escape and a builtin in a state's body (representative value)": {
			source: `@startuml
state "A" as a {
  state "B" as b
  [*] --> b : @eq(n', 0)
}
[*] --> a
a --> a : e ; $x \@ 1 ; @exists(m : N) (@in(m, s))
state "done" as a_done
a --> a_done : tau ; @at(a, A)
a_done --> [*]
' CSDF-POST-MODE predicate
@enduml
`,
			want: []step2Use{
				{Line: 4, Construct: "@eq"},
				{Line: 7, Construct: `\@`},
				{Line: 7, Construct: "@exists"},
				{Line: 7, Construct: "@in"},
				{Line: 9, Construct: "@at"},
			},
		},
		"an escape of @ starting a conjunct, which the grammar of step 2 requires (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@x ∧ $y == 1 ∧ \\@z\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   []step2Use{{Line: 3, Construct: `\@`}},
		},
		"an escaped backslash before an @ that is text is no escape of @ (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $x == \"\\\\\" ∧ $y == '@'\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := csdf.ParseStep2("", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := step2Uses(tree)

			// Assert
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
