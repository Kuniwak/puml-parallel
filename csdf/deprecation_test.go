package csdf

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDeprecatedUsesAreTheBuiltinsAndEscapesOfEveryClause(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []DeprecatedUse
	}{
		"no clause holds the @ syntax (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n@enduml\n",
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
a --> [*] : @at(a, A)
@enduml
`,
			want: []DeprecatedUse{
				{Line: 4, Construct: "@eq"},
				{Line: 7, Construct: `\@`},
				{Line: 7, Construct: "@exists"},
				{Line: 7, Construct: "@in"},
				{Line: 8, Construct: "@at"},
			},
		},
		"an escaped backslash before an @ that is text is no escape of @ (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $x == \"\\\\\" ∧ $y == '@'\n@enduml\n",
			want:   nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := Parse("", tt.source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got := DeprecatedUses(tree)

			// Assert
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestDeprecationWarnerWarnsOncePerConstructAcrossFiles(t *testing.T) {
	// Setup
	var b strings.Builder
	w := NewDeprecationWarner(&b)
	uses := []DeprecatedUse{{Line: 3, Construct: "@eq"}, {Line: 5, Construct: "@eq"}, {Line: 6, Construct: `\@`}}

	// Execute
	w.Warn("A.puml", uses)
	w.Warn("", []DeprecatedUse{{Line: 2, Construct: "@eq"}, {Line: 2, Construct: "@at"}})

	// Assert
	got := strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
	if len(got) != 3 {
		t.Fatalf("want 3 warnings, got %q", got)
	}
	for i, prefix := range []string{"Warning: A.puml:3: @eq is deprecated", "Warning: A.puml:6: the escape \\@ is deprecated", "Warning: line 2: @at is deprecated"} {
		if !strings.HasPrefix(got[i], prefix) {
			t.Errorf("want %q to start with %q", got[i], prefix)
		}
	}
}
