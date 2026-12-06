package csdf

import (
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

const switchSource = `@startuml
' CSDF-REPRESENTATIONS ja python
' CSDF-POST-MODE python next-state-func
' CSDF-LANGUAGE  python python 1
' CSDF-HINT-UNCHANGED ja F = n
state "S" as s
s : n ; N
[*] --> s : n は 0 \n [{'n': 0}]
s --> s : put?x ; x は小さい /' why '/ ; n は増える \n ; x < 1 ; [{'n': n + 1}]
s --> s : get?x
s --> [*] : n は 0 \n n == 0
@enduml
`

func TestSwitchPrintsTheDiagramInOneRepresentation(t *testing.T) {
	tests := map[string]string{
		"ja": `@startuml



' CSDF-HINT-UNCHANGED F = n
state "S" as s
s : n ; N
[*] --> s : n は 0
s --> s : put?x ; x は小さい /' why '/ ; n は増える
s --> s : get?x
s --> [*] : n は 0
@enduml
`,
		"python": `@startuml

' CSDF-POST-MODE next-state-func
' CSDF-LANGUAGE python 1

state "S" as s
s : n ; N
[*] --> s : [{'n': 0}]
s --> s : put?x ; x < 1 ; [{'n': n + 1}]
s --> s : get?x
s --> [*] : n == 0
@enduml
`,
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Switch("", switchSource, name, ones{})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
			if _, err := Parse("", got); err != nil {
				t.Errorf("the output does not parse: %v", err)
			}
		})
	}
}

func TestSwitchRefuses(t *testing.T) {
	tests := map[string]struct {
		source, name, wantErr string
	}{
		"a representation not declared": {
			source: switchSource, name: "lean",
			wantErr: "the diagram declares no representation lean (ja, python)",
		},
		"a diagram declaring none": {
			source: "@startuml\n@enduml\n", name: "ja",
			wantErr: "the diagram declares no representations",
		},
		"an edge with clauses missing the representation": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n[*] --> s : n は 0\n@enduml\n",
			name:    "python",
			wantErr: "csdf.Switch: the edge [*] --> s at line 4 writes no clause in the representation python",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Switch("", tt.source, tt.name, ones{})

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

// Each representation of the example of representations is a diagram the
// tools read.
func TestSwitchPrintsEachRepresentationOfTheExampleAsADiagram(t *testing.T) {
	// Setup
	src, err := os.ReadFile("../examples/csdfswitch/counter.puml")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ja", "python"} {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Switch("", string(src), name, ones{})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Parse("", got); err != nil {
				t.Errorf("the output does not parse: %v\n%s", err, got)
			}
		})
	}
}

// A block comment may continue a label onto later lines, an edge's or a
// note directive's.
func TestSwitchBlanksTheLinesALabelContinuesOnto(t *testing.T) {
	const head = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"
	tests := map[string]struct {
		source string
		want   map[string]string
	}{
		"an edge": {
			source: head + "[*] --> s : a /' x\ny '/ \\n b /' z\nw '/\ns --> [*]\n@enduml\n",
			want: map[string]string{
				"ja":     "@startuml\n\nstate \"S\" as s\n[*] --> s : a /' x\ny '/\n\ns --> [*]\n@enduml\n",
				"python": "@startuml\n\nstate \"S\" as s\n[*] --> s : b /' z\nw '/\n\ns --> [*]\n@enduml\n",
			},
		},
		"note directives": {
			source: head + "[*] --> s\nnote as c\n  constrain e ; g /' a\n b '/ \\n ; h\nend note\nnote as y\n  sync e : m(k) ; 真 /' p\n q '/ \\n ; True\nend note\nnote as a\n  assume 止 /' x\n y '/ まる \\n stops\nend note\n@enduml\n",
			want: map[string]string{
				"ja":     "@startuml\n\nstate \"S\" as s\n[*] --> s\nnote as c\n  constrain e ; g /' a\n b '/\nend note\nnote as y\n  sync e : m(k) ; 真 /' p\n q '/\nend note\nnote as a\n  assume 止 /' x\n y '/ まる\nend note\n@enduml\n",
				"python": "@startuml\n\nstate \"S\" as s\n[*] --> s\nnote as c\n  constrain e ; h\n\nend note\nnote as y\n  sync e : m(k) ; True\n\nend note\nnote as a\n  assume stops\n\nend note\n@enduml\n",
			},
		},
	}
	for name, tt := range tests {
		for representation, want := range tt.want {
			t.Run(name+"/"+representation, func(t *testing.T) {
				// Setup: the source is the whole input.

				// Execute
				got, err := Switch("", tt.source, representation, ones{})

				// Assert
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("(-want +got):\n%s", diff)
				}
				if _, err := Parse("", got); err != nil {
					t.Errorf("the output does not parse: %v", err)
				}

				// Teardown: no resources to release.
			})
		}
	}
}

func TestSwitchPrintsAClauseWrittenEmpty(t *testing.T) {
	// Setup
	source := "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n[*] --> s : \\n n0\ns --> s : e ; ; \\n ; g ; p\ns --> s : f \\n ; g\n@enduml\n"
	want := "@startuml\n\nstate \"S\" as s\n[*] --> s\ns --> s : e ; ;\ns --> s : f\n@enduml\n"

	// Execute
	got, err := Switch("", source, "ja", ones{})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestSwitchPrintsTheDirectivesOfANoteInOneRepresentation(t *testing.T) {
	// Setup
	source := "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put?x ; x は正 \\n ; x > 0\nend note\nnote as s\n  sync put : m(k) ; 真 \\n ; True\nend note\nnote as a\n  assume 止まる \\n stops\nend note\nnote as p\n  constrain get\nend note\n@enduml\n"
	tests := map[string]string{
		"ja":     "@startuml\n\nnote as c\n  constrain put?x ; x は正\nend note\nnote as s\n  sync put : m(k) ; 真\nend note\nnote as a\n  assume 止まる\nend note\nnote as p\n  constrain get\nend note\n@enduml\n",
		"python": "@startuml\n\nnote as c\n  constrain put?x ; x > 0\nend note\nnote as s\n  sync put : m(k) ; True\nend note\nnote as a\n  assume stops\nend note\nnote as p\n  constrain get\nend note\n@enduml\n",
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Switch("", source, name, ones{})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("diagram differs (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSwitchRefusesANoteDirectiveMissingTheRepresentation(t *testing.T) {
	// Execute
	_, err := Switch("", "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put ; 真\nend note\n@enduml\n", "python", ones{})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "csdf.Switch: the constrain put at line 4 writes no clause in the representation python") {
		t.Errorf("got %v, want a refusal naming the constrain", err)
	}
}

func TestSwitchCutsANoteDirectiveWhereItsSegmentsAreWritten(t *testing.T) {
	// Execute
	got, err := Switch("", "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put /' a;b '/ ; g \\n ; h\nend note\n@enduml\n", "python", ones{})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "@startuml\n\nnote as c\n  constrain put /' a;b '/ ; h\nend note\n@enduml\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ones reads every representation and counts one conjunct in every
// clause.
type ones struct{}

func (ones) Reads(string, *LanguageSyntax) error { return nil }
func (ones) Count(string, *LanguageSyntax, *ClauseSyntax, core.Role) (int, error) {
	return 1, nil
}
