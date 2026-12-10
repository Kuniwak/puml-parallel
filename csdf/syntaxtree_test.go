package csdf

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/google/go-cmp/cmp"
)

// Every diagram of the corpus, plain or global, has a syntax tree.
func TestParseReadsEveryExample(t *testing.T) {
	paths, err := diagramtest.CorpusDiagrams("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ParseRepresentations("", bytes.NewReader(src)); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestParseReadsTheElementsWhereTheyAreWritten(t *testing.T) {
	tests := map[string]struct {
		source string
		want   []cst.Element
	}{
		"comments, pragmas, ignored regions and observations": {
			source: "@startuml\n' CSDF-IGNORE-BEGIN\n  title T\n' CSDF-IGNORE-END\n' CSDF-OBSERVE v = s0\n!include x.puml\nstate \"S\" as s0 /' why '/\n@enduml\n",
			want: []cst.Element{
				&cst.IgnoreSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Lines: []string{"  title T"}},
				&cst.ObserveSyntax{Pos: cst.Pos{Line: 5, Col: 1}, Name: "v", View: true, States: []string{"s0"}},
				&cst.PragmaSyntax{Pos: cst.Pos{Line: 6, Col: 1}, Name: "include", Arg: "x.puml"},
				&cst.StateSyntax{Pos: cst.Pos{Line: 7, Col: 1}, ID: "s0", Label: "S"},
				&cst.CommentSyntax{Pos: cst.Pos{Line: 7, Col: 17}, Text: " why ", Block: true},
			},
		},
		"an input function": {
			source: "@startuml\n' CSDF-INPUTS start = Jobs; 2, 1\n@enduml\n",
			want: []cst.Element{
				&cst.InputsSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{BodyCol: 15}, Channel: "start", Function: "Jobs", Positions: []int{2, 1}},
			},
		},
		"a line comment inside a note, among its lines": {
			source: "@startuml\nnote as n\n  ' first\n  assume x\n  ' last\nend note\n@enduml\n",
			want: []cst.Element{
				&cst.NoteSyntax{Pos: cst.Pos{Line: 2, Col: 1}, ID: "n", Lines: []cst.Element{
					&cst.CommentSyntax{Pos: cst.Pos{Line: 3, Col: 3}, Text: " first"},
					&cst.AssumeSyntax{Pos: cst.Pos{Line: 4, Col: 3}, Segments: []cst.TextSegmentSyntax{{Pos: cst.Pos{Line: 4, Col: 10}, Text: "x"}}, EndLine: 4},
					&cst.CommentSyntax{Pos: cst.Pos{Line: 5, Col: 3}, Text: " last"},
				}},
			},
		},
		"a note at a side of the diagram": {
			source: "@startuml\nnote top\n  for the reader\nend note\n@enduml\n",
			want: []cst.Element{
				&cst.NoteSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Side: "top", Lines: []cst.Element{
					&cst.ProseSyntax{Pos: cst.Pos{Line: 3, Col: 3}, Text: "for the reader"},
				}},
			},
		},
		"a note at a side of the diagram, its head ended by CRLF": {
			source: "@startuml\r\nnote top\r\n  for the reader\r\nend note\r\n@enduml\r\n",
			want: []cst.Element{
				&cst.NoteSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Side: "top", Lines: []cst.Element{
					&cst.ProseSyntax{Pos: cst.Pos{Line: 3, Col: 3}, Text: "for the reader"},
				}},
			},
		},
		"a column counted in code points": {
			source: "@startuml\n状態 --> 状態 : E\n@enduml\n",
			want: []cst.Element{
				&cst.EdgeSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Src: "状態", Dst: "状態", Event: cst.EventSyntax{Pos: cst.Pos{Line: 2, Col: 13}, Text: "E", Channel: "E"}, EndLine: 2},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			tree, err := Parse("", strings.NewReader(tt.source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, tree.Body); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// The JSON of the syntax tree of every diagram of the corpus reads back into a tree whose
// JSON is the same. It stays in csdf, not csdf/cst, because Parse gives its
// fixtures: the trees of the corpus.
func TestReadSyntaxTreeReadsBackEveryExample(t *testing.T) {
	paths, err := diagramtest.CorpusDiagrams("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			// Arrange
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			tree, err := ParseRepresentations(path, bytes.NewReader(src))
			if err != nil {
				t.Fatal(err)
			}
			want, err := cst.MarshalSyntaxTree(tree)
			if err != nil {
				t.Fatal(err)
			}

			// Act
			back, err := cst.ReadSyntaxTree(bytes.NewReader(want))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			got, err := cst.MarshalSyntaxTree(back)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), string(got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestPlainRefusesAGlobalDiagramWithTheHint(t *testing.T) {
	// Arrange
	tree, err := Parse("", strings.NewReader("@startuml\n!include x.puml\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Act
	_, err = Plain(tree)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "holds promotion directives") {
		t.Errorf("Plain() error = %v, want the promotion hint", err)
	}
}

// The hint is for a refusal of what a global diagram has; a mistake in a
// diagram that also holds directives is the refusal alone.
func TestPlainDoesNotHintAtAMistakeOfAGlobalDiagram(t *testing.T) {
	// Arrange
	tree, err := Parse("", strings.NewReader("@startuml\ns : x\n!include x.puml\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Act
	_, err = Plain(tree)

	// Assert
	var hinted *PromotionHintError
	if err == nil || errors.As(err, &hinted) {
		t.Errorf("Plain() error = %v, want a refusal of the variable without the hint", err)
	}
}

func TestHoldsDirectivesReadsTheSyntaxTree(t *testing.T) {
	tests := map[string]struct {
		source string
		want   bool
	}{
		"an !include":            {source: "@startuml\n!include x.puml\n@enduml\n", want: true},
		"a sync note":            {source: "@startuml\nnote as n\n  sync E : m(i)\nend note\n@enduml\n", want: true},
		"a <<promote>> block":    {source: "@startuml\nstate \"S\" as s {\n  state \"m : (i : I) ⇸ T\" as b <<promote>>\n}\n' CSDF-POST-MODE predicate\n@enduml\n", want: true},
		"an !include ignored":    {source: "@startuml\n' CSDF-IGNORE-BEGIN\n!include x.puml\n' CSDF-IGNORE-END\n@enduml\n", want: false},
		"a note for the picture": {source: "@startuml\nnote left of s\n  for the picture, sync\nend note\n@enduml\n", want: false},
		"a diagram without any":  {source: "@startuml\n[*] --> s\n@enduml\n", want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			tree, err := Parse("", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}
			got := HoldsDirectives(tree.Body)

			// Assert
			if got != tt.want {
				t.Errorf("HoldsDirectives() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNoteKindIsHowTheNoteIsWritten(t *testing.T) {
	// Arrange
	tree, err := Parse("", strings.NewReader("@startuml\n[*] --> a\nnote as n\n  x\nend note\nnote bottom\n  y\nend note\nnote left of a\n  z\nend note\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []cst.NoteKind{cst.NoteNamed, cst.NoteAtDiagramSide, cst.NoteOfState}

	// Act
	var got []cst.NoteKind
	for _, e := range tree.Body {
		if n, ok := e.(*cst.NoteSyntax); ok {
			got = append(got, n.Kind())
		}
	}

	// Assert
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestParseRecordsWhereADeclarationWritesItsNameAndTheLineItEndsOn(t *testing.T) {
	tests := map[string]struct {
		line        string
		wantName    cst.Pos
		wantEndLine int
	}{
		"on one line":                           {line: "s : x ; A", wantName: cst.Pos{Line: 3, Col: 5}, wantEndLine: 3},
		"a comment before its colon":            {line: "s /' c '/ : x ; A", wantName: cst.Pos{Line: 3, Col: 13}, wantEndLine: 3},
		"a comment running on before its colon": {line: "s /' c\nd '/ : x ; A", wantName: cst.Pos{Line: 4, Col: 8}, wantEndLine: 4},
		"a comment running on after its name":   {line: "s : x /' c\nd '/ ; A", wantName: cst.Pos{Line: 3, Col: 5}, wantEndLine: 4},
		"a name after a character before it":    {line: "s : é", wantName: cst.Pos{Line: 3, Col: 5}, wantEndLine: 3},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\nstate \"S\" as s\n" + tt.line + "\n[*] --> s\n@enduml\n"

			// Execute
			tree, err := Parse("", strings.NewReader(source))

			// Assert
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			v, ok := tree.Body[1].(*cst.StateVarSyntax)
			if !ok {
				t.Fatalf("the second element = %T, want a declaration", tree.Body[1])
			}
			if v.NamePos != tt.wantName || v.EndLine != tt.wantEndLine {
				t.Errorf("NamePos, EndLine = %+v, %d, want %+v, %d", v.NamePos, v.EndLine, tt.wantName, tt.wantEndLine)
			}
		})
	}
}
