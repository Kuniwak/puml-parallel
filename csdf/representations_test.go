package csdf

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/google/go-cmp/cmp"
)

const twoRepresentations = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"

func TestParseReadsTheSegmentsOfALabel(t *testing.T) {
	tests := map[string]struct {
		edge string
		want []cst.SegmentSyntax
	}{
		"an edge": {
			edge: "s --> s : put?x ; x は小さい ; y は増える \\n ; x < 1 ; y2",
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 17}, Guard: &cst.ClauseSyntax{Text: "x は小さい"}, Post: &cst.ClauseSyntax{Text: "y は増える"}},
				{Pos: cst.Pos{Line: 4, Col: 35}, Guard: &cst.ClauseSyntax{Text: "x < 1"}, Post: &cst.ClauseSyntax{Text: "y2"}},
			},
		},
		"an edge whose first segment writes no clause": {
			edge: "s --> s : put?x \\n ; x < 1",
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 17}},
				{Pos: cst.Pos{Line: 4, Col: 17}, Guard: &cst.ClauseSyntax{Text: "x < 1"}},
			},
		},
		"a start edge": {
			edge: "[*] --> s : y は 0 \\n y0",
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 13}, Post: &cst.ClauseSyntax{Text: "y は 0"}},
				{Pos: cst.Pos{Line: 4, Col: 19}, Post: &cst.ClauseSyntax{Text: "y0"}},
			},
		},
		"a start edge with no post in its first representation": {
			edge: "[*] --> s : \\n y0",
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 13}, Post: &cst.ClauseSyntax{Text: ""}},
				{Pos: cst.Pos{Line: 4, Col: 13}, Post: &cst.ClauseSyntax{Text: "y0"}},
			},
		},
		"an end edge": {
			edge: "s --> [*] : y は 0 \\n y0",
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 13}, Guard: &cst.ClauseSyntax{Text: "y は 0"}},
				{Pos: cst.Pos{Line: 4, Col: 19}, Guard: &cst.ClauseSyntax{Text: "y0"}},
			},
		},
		"an escaped backslash before an n": {
			edge: `s --> s : put?x ; a\\n`,
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 17}, Guard: &cst.ClauseSyntax{Text: `a\n`}},
			},
		},
		"a separator in a block comment": {
			edge: `s --> s : put?x ; a /' \n '/ b`,
			want: []cst.SegmentSyntax{
				{Pos: cst.Pos{Line: 4, Col: 17}, Guard: &cst.ClauseSyntax{Text: "a  b"}},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+tt.edge+"\n@enduml\n"))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got []cst.SegmentSyntax
			if err := cst.Walk(tree.Body, func(e cst.Element) error {
				if l, ok := cst.LabelOf(e); ok {
					got = l.Segments
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			texts := func(ss []cst.SegmentSyntax) []cst.SegmentSyntax {
				out := []cst.SegmentSyntax{}
				for _, s := range ss {
					o := cst.SegmentSyntax{Pos: s.Pos}
					if s.Guard != nil {
						o.Guard = &cst.ClauseSyntax{Text: s.Guard.Text}
					}
					if s.Post != nil {
						o.Post = &cst.ClauseSyntax{Text: s.Post.Text}
					}
					out = append(out, o)
				}
				return out
			}
			if diff := cmp.Diff(texts(tt.want), texts(got)); diff != "" {
				t.Errorf("segments differ (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseRepresentationsRefuses(t *testing.T) {
	tests := map[string]struct {
		source  string
		wantErr string
	}{
		"a label with more segments than representations": {
			source:  twoRepresentations + "[*] --> s : a \\n b \\n c\n@enduml\n",
			wantErr: "the label at line 4 holds 3 segments, and the diagram declares 2 representations (ja, python)",
		},
		"a later segment of an edge not starting with ;": {
			source:  twoRepresentations + "s --> s : e ; a \\n b\n@enduml\n",
			wantErr: "expected ';' after the separator",
		},
		"one representation": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja\n@enduml\n",
			wantErr: "the CSDF-REPRESENTATIONS line at line 2: expected two names at least",
		},
		"a representation declared twice": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja ja\n@enduml\n",
			wantErr: "declares ja twice",
		},
		"a reserved name": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja true\n@enduml\n",
			wantErr: "the CSDF-REPRESENTATIONS line at line 2",
		},
		"a second CSDF-REPRESENTATIONS": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS ja py\n' CSDF-REPRESENTATIONS ja py\n@enduml\n",
			wantErr: "the CSDF-REPRESENTATIONS at line 3: the diagram declares its representations at line 2 already",
		},
		"a retired hint spelling in a representation": {
			source:  twoRepresentations + "' CSDF-UNCHANGED ja F = x\n@enduml\n",
			wantErr: "write CSDF-HINT-UNCHANGED",
		},
		"a directive naming no representation": {
			source:  twoRepresentations + "' CSDF-POST-MODE predicate\n@enduml\n",
			wantErr: "the CSDF-POST-MODE line at line 4 names predicate, which is no representation the diagram declares (ja, python)",
		},
		"a CSDF-HINT-UNCHANGED naming no representation": {
			source:  twoRepresentations + "' CSDF-HINT-UNCHANGED F = x\n@enduml\n",
			wantErr: "the CSDF-HINT-UNCHANGED line at line 4 names F",
		},
		"a directive naming a representation and nothing else": {
			source:  twoRepresentations + "' CSDF-HINT-UNCHANGED ja\n@enduml\n",
			wantErr: "the CSDF-HINT-UNCHANGED line at line 4 names ja and holds nothing after it",
		},
		"a CSDF-HINT-COPIES naming no representation": {
			source:  twoRepresentations + "' CSDF-HINT-COPIES F = x ← y\n@enduml\n",
			wantErr: "the CSDF-HINT-COPIES line at line 4 names F",
		},
		"a representation recording its post mode twice": {
			source:  twoRepresentations + "' CSDF-POST-MODE ja predicate\n' CSDF-POST-MODE ja predicate\n@enduml\n",
			wantErr: "the representation ja records its post mode at line 4 already",
		},
		"a separator of a note directive in a diagram declaring no representations": {
			source:  "@startuml\nnote as n\n  constrain put ; a \\n ; b\nend note\n@enduml\n",
			wantErr: "the constrain put at line 3 holds 2 segments, separated by \\n, and the diagram declares no representations",
		},
		"a note directive of more segments than representations": {
			source:  twoRepresentations + "note as n\n  assume a \\n b \\n c\nend note\n@enduml\n",
			wantErr: "the assume at line 5 holds 3 segments, and the diagram declares 2 representations (ja, python)",
		},
		"a later segment of a constrain not starting with ;": {
			source:  twoRepresentations + "note as n\n  constrain put ; a \\n b\nend note\n@enduml\n",
			wantErr: "expected ';' after the separator",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ParseRepresentations("", strings.NewReader(tt.source))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseRepresentationsReadsSegmentsOfUnlikeClauses(t *testing.T) {
	// Each representation writes its clauses as it will: the segments of a
	// label are held to no number of conjuncts.
	tests := map[string]struct{ body string }{
		"guards of an edge":     {body: "s --> s : e ; a ∧ b \\n ; c\n"},
		"posts of a start edge": {body: "[*] --> s : a ∧ b \\n c\n"},
		"guards of a sync":      {body: "note as n\n  sync put : m(k) ; a ∧ b \\n ; c\nend note\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ParseRepresentations("", strings.NewReader(twoRepresentations+tt.body+"@enduml\n"))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestParseRepresentationsReadsTheRepresentationADirectiveNames(t *testing.T) {
	// Execute
	tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+"' CSDF-POST-MODE python next-state-func\n' CSDF-LANGUAGE python python 1\n' CSDF-INPUTS ja c = F; 1\n' CSDF-HINT-UNCHANGED python F = x\n[*] --> s : a ∧ b \\n c\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []cst.Element{
		&cst.RepresentationsSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Names: []string{"ja", "python"}},
		&cst.StateSyntax{Pos: cst.Pos{Line: 3, Col: 1}, ID: "s", Label: "S"},
		&cst.PostModeSyntax{Pos: cst.Pos{Line: 4, Col: 1}, Directive: cst.Directive{Representation: "python", BodyCol: 25}, Mode: PostModeNextStateFunc},
		&cst.LanguageSyntax{Pos: cst.Pos{Line: 5, Col: 1}, Directive: cst.Directive{Representation: "python", BodyCol: 24}, Name: "python", Version: "1"},
		&cst.InputsSyntax{Pos: cst.Pos{Line: 6, Col: 1}, Directive: cst.Directive{Representation: "ja", BodyCol: 18}, Channel: "c", Function: "F", Positions: []int{1}},
		&cst.UnchangedSyntax{Pos: cst.Pos{Line: 7, Col: 1}, Directive: cst.Directive{Representation: "python", BodyCol: 30}, Text: "F = x"},
	}
	if diff := cmp.Diff(want, tree.Body[:len(want)]); diff != "" {
		t.Errorf("elements differ (-want +got):\n%s", diff)
	}
}

func TestParseReadsADirectiveAsBeforeInADiagramDeclaringNoRepresentations(t *testing.T) {
	// Execute
	tree, err := Parse("", strings.NewReader("@startuml\n' CSDF-POST-MODE predicate\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]cst.Element{&cst.PostModeSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{BodyCol: 18}, Mode: PostModePredicate}}, tree.Body); diff != "" {
		t.Errorf("elements differ (-want +got):\n%s", diff)
	}
}

func TestSyntaxTreeJSONOfRepresentationsReadsBack(t *testing.T) {
	// Setup
	tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+"' CSDF-POST-MODE python predicate\n[*] --> s : a \\n b\ns --> s : e ; g ; p \\n ; g2 ; p2\ns --> [*] : a \\n b\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	bs, err := cst.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	back, err := cst.ReadSyntaxTree(bytes.NewReader(bs))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"kind":"representations","line":2,"col":1,"names":["ja","python"]}`,
		`{"kind":"post_mode","line":4,"col":1,"representation":"python","body_col":25,"mode":"predicate"}`,
		`"segments":[{"line":6,"col":13,"guard":`,
	} {
		if !strings.Contains(string(bs), want) {
			t.Errorf("the JSON holds no %s: %s", want, bs)
		}
	}
	if cst.Representations(back) == nil || len(back.Body) != len(tree.Body) {
		t.Errorf("the tree read back differs: %s", bs)
	}
}

func TestParseTakesNoDeclarationOutsideTheTreeForOne(t *testing.T) {
	tests := map[string]string{
		"in a block comment": "@startuml\n/'\n' CSDF-REPRESENTATIONS ja python\n'/\nstate \"S\" as s\n[*] --> s\n@enduml\n",
		"in a note":          "@startuml\nnote as n\n' CSDF-REPRESENTATIONS ja python\nassume x\nend note\nstate \"S\" as s\n[*] --> s\n@enduml\n",
	}
	for name, source := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			tree, err := Parse("", strings.NewReader(source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if cst.Representations(tree) != nil {
				t.Errorf("want no representations, got %v", cst.Representations(tree))
			}
		})
	}
}

func TestParseRepresentationsReadsADeclarationInAStateBlock(t *testing.T) {
	// Execute
	tree, err := ParseRepresentations("", strings.NewReader("@startuml\nstate \"S\" as s {\n' CSDF-REPRESENTATIONS ja python\n}\n[*] --> s : a \\n b\n@enduml\n"))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"ja", "python"}, cst.Representations(tree)); diff != "" {
		t.Error(diff)
	}
}

func TestCheckOneRepresentationRefuses(t *testing.T) {
	tests := map[string]struct {
		element cst.Element
		wantErr string
	}{
		"a post mode naming a representation": {&cst.PostModeSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{Representation: "ja"}, Mode: PostModePredicate}, "names the representation ja"},
		"a language naming a representation":  {&cst.LanguageSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{Representation: "ja"}, Name: "python", Version: "1"}, "names the representation ja"},
		"inputs naming a representation":      {&cst.InputsSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{Representation: "ja"}, Channel: "c", Function: "F"}, "names the representation ja"},
		"unchanged naming a representation":   {&cst.UnchangedSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{Representation: "ja"}, Text: "F = x"}, "names the representation ja"},
		"copies naming a representation":      {&cst.CopiesSyntax{Pos: cst.Pos{Line: 2, Col: 1}, Directive: cst.Directive{Representation: "ja"}, Text: "F = x ← y"}, "names the representation ja"},
		"a note directive of segments":        {&cst.NoteSyntax{Lines: []cst.Element{&cst.AssumeSyntax{Pos: cst.Pos{Line: 3, Col: 3}, Segments: []cst.TextSegmentSyntax{{Text: "a"}, {Text: "b"}}}}}, "the assume at line 3 holds 2 segments"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree := &cst.SyntaxTree{Body: []cst.Element{tt.element}}

			// Execute
			err := CheckOneRepresentation(tree)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseRepresentationsReadsTheSegmentsOfANoteDirective(t *testing.T) {
	tests := map[string]struct {
		line string
		want []string
	}{
		"a constrain": {line: "constrain put?x ; x は小さい \\n ; x < 1", want: []string{"x は小さい", "x < 1"}},
		"a constrain whose first writes no guard": {line: "constrain put?x \\n ; x < 1", want: []string{"", "x < 1"}},
		"a sync":                                 {line: "sync put : m(k) ; 真 \\n ; True", want: []string{"真", "True"}},
		"an assume":                              {line: "assume 止まる \\n stops", want: []string{"止まる", "stops"}},
		"an escaped backslash separates nothing": {line: "assume a \\\\n b", want: []string{"a \\\\n b"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+"note as n\n  "+tt.line+"\nend note\n@enduml\n"))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, noteSegmentTexts(tree.Body[2].(*cst.NoteSyntax).Lines[0])); diff != "" {
				t.Errorf("segments differ (-want +got):\n%s", diff)
			}
		})
	}
}

// noteSegmentTexts is the guard or the text of each segment of the note
// directive e, "" for a guard not written.
func noteSegmentTexts(e cst.Element) []string {
	var segments []cst.SegmentSyntax
	switch e := e.(type) {
	case *cst.AssumeSyntax:
		var out []string
		for _, s := range e.Segments {
			out = append(out, s.Text)
		}
		return out
	case *cst.SyncSyntax:
		segments = e.Segments
	case *cst.ConstrainSyntax:
		segments = e.Segments
	}
	var out []string
	for _, s := range segments {
		text := ""
		if s.Guard != nil {
			text = s.Guard.Text
		}
		out = append(out, text)
	}
	return out
}

func TestSyntaxTreeJSONOfTheSegmentsOfANoteDirectiveReadsBack(t *testing.T) {
	// Each line ends on the next, past a block comment, and holds the segments
	// a and b.
	for _, line := range []string{"constrain put?x ; a /' c\n d '/ \\n ; b", "sync put : m(k) ; a /' c\n d '/ \\n ; b", "assume a /' c\n d '/ \\n b"} {
		t.Run(line, func(t *testing.T) {
			// Setup
			tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+"note as n\n  "+line+"\nend note\n@enduml\n"))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			bs, err := cst.MarshalSyntaxTree(tree)
			if err != nil {
				t.Fatal(err)
			}
			back, err := cst.ReadSyntaxTree(bytes.NewReader(bs))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var directive cst.Element
			for _, l := range back.Body[2].(*cst.NoteSyntax).Lines {
				if _, ok := cst.LabelOf(l); ok {
					directive = l
				}
			}
			if diff := cmp.Diff([]string{"a", "b"}, noteSegmentTexts(directive)); diff != "" {
				t.Errorf("segments read back differ (-want +got):\n%s\n%s", diff, bs)
			}
			if l, _ := cst.LabelOf(directive); l.Line != 5 || l.EndLine != 6 {
				t.Errorf("lines read back = %d to %d, want 5 to 6: %s", l.Line, l.EndLine, bs)
			}
		})
	}
}

func TestParseRepresentationsPlacesTheSegmentsOfANoteDirectiveWhereWritten(t *testing.T) {
	tests := map[string]struct {
		line                  string
		segments, guards      []cst.Pos
		wantLine, wantEndLine int
	}{
		"a block comment holding a ;": {
			line:     "constrain put /' a;b '/ ; g \\n ; h",
			segments: []cst.Pos{{Line: 5, Col: 27}, {Line: 5, Col: 31}},
			guards:   []cst.Pos{{Line: 5, Col: 29}, {Line: 5, Col: 36}},
			wantLine: 5, wantEndLine: 5,
		},
		"a block comment continuing onto a later line": {
			line:     "constrain e /' a\n b '/ ; g \\n ; h",
			segments: []cst.Pos{{Line: 6, Col: 7}, {Line: 6, Col: 11}},
			guards:   []cst.Pos{{Line: 6, Col: 9}, {Line: 6, Col: 16}},
			wantLine: 5, wantEndLine: 6,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the source is the whole input.

			// Execute
			tree, err := ParseRepresentations("", strings.NewReader(twoRepresentations+"note as n\n  "+tt.line+"\nend note\n@enduml\n"))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var c *cst.ConstrainSyntax
			for _, l := range tree.Body[2].(*cst.NoteSyntax).Lines {
				if l, ok := l.(*cst.ConstrainSyntax); ok {
					c = l
				}
			}
			var segments, guards []cst.Pos
			for _, s := range c.Segments {
				segments, guards = append(segments, s.Pos), append(guards, s.Guard.Pos)
			}
			if diff := cmp.Diff(tt.segments, segments); diff != "" {
				t.Errorf("segment positions differ (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.guards, guards); diff != "" {
				t.Errorf("guard positions differ (-want +got):\n%s", diff)
			}
			if c.Line != tt.wantLine || c.EndLine != tt.wantEndLine {
				t.Errorf("lines = %d to %d, want %d to %d", c.Line, c.EndLine, tt.wantLine, tt.wantEndLine)
			}

			// Teardown: no resources to release.
		})
	}
}

func TestElementsOfAreTheElementsOfAKindInStateBlocksTooInTheOrderWalked(t *testing.T) {
	// Setup
	tree, err := Parse("", strings.NewReader("@startuml\nstate \"A\" as a {\n  x : n ; N\n  [*] --> x : $n' == 0\n}\nb : m ; N\na --> b : go ; ; $m' == 1\n@enduml\n"))
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		lines func() []int
		want  []int
	}{
		"declarations, the one in a state block first": {lines: func() []int { return linesOf(cst.ElementsOf[*cst.StateVarSyntax](tree.Body)) }, want: []int{3, 6}},
		"edges":       {lines: func() []int { return linesOf(cst.ElementsOf[*cst.EdgeSyntax](tree.Body)) }, want: []int{7}},
		"a kind none": {lines: func() []int { return linesOf(cst.ElementsOf[*cst.EndEdgeSyntax](tree.Body)) }, want: nil},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tt.lines()

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ElementsOf() lines mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// linesOf are the lines of els.
func linesOf[E cst.Element](els []E) []int {
	var out []int
	for _, e := range els {
		out = append(out, e.Position().Line)
	}
	return out
}

func TestRefuseRepresentations(t *testing.T) {
	tests := map[string]struct {
		source   string
		wantLine int
	}{
		"a declaration":                          {source: "@startuml\n' CSDF-REPRESENTATIONS a b\n@enduml\n", wantLine: 2},
		"a declaration in what csdf cannot read": {source: "@startuml\nskinparam x {\n' CSDF-REPRESENTATIONS a b\n@enduml\n", wantLine: 3},
		"none":                                   {source: "@startuml\n' CSDF-LANGUAGE go 2\n@enduml\n"},
		"the marker inside a label":              {source: "@startuml\na --> b : ' CSDF-REPRESENTATIONS a b\n@enduml\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := RefuseRepresentations(strings.NewReader(tc.source))

			// Assert
			var pe *ParseError
			if tc.wantLine == 0 {
				if err != nil {
					t.Errorf("got %v, want none", err)
				}
				return
			}
			if !errors.As(err, &pe) || pe.Line != tc.wantLine || !strings.Contains(err.Error(), "csdfswitch -representation") {
				t.Errorf("got %v, want a refusal at line %d", err, tc.wantLine)
			}

			// Teardown: nothing to undo.
		})
	}
}
