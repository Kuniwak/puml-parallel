package csdf

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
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
state "done" as s_done
s --> s_done : tau ; n は 0 \n ; n == 0
s_done --> [*]
@enduml
`

// Switch prints the diagram as written in one representation, and the
// output is a diagram the tools read.
func TestSwitchPrintsTheDiagramInOneRepresentation(t *testing.T) {
	const head = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"
	const notes = "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put?x ; x は正 \\n ; x > 0\nend note\nnote as s\n  sync put : m(k) ; 真 \\n ; True\nend note\nnote as a\n  assume 止まる \\n stops\nend note\nnote as p\n  constrain get\nend note\n@enduml\n"
	// A block comment may continue a label onto later lines, an edge's or a
	// note directive's.
	const continuedEdge = head + "[*] --> s : a /' x\ny '/ \\n b /' z\nw '/\ns --> [*]\n@enduml\n"
	const continuedNotes = head + "[*] --> s\nnote as c\n  constrain e ; g /' a\n b '/ \\n ; h\nend note\nnote as y\n  sync e : m(k) ; 真 /' p\n q '/ \\n ; True\nend note\nnote as a\n  assume 止 /' x\n y '/ まる \\n stops\nend note\n@enduml\n"
	tests := map[string]struct {
		source, representation, want string
	}{
		"the example/ja": {
			source: switchSource, representation: "ja",
			want: `@startuml



' CSDF-HINT-UNCHANGED F = n
state "S" as s
s : n ; N
[*] --> s : n は 0
s --> s : put?x ; x は小さい /' why '/ ; n は増える
s --> s : get?x
state "done" as s_done
s --> s_done : tau ; n は 0
s_done --> [*]
@enduml
`,
		},
		"the example/python": {
			source: switchSource, representation: "python",
			want: `@startuml

' CSDF-POST-MODE next-state-func
' CSDF-LANGUAGE python 1

state "S" as s
s : n ; N
[*] --> s : [{'n': 0}]
s --> s : put?x ; x < 1 ; [{'n': n + 1}]
s --> s : get?x
state "done" as s_done
s --> s_done : tau ; n == 0
s_done --> [*]
@enduml
`,
		},
		"a clause written empty": {
			source:         head + "[*] --> s : \\n n0\ns --> s : e ; ; \\n ; g ; p\ns --> s : f \\n ; g\n@enduml\n",
			representation: "ja",
			want:           "@startuml\n\nstate \"S\" as s\n[*] --> s\ns --> s : e ; ;\ns --> s : f\n@enduml\n",
		},
		"the directives of a note/ja": {
			source: notes, representation: "ja",
			want: "@startuml\n\nnote as c\n  constrain put?x ; x は正\nend note\nnote as s\n  sync put : m(k) ; 真\nend note\nnote as a\n  assume 止まる\nend note\nnote as p\n  constrain get\nend note\n@enduml\n",
		},
		"the directives of a note/python": {
			source: notes, representation: "python",
			want: "@startuml\n\nnote as c\n  constrain put?x ; x > 0\nend note\nnote as s\n  sync put : m(k) ; True\nend note\nnote as a\n  assume stops\nend note\nnote as p\n  constrain get\nend note\n@enduml\n",
		},
		"a note directive cut where its segments are written": {
			source:         "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put /' a;b '/ ; g \\n ; h\nend note\n@enduml\n",
			representation: "python",
			want:           "@startuml\n\nnote as c\n  constrain put /' a;b '/ ; h\nend note\n@enduml\n",
		},
		"the lines an edge's label continues onto, blanked/ja": {
			source: continuedEdge, representation: "ja",
			want: "@startuml\n\nstate \"S\" as s\n[*] --> s : a /' x\ny '/\n\ns --> [*]\n@enduml\n",
		},
		"the lines an edge's label continues onto, blanked/python": {
			source: continuedEdge, representation: "python",
			want: "@startuml\n\nstate \"S\" as s\n[*] --> s : b /' z\nw '/\n\ns --> [*]\n@enduml\n",
		},
		"the lines an edge's label continues onto, blanked, of CRLF": {
			source: strings.ReplaceAll(continuedEdge, "\n", "\r\n"), representation: "python",
			want: strings.ReplaceAll("@startuml\n\nstate \"S\" as s\n[*] --> s : b /' z\nw '/\n\ns --> [*]\n@enduml\n", "\n", "\r\n"),
		},
		"the lines a note directive continues onto, blanked/ja": {
			source: continuedNotes, representation: "ja",
			want: "@startuml\n\nstate \"S\" as s\n[*] --> s\nnote as c\n  constrain e ; g /' a\n b '/\nend note\nnote as y\n  sync e : m(k) ; 真 /' p\n q '/\nend note\nnote as a\n  assume 止 /' x\n y '/ まる\nend note\n@enduml\n",
		},
		"the lines a note directive continues onto, blanked/python": {
			source: continuedNotes, representation: "python",
			want: "@startuml\n\nstate \"S\" as s\n[*] --> s\nnote as c\n  constrain e ; h\n\nend note\nnote as y\n  sync e : m(k) ; True\n\nend note\nnote as a\n  assume stops\n\nend note\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the source is the whole input.

			// Execute
			got, err := Switch("", strings.NewReader(tt.source), tt.representation)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
			if _, err := Parse("", strings.NewReader(got)); err != nil {
				t.Errorf("the output does not parse: %v", err)
			}

			// Teardown: no resources to release.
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
		"a note directive missing the representation": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja python\nnote as c\n  constrain put ; 真\nend note\n@enduml\n",
			name:    "python",
			wantErr: "csdf.Switch: the constrain put at line 4 writes no clause in the representation python",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the source is the whole input.

			// Execute
			_, err := Switch("", strings.NewReader(tt.source), tt.name)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}

			// Teardown: no resources to release.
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
			got, err := Switch("", bytes.NewReader(src), name)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Parse("", strings.NewReader(got)); err != nil {
				t.Errorf("the output does not parse: %v\n%s", err, got)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestSwitchDirectiveCountsColumnsWithoutTheCROfACRLF(t *testing.T) {
	const line = "' CSDF-HINT-UNCHANGED/python F = n\r"
	tests := map[string]struct {
		bodyCol int
		want    string
		wantErr string
	}{
		"its body, the CR kept":        {bodyCol: 30, want: "' CSDF-HINT-UNCHANGED F = n\r"},
		"the column of the CR refused": {bodyCol: 36, wantErr: "the line has no column 36"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := &cst.UnchangedSyntax{Pos: cst.Pos{Line: 1, Col: 1}, Directive: cst.Directive{Representation: "python", BodyCol: tt.bodyCol}}

			// Execute
			got, err := switchDirective(line, d, "python")

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("switchDirective() error = %v, want one telling %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("switchDirective() = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

// SwitchEach is the diagram in each representation it declares, in order,
// each as Switch prints it or Switch's refusal of it; nil of a diagram
// declaring none.
func TestSwitchEach(t *testing.T) {
	missingPython := "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n[*] --> s : n は 0\n@enduml\n"
	tests := map[string]struct {
		source    string
		wantNames []string
		wantErrs  []bool
		wantErr   bool
	}{
		"each representation":             {source: switchSource, wantNames: []string{"ja", "python"}, wantErrs: []bool{false, false}},
		"one refused, the others printed": {source: missingPython, wantNames: []string{"ja", "python"}, wantErrs: []bool{false, true}},
		"a diagram declaring none":        {source: "@startuml\n@enduml\n"},
		"a diagram that does not read":    {source: "@startuml\n' CSDF-REPRESENTATIONS ja\n@enduml\n", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := SwitchEach("", strings.NewReader(tt.source))

			// Assert
			var names []string
			var errs []bool
			for _, r := range got {
				names = append(names, r.Name)
				errs = append(errs, r.Err != nil)
				if want, _ := Switch("", strings.NewReader(tt.source), r.Name); r.Err == nil && r.Source != want {
					t.Errorf("%s: got %q, want Switch's %q", r.Name, r.Source, want)
				}
			}
			if (err != nil) != tt.wantErr || !cmp.Equal(names, tt.wantNames) || !cmp.Equal(errs, tt.wantErrs) {
				t.Errorf("got %v %v, %v; want %v %v, an error %v", names, errs, err, tt.wantNames, tt.wantErrs, tt.wantErr)
			}

			// Teardown: no resources to release.
		})
	}
}
