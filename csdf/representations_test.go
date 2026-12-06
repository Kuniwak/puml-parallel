package csdf

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

const twoRepresentations = "@startuml\n' CSDF-REPRESENTATIONS ja python\nstate \"S\" as s\n"

func TestParseReadsTheSegmentsOfALabel(t *testing.T) {
	tests := map[string]struct {
		edge string
		want []SegmentSyntax
	}{
		"an edge": {
			edge: "s --> s : put?x ; x は小さい ; y は増える \\n ; x < 1 ; y2",
			want: []SegmentSyntax{
				{Pos: Pos{4, 17}, Guard: &ClauseSyntax{Text: "x は小さい"}, Post: &ClauseSyntax{Text: "y は増える"}},
				{Pos: Pos{4, 35}, Guard: &ClauseSyntax{Text: "x < 1"}, Post: &ClauseSyntax{Text: "y2"}},
			},
		},
		"an edge whose first segment writes no clause": {
			edge: "s --> s : put?x \\n ; x < 1",
			want: []SegmentSyntax{
				{Pos: Pos{4, 17}},
				{Pos: Pos{4, 17}, Guard: &ClauseSyntax{Text: "x < 1"}},
			},
		},
		"a start edge": {
			edge: "[*] --> s : y は 0 \\n y0",
			want: []SegmentSyntax{
				{Pos: Pos{4, 13}, Post: &ClauseSyntax{Text: "y は 0"}},
				{Pos: Pos{4, 19}, Post: &ClauseSyntax{Text: "y0"}},
			},
		},
		"a start edge with no post in its first representation": {
			edge: "[*] --> s : \\n y0",
			want: []SegmentSyntax{
				{Pos: Pos{4, 13}, Post: &ClauseSyntax{Text: ""}},
				{Pos: Pos{4, 13}, Post: &ClauseSyntax{Text: "y0"}},
			},
		},
		"an end edge": {
			edge: "s --> [*] : y は 0 \\n y0",
			want: []SegmentSyntax{
				{Pos: Pos{4, 13}, Guard: &ClauseSyntax{Text: "y は 0"}},
				{Pos: Pos{4, 19}, Guard: &ClauseSyntax{Text: "y0"}},
			},
		},
		"an escaped backslash before an n": {
			edge: `s --> s : put?x ; a\\n`,
			want: []SegmentSyntax{
				{Pos: Pos{4, 17}, Guard: &ClauseSyntax{Text: `a\\n`}},
			},
		},
		"a separator in a block comment": {
			edge: `s --> s : put?x ; a /' \n '/ b`,
			want: []SegmentSyntax{
				{Pos: Pos{4, 17}, Guard: &ClauseSyntax{Text: "a  b"}},
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			tree, err := ParseRepresentations("", twoRepresentations+tt.edge+"\n@enduml\n")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got []SegmentSyntax
			if err := Walk(tree.Body, func(e Element) error {
				if l, ok := labelOf(e); ok {
					got = l.Segments
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			texts := func(ss []SegmentSyntax) []SegmentSyntax {
				out := []SegmentSyntax{}
				for _, s := range ss {
					o := SegmentSyntax{Pos: s.Pos}
					if s.Guard != nil {
						o.Guard = &ClauseSyntax{Text: s.Guard.Text}
					}
					if s.Post != nil {
						o.Post = &ClauseSyntax{Text: s.Post.Text}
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
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ParseRepresentations("", tt.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseRepresentationsReadsTheRepresentationADirectiveNames(t *testing.T) {
	// Execute
	tree, err := ParseRepresentations("", twoRepresentations+"' CSDF-POST-MODE python next-state-func\n' CSDF-LANGUAGE python python 1\n' CSDF-INPUTS ja c = F; 1\n' CSDF-HINT-UNCHANGED python F = x\n[*] --> s : a ∧ b \\n c\n@enduml\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []Element{
		&RepresentationsSyntax{Pos: Pos{2, 1}, Names: []string{"ja", "python"}},
		&StateSyntax{Pos: Pos{3, 1}, ID: "s", Label: "S"},
		&PostModeSyntax{Pos: Pos{4, 1}, Directive: Directive{Representation: "python", BodyCol: 25}, Mode: PostModeNextStateFunc},
		&LanguageSyntax{Pos: Pos{5, 1}, Directive: Directive{Representation: "python", BodyCol: 24}, Name: "python", Version: "1"},
		&InputsSyntax{Pos: Pos{6, 1}, Directive: Directive{Representation: "ja", BodyCol: 18}, Channel: "c", Function: "F", Positions: []int{1}},
		&UnchangedSyntax{Pos: Pos{7, 1}, Directive: Directive{Representation: "python", BodyCol: 30}, Text: "F = x"},
	}
	if diff := cmp.Diff(want, tree.Body[:len(want)]); diff != "" {
		t.Errorf("elements differ (-want +got):\n%s", diff)
	}
}

func TestParseRefusesADiagramDeclaringRepresentations(t *testing.T) {
	// Execute
	_, err := Parse("", twoRepresentations+"@enduml\n")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the diagram declares representations at line 2 (' CSDF-REPRESENTATIONS); print one by csdfswitch -representation NAME") {
		t.Errorf("got %v, want a refusal naming csdfswitch", err)
	}
}

func TestParseRefusesASeparatorInADiagramDeclaringNoRepresentations(t *testing.T) {
	// Execute
	_, err := Parse("", "@startuml\nstate \"S\" as s\n[*] --> s : a \\n b\n@enduml\n")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the label at line 3 holds 2 segments, separated by \\n, and the diagram declares no representations") {
		t.Errorf("got %v, want a refusal of the separator", err)
	}
}

func TestParseReadsADirectiveAsBeforeInADiagramDeclaringNoRepresentations(t *testing.T) {
	// Execute
	tree, err := Parse("", "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]Element{&PostModeSyntax{Pos: Pos{2, 1}, Directive: Directive{BodyCol: 18}, Mode: PostModePredicate}}, tree.Body); diff != "" {
		t.Errorf("elements differ (-want +got):\n%s", diff)
	}
}

func TestSyntaxTreeJSONOfRepresentationsReadsBack(t *testing.T) {
	// Setup
	tree, err := ParseRepresentations("", twoRepresentations+"' CSDF-POST-MODE python predicate\n[*] --> s : a \\n b\ns --> s : e ; g ; p \\n ; g2 ; p2\ns --> [*] : a \\n b\n@enduml\n")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	bs, err := MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	back, err := UnmarshalSyntaxTree(bs)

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
	if Representations(back) == nil || len(back.Body) != len(tree.Body) {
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
			tree, err := Parse("", source)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if Representations(tree) != nil {
				t.Errorf("want no representations, got %v", Representations(tree))
			}
		})
	}
}

func TestParseRepresentationsReadsADeclarationInAStateBlock(t *testing.T) {
	// Execute
	tree, err := ParseRepresentations("", "@startuml\nstate \"S\" as s {\n' CSDF-REPRESENTATIONS ja python\n}\n[*] --> s : a \\n b\n@enduml\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"ja", "python"}, Representations(tree)); diff != "" {
		t.Error(diff)
	}
}

func TestCheckOneRepresentationRefusesADirectiveNamingARepresentation(t *testing.T) {
	tests := map[string]Element{
		"a post mode": &PostModeSyntax{Pos: Pos{2, 1}, Directive: Directive{Representation: "ja"}, Mode: PostModePredicate},
		"a language":  &LanguageSyntax{Pos: Pos{2, 1}, Directive: Directive{Representation: "ja"}, Name: "python", Version: "1"},
		"inputs":      &InputsSyntax{Pos: Pos{2, 1}, Directive: Directive{Representation: "ja"}, Channel: "c", Function: "F"},
		"unchanged":   &UnchangedSyntax{Pos: Pos{2, 1}, Directive: Directive{Representation: "ja"}, Text: "F = x"},
		"copies":      &CopiesSyntax{Pos: Pos{2, 1}, Directive: Directive{Representation: "ja"}, Text: "F = x ← y"},
	}
	for name, e := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree := &SyntaxTree{Body: []Element{e}}

			// Execute
			err := CheckOneRepresentation(tree)

			// Assert
			if err == nil || !strings.Contains(err.Error(), "names the representation ja") {
				t.Errorf("got %v, want a refusal of the representation named", err)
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
			tree, err := ParseRepresentations("", twoRepresentations+"note as n\n  "+tt.line+"\nend note\n@enduml\n")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, noteSegmentTexts(tree.Body[2].(*NoteSyntax).Lines[0])); diff != "" {
				t.Errorf("segments differ (-want +got):\n%s", diff)
			}
		})
	}
}

// noteSegmentTexts is the guard or the text of each segment of the note
// directive e, "" for a guard not written.
func noteSegmentTexts(e Element) []string {
	var segments []SegmentSyntax
	switch e := e.(type) {
	case *AssumeSyntax:
		var out []string
		for _, s := range e.Segments {
			out = append(out, s.Text)
		}
		return out
	case *SyncSyntax:
		segments = e.Segments
	case *ConstrainSyntax:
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

func TestParseRefusesTheSegmentsOfANoteDirective(t *testing.T) {
	tests := map[string]struct {
		source, wantErr string
	}{
		"a separator in a diagram declaring no representations": {
			source:  "@startuml\nnote as n\n  constrain put ; a \\n ; b\nend note\n@enduml\n",
			wantErr: "the constrain put at line 3 holds 2 segments, separated by \\n, and the diagram declares no representations",
		},
		"more segments than representations": {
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
			_, err := ParseRepresentations("", tt.source)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestSyntaxTreeJSONOfTheSegmentsOfANoteDirectiveReadsBack(t *testing.T) {
	// Each line ends on the next, past a block comment, and holds the segments
	// a and b.
	for _, line := range []string{"constrain put?x ; a /' c\n d '/ \\n ; b", "sync put : m(k) ; a /' c\n d '/ \\n ; b", "assume a /' c\n d '/ \\n b"} {
		t.Run(line, func(t *testing.T) {
			// Setup
			tree, err := ParseRepresentations("", twoRepresentations+"note as n\n  "+line+"\nend note\n@enduml\n")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			bs, err := MarshalSyntaxTree(tree)
			if err != nil {
				t.Fatal(err)
			}
			back, err := UnmarshalSyntaxTree(bs)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var directive Element
			for _, l := range back.Body[2].(*NoteSyntax).Lines {
				if _, ok := labelOf(l); ok {
					directive = l
				}
			}
			if diff := cmp.Diff([]string{"a", "b"}, noteSegmentTexts(directive)); diff != "" {
				t.Errorf("segments read back differ (-want +got):\n%s\n%s", diff, bs)
			}
			if l, _ := labelOf(directive); l.Line != 5 || l.EndLine != 6 {
				t.Errorf("lines read back = %d to %d, want 5 to 6: %s", l.Line, l.EndLine, bs)
			}
		})
	}
}

func TestParseRepresentationsPlacesTheSegmentsOfANoteDirectiveWhereWritten(t *testing.T) {
	tests := map[string]struct {
		line                  string
		segments, guards      []Pos
		wantLine, wantEndLine int
	}{
		"a block comment holding a ;": {
			line:     "constrain put /' a;b '/ ; g \\n ; h",
			segments: []Pos{{5, 27}, {5, 31}},
			guards:   []Pos{{5, 29}, {5, 36}},
			wantLine: 5, wantEndLine: 5,
		},
		"a block comment continuing onto a later line": {
			line:     "constrain e /' a\n b '/ ; g \\n ; h",
			segments: []Pos{{6, 7}, {6, 11}},
			guards:   []Pos{{6, 9}, {6, 16}},
			wantLine: 5, wantEndLine: 6,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the source is the whole input.

			// Execute
			tree, err := ParseRepresentations("", twoRepresentations+"note as n\n  "+tt.line+"\nend note\n@enduml\n")

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var c *ConstrainSyntax
			for _, l := range tree.Body[2].(*NoteSyntax).Lines {
				if l, ok := l.(*ConstrainSyntax); ok {
					c = l
				}
			}
			var segments, guards []Pos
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

func TestCheckOneRepresentationRefusesANoteDirectiveOfSegments(t *testing.T) {
	// Setup
	tree := &SyntaxTree{Body: []Element{&NoteSyntax{Lines: []Element{&AssumeSyntax{Pos: Pos{3, 3}, Segments: []TextSegmentSyntax{{Text: "a"}, {Text: "b"}}}}}}}

	// Execute
	err := CheckOneRepresentation(tree)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the assume at line 3 holds 2 segments") {
		t.Errorf("got %v, want a refusal of the segments", err)
	}
}

// plusses counts the conjuncts of a clause as its text's + and one,
// records the representations it is asked to count of, and reads none
// named in refused.
type plusses struct {
	asked   []string
	refused string
}

func (p *plusses) Reads(representation string, _ *LanguageSyntax) error {
	if representation == p.refused {
		return errors.New("refused " + representation)
	}
	return nil
}

func (p *plusses) Count(representation string, language *LanguageSyntax, c *ClauseSyntax, _ core.Role) (int, error) {
	lang := ""
	if language != nil {
		lang = language.Name
	}
	p.asked = append(p.asked, representation+":"+lang)
	return strings.Count(c.Text, "+") + 1, nil
}

func TestCheckConjunctsRefusesUnlikeCounts(t *testing.T) {
	tests := map[string]struct{ source, wantErr string }{
		"guards of an edge": {
			source:  twoRepresentations + "s --> s : e ; a + b \\n ; c\n@enduml\n",
			wantErr: "the edge s --> s at line 4: the guard has 2 conjuncts in ja and 1 in python",
		},
		"posts of a start edge": {
			source:  twoRepresentations + "[*] --> s : a + b \\n c\n@enduml\n",
			wantErr: "the edge [*] --> s at line 4: the post has 2 conjuncts in ja and 1 in python",
		},
		"guards of a sync": {
			source:  twoRepresentations + "note as n\n  sync put : m(k) ; a + b \\n ; c\nend note\n@enduml\n",
			wantErr: "the guard has 2 conjuncts in ja and 1 in python",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := ParseRepresentations("", tt.source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = CheckConjuncts(tree, &plusses{})

			// Verify
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestCheckConjunctsAsksOnlyOfClausesToCompare(t *testing.T) {
	// Setup
	source := twoRepresentations + "' CSDF-POST-MODE python next-state-func\n' CSDF-LANGUAGE python python 2\n" +
		"s --> s : e ; a ; b + c \\n ; d ; [{}]\ns --> s : f ; g\n@enduml\n"
	tree, err := ParseRepresentations("", source)
	if err != nil {
		t.Fatal(err)
	}
	p := &plusses{}

	// Execute
	err = CheckConjuncts(tree, p)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]string{"ja:", "python:python"}, p.asked); d != "" {
		t.Errorf("asked (-want +got):\n%s", d)
	}
}

func TestCheckConjunctsRefusesARepresentationTheCounterDoesNotRead(t *testing.T) {
	// Setup
	tree, err := ParseRepresentations("", twoRepresentations+"[*] --> s : a\n@enduml\n")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = CheckConjuncts(tree, &plusses{refused: "python"})

	// Verify
	if err == nil || !strings.Contains(err.Error(), "refused python") {
		t.Errorf("got %v, want the refusal of python", err)
	}
}
