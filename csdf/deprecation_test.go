package csdf

import (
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
		"an escape of @ starting a conjunct, which this release requires (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@x ∧ $y == 1 ∧ \\@z\n@enduml\n",
			want:   nil,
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

// keyedWarnings records each warning said, by its key.
type keyedWarnings struct{ said [][2]string }

func (k *keyedWarnings) Warn(key, message string) { k.said = append(k.said, [2]string{key, message}) }

func TestWarnDeprecatedSaysEachUseInOneFormAtTheFileAndLine(t *testing.T) {
	tests := map[string]struct {
		source string
		want   [][2]string
	}{
		"with the @ syntax (representative value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : @eq(n', 0) ∧ $x \\@ 1\n@enduml\n",
			want: [][2]string{
				{`\@`, `A.puml:3: the escape \@ is deprecated; a later major release reads it as the text \@: write @ unescaped where it does not start a conjunct, as csdflint -rewrite does (docs/NO_BUILTIN_SYNTAX.md)`},
				{"@eq", "A.puml:3: @eq is deprecated; a later major release refuses it: write the construct eq as the marker a glue spells for it, as csdflint -rewrite with that glue does (docs/NO_BUILTIN_SYNTAX.md)"},
			},
		},
		"without the @ syntax (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n@enduml\n",
		},
		"no diagram (lower boundary value)": {
			source: "a,b\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var w keyedWarnings

			// Execute
			WarnDeprecated(&w, "A.puml", tt.source)

			// Assert
			if d := cmp.Diff(tt.want, w.said); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}
