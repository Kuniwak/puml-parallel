package decorate

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/google/go-cmp/cmp"
)

const machine = `@startuml
state "idle" as idle
idle : cash ; Nat
state "paying" as paying
paying : cash ; Nat
paying : credit ; Nat
[*] --> idle : $cash' is zero
idle --> paying : insert?coin ; $coin is small ; $credit' is $coin ∧ $cash' is $cash
paying --> idle : cancel ; ; @eq(cash', cash)
paying --> [*] : $credit is zero
note as channels
  channel insert : Nat
end note
@enduml
`

// parser parses a source into its syntax tree, as csdf.Parse and
// csdf.ParseStep2 do.
type parser func(name, source string) (*csdf.SyntaxTree, error)

// read is the syntax tree of source, in the grammar of step 2, and the
// diagram it is read as, unlifted.
func read(t *testing.T, source string) (*csdf.SyntaxTree, *core.Diagram) {
	t.Helper()
	return readBy(t, csdf.ParseStep2, source)
}

// readBy is the syntax tree parse makes of source and the diagram it is
// read as, unlifted.
func readBy(t *testing.T, parse parser, source string) (*csdf.SyntaxTree, *core.Diagram) {
	t.Helper()
	tree, err := parse("", source)
	if err != nil {
		t.Fatalf("Setup: parsing error = %v", err)
	}
	d, err := coreio.Lower(tree, coreio.NoLift)
	if err != nil {
		t.Fatalf("Setup: coreio.Lower error = %v", err)
	}
	return tree, d
}

// decorated is the lines of source, of the tree and the diagram d, decorated
// in words.
func decorated(t *testing.T, source string, tree *csdf.SyntaxTree, d *core.Diagram, words Words) []string {
	t.Helper()
	out, err := Decorate(source, tree, d, words, core.AsWritten)
	if err != nil {
		t.Fatalf("Decorate() error = %v", err)
	}
	return strings.Split(out, "\n")
}

func TestDecorateShouldKeepEveryLineInItsPlace(t *testing.T) {
	// Setup
	tree, d := read(t, machine)

	// Execute
	got := decorated(t, machine, tree, d, English)

	// Assert
	if want := strings.Split(machine, "\n"); len(got) != len(want) {
		t.Fatalf("Decorate() has %d lines, want %d", len(got), len(want))
	}
}

func TestDecorateShouldLabelEachEdgeByItsSectionsWithNoBlankLineBetween(t *testing.T) {
	tests := map[string]struct {
		words Words
		line  int
		want  string
	}{
		"the start edge, by its change": {
			words: English, line: 7,
			want: `[*] --> idle : <color:#888>Change:</color> <color:#0b57d0>cash</color><size:9><color:#555>after</color></size> is zero\l`,
		},
		"an edge, by its event, its condition and its change": {
			words: English, line: 8,
			want: `idle --> paying : <color:#888>Event:</color> <b>insert?<color:#0b57d0>coin</color></b>\l<color:#888>Condition:</color> <color:#0b57d0>coin</color><size:9><color:#555>event</color></size> is small\l<color:#888>Change:</color> <color:#0b57d0>credit</color><size:9><color:#555>after</color></size> is <color:#0b57d0>coin</color><size:9><color:#555>event</color></size>\l    <color:#0b57d0>cash</color><size:9><color:#555>after</color></size> is <color:#0b57d0>cash</color><size:9><color:#555>before</color></size>\l`,
		},
		"an edge, by the variables it keeps, in Japanese": {
			words: Japanese, line: 9,
			want: `paying --> idle : <color:#888>イベント:</color> <b>cancel</b>\l<color:#888>維持:</color> <color:#0b57d0>cash</color>\l`,
		},
		"an end edge, by its condition": {
			words: English, line: 10,
			want: `paying --> [*] : <color:#888>Condition:</color> <color:#0b57d0>credit</color><size:9><color:#555>before</color></size> is zero\l`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, d := read(t, machine)

			// Execute
			got := decorated(t, machine, tree, d, tt.words)[tt.line-1]

			// Assert
			if got != tt.want {
				t.Errorf("line %d = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

// An atom's prose is opaque but for its holes (docs/NO_BUILTIN_SYNTAX.md):
// each variable and field a hole's term names is coloured with its origin,
// and a name the atom's text writes is drawn as written, even where it is a
// variable's or a field's, as k' in a string of the atom's language.
func TestDecorateShouldSpellTheClausesOfAnEdgeColouringTheNamesOfTheHolesAlone(t *testing.T) {
	const head = "@startuml\nstate \"idle\" as idle\nidle : cash ; Nat\nidle : m ; Nat\n[*] --> idle : $cash' is zero ∧ $m' is zero\n"
	const tail = "\nnote as channels\n  channel put : Nat\nend note\n@enduml\n"
	// holed is a diagram of the one edge edge.
	holed := func(edge string) string { return head + edge + tail }
	tests := map[string]struct {
		parse        parser
		source, want string
	}{
		"a name hole": {
			parse: csdf.Parse, source: holed("idle --> idle : put?k ; $cash is m['k']"),
			want: `<color:#888>Condition:</color> <color:#0b57d0>cash</color><size:9><color:#555>before</color></size> is m['k']\l`,
		},
		"the names of a term hole": {
			parse: csdf.Parse, source: holed("idle --> idle : put?k ; ${m[k]} is 0"),
			want: `<color:#0b57d0>m</color><size:9><color:#555>before</color></size>[<color:#0b57d0>k</color><size:9><color:#555>event</color></size>] is 0\l`,
		},
		"a string of a term hole": {
			parse: csdf.Parse, source: holed("idle --> idle : put?k ; ${m[\"k'\"]} is 0"),
			want: `<color:#0b57d0>m</color><size:9><color:#555>before</color></size>["k'"] is 0\l`,
		},
		"a name the text writes": {
			parse: csdf.Parse, source: holed("idle --> idle : put?k ; ; $cash' is cash"),
			want: `<color:#0b57d0>cash</color><size:9><color:#555>after</color></size> is cash\l`,
		},
		"a name the text of an atom in an ∃ writes": {
			parse: csdf.ParseStep2, source: holed("idle --> idle : put?k ; @exists(x : Nat) ($cash is m['k'] ∧ @eq(x, cash))"),
			want: `<color:#0b57d0>cash</color><size:9><color:#555>before</color></size> is m['k']`,
		},
		// A CSDF-INPUTS line adds its input function to the guard of each
		// edge of its channel (docs/NEXT_STATE_FUNCTIONS.md), which the label
		// spells.
		"the inputs of an edge": {
			parse:  csdf.Parse,
			source: "@startuml\nstate \"idle\" as idle\nidle : n ; N\n[*] --> idle : $n' == 0\n' CSDF-INPUTS start = Jobs; 1\nidle --> idle : start?job ; $job == $n + 1 ; $n' == $job\nnote as channels\n  channel start : Job\nend note\n@enduml\n",
			want:   `\l    <color:#0b57d0>job</color><size:9><color:#555>event</color></size> is among the values of Jobs(<color:#0b57d0>n</color><size:9><color:#555>before</color></size>)\l`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, d := readBy(t, tt.parse, tt.source)

			// Execute
			got := decorated(t, tt.source, tree, d, English)[5]

			// Assert
			if !strings.Contains(got, tt.want) {
				t.Errorf("Decorate() line = %q, want it to hold %q", got, tt.want)
			}
		})
	}
}

func TestDecorateShouldEscapeCreole(t *testing.T) {
	tests := map[string]struct{ text, want string }{
		"the marks a label reads": {text: "a // b < c -- d", want: "a ~// b &#60; c ~-- d"},
		// ~< does not keep a < from opening a code point or a stereotype.
		"a code point and a stereotype": {text: "<U+0041> <<x>>", want: "&#60;U+0041> &#60;&#60;x>>"},
		// A backslash before n, l, r, t, ~ or a backslash would break the
		// line, be a tab, escape the ~ or be read with the backslash.
		"a backslash that would break the line": {text: `a\lb \~`, want: `a&#92;lb &#92;&#126;`},
		"a backslash before t or a backslash":   {text: `a\tb \\x`, want: `a&#92;tb &#92;\x`},
		// PlantUML draws ==, ^^ and ~ in a label as written, and a ~ before
		// them as a ~ too.
		"what a label draws as written": {text: "a == b ^^ c", want: "a == b ^^ c"},
		// A ~ would escape what follows it: a mark, or the markup coloured
		// writes after the text.
		"a tilde":               {text: "a ~ b~", want: "a &#126; b&#126;"},
		"a tilde before a mark": {text: "a~**b", want: "a&#126;~**b"},
		// [[ opens a link, which PlantUML draws as its label alone.
		"a link": {text: "m[[k]] [[a b]]", want: "m~[[k]] ~[[a b]]"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := escape(tt.text)

			// Assert
			if got != tt.want {
				t.Errorf("escape(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

const builtins = `@startuml
state "idle" as idle
idle : cash ; Nat
[*] --> idle : @eq(cash', 0)
idle --> idle : refund ; @ne(cash, 0) ; @eq(cash', 0)
@enduml
`

// lineOf is the line of lines that starts with prefix.
func lineOf(t *testing.T, lines []string, prefix string) string {
	t.Helper()
	for _, l := range lines {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	t.Fatalf("Setup: no line starts with %q", prefix)
	return ""
}

func TestDecorateShouldSpellTheBuiltinsOrRefuseThoseWithoutAPhrase(t *testing.T) {
	tests := map[string]struct {
		words    Words
		wantLine string
		wantErr  string
	}{
		"in words":        {words: English, wantLine: `<color:#888>Condition:</color> <color:#0b57d0>cash</color><size:9><color:#555>before</color></size> is not 0\l`},
		"without phrases": {words: Words{}, wantErr: "@eq"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, d := read(t, builtins)

			// Execute
			out, err := Decorate(builtins, tree, d, tt.words, core.AsWritten)

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("Decorate() error = %v, want one naming %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := lineOf(t, strings.Split(out, "\n"), "idle --> idle : "); !strings.Contains(got, tt.wantLine) {
				t.Errorf("Decorate() line = %q, want it to hold %q", got, tt.wantLine)
			}
		})
	}
}

func TestDecorateShouldWriteEachLiftedConjunctOnALineSpelledBackAsItsDiagramDoes(t *testing.T) {
	// Setup
	source := `@startuml
state "a" as a
a : x ; Nat
a : y ; Nat
a : z ; Nat
[*] --> a : $x' is zero
a --> a : t ; ; $x' is $x ∧ @in(z', y) ∧ @eq(y', y)
@enduml
`
	tree, lifted := read(t, source)
	spell := func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) {
		return clause.MapConjuncts(f, func(c clause.Formula) (clause.Formula, error) {
			if _, ok := c.(clause.Builtin); ok {
				return clause.Atom{Parts: []clause.Part{clause.Text("IN z y")}}, nil
			}
			return c, nil
		})
	}

	// Execute
	out, err := Decorate(source, tree, lifted, English, spell)

	// Assert
	if err != nil {
		t.Fatalf("Decorate() error = %v", err)
	}
	want := `a --> a : <color:#888>Event:</color> <b>t</b>\l<color:#888>Change:</color> ` +
		`<color:#0b57d0>x</color><size:9><color:#555>after</color></size> is <color:#0b57d0>x</color><size:9><color:#555>before</color></size>\l` +
		`    IN z y\l<color:#888>Kept:</color> <color:#0b57d0>y</color>\l`
	if got := strings.Split(out, "\n")[6]; got != want {
		t.Errorf("Decorate() line = %q, want %q", got, want)
	}
}

func TestDecorateShouldColourEachDeclarationAndRelabelEachEdgeWhereTheParserReadsItsLabel(t *testing.T) {
	const coloured = "<color:#0b57d0>cash</color><color:#555> : Nat</color>"
	tests := map[string]struct {
		body string
		want map[int]string
	}{
		"a declaration": {
			body: "idle : cash ; Nat",
			want: map[int]string{4: "idle : " + coloured},
		},
		"a declaration of a comment before its colon": {
			body: "idle /' c '/ : cash ; Nat",
			want: map[int]string{4: "idle /' c '/ : " + coloured},
		},
		"a declaration of a comment running on before its colon": {
			body: "idle /' c\nd '/ : cash ; Nat",
			want: map[int]string{4: "idle /' c", 5: "d '/ : " + coloured},
		},
		"a declaration of a comment inside, which is not drawn": {
			body: "idle : cash /' c '/ ; Nat",
			want: map[int]string{4: "idle : " + coloured},
		},
		"a declaration of a comment running on after its name": {
			body: "idle : cash /' c\nd '/ ; Nat",
			want: map[int]string{4: "idle : " + coloured, 5: ""},
		},
		"a declaration of a type with a tilde, as it is drawn": {
			body: "idle : cash ; Nat ~->> Bool",
			want: map[int]string{4: "idle : <color:#0b57d0>cash</color><color:#555> : Nat ->> Bool</color>"},
		},
		"a declaration in the block of its state": {
			body: "state \"busy\" as busy {\n  busy : cash ; Nat\n}\nidle --> busy : go",
			want: map[int]string{5: "  busy : " + coloured},
		},
		"a declaration of an ignored region, as it is": {
			body: "' CSDF-IGNORE-BEGIN\nidle : cash ; Nat\n' CSDF-IGNORE-END",
			want: map[int]string{5: "idle : cash ; Nat"},
		},
		"an end edge of an ignored region, as it is": {
			body: "' CSDF-IGNORE-BEGIN\nidle --> [*] : drawn only\n' CSDF-IGNORE-END",
			want: map[int]string{5: "idle --> [*] : drawn only"},
		},
		"each end edge, by its own guard": {
			body: "idle --> [*] : $n is zero\nidle --> [*] : $n is one",
			want: map[int]string{
				4: `idle --> [*] : <color:#888>Condition:</color> <color:#0b57d0>n</color><size:9><color:#555>before</color></size> is zero\l`,
				5: `idle --> [*] : <color:#888>Condition:</color> <color:#0b57d0>n</color><size:9><color:#555>before</color></size> is one\l`,
			},
		},
		"an end edge of a comment running on in its label": {
			body: "idle --> [*] : $n is zero /' c\nd '/",
			want: map[int]string{4: `idle --> [*] : <color:#888>Condition:</color> <color:#0b57d0>n</color><size:9><color:#555>before</color></size> is zero\l`, 5: ""},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := "@startuml\nstate \"idle\" as idle\nidle : n ; Nat\n" + tt.body + "\n[*] --> idle : $n' is zero\n@enduml\n"
			tree, d := read(t, source)

			// Execute
			got := decorated(t, source, tree, d, English)

			// Assert
			for line, want := range tt.want {
				if got[line-1] != want {
					t.Errorf("line %d = %q, want %q", line, got[line-1], want)
				}
			}
		})
	}
}

func TestDecorateShouldKeepTheEndOfALineWrittenWithCRLF(t *testing.T) {
	// Setup
	source := "@startuml\r\nstate \"idle\" as idle\r\nidle : n ; Nat\r\n[*] --> idle : $n' is zero\r\n@enduml\r\n"
	tree, d := read(t, source)

	// Execute
	got := decorated(t, source, tree, d, English)

	// Assert
	for i, line := range got[:len(got)-1] {
		if !strings.HasSuffix(line, "\r") {
			t.Errorf("line %d = %q lost its CR", i+1, line)
		}
	}
}

func TestDecorateShouldRefuseATreeAndADiagramThatDisagree(t *testing.T) {
	tests := map[string]struct {
		mutate  func(*csdf.SyntaxTree, *core.Diagram)
		wantErr string
	}{
		"an edge on a line the tree writes none on": {
			mutate:  func(_ *csdf.SyntaxTree, d *core.Diagram) { d.Edges[0].Line = 2 },
			wantErr: "line 2 writes no edge",
		},
		"an edge on the line of a declaration": {
			mutate: func(tree *csdf.SyntaxTree, d *core.Diagram) {
				d.Edges[0].Line = csdf.ElementsOf[*csdf.StateVarSyntax](tree.Body)[0].Position().Line
			},
			wantErr: "writes no edge",
		},
		"the start edge on the line of an edge": {
			mutate: func(tree *csdf.SyntaxTree, d *core.Diagram) {
				d.InitLine = csdf.ElementsOf[*csdf.EdgeSyntax](tree.Body)[0].Position().Line
			},
			wantErr: "writes no start edge",
		},
		"an edge on the line of the start edge": {
			mutate: func(tree *csdf.SyntaxTree, d *core.Diagram) {
				d.Edges[0].Line = csdf.ElementsOf[*csdf.StartEdgeSyntax](tree.Body)[0].Position().Line
			},
			wantErr: "writes no edge",
		},
		"a declaration of no position": {
			mutate: func(tree *csdf.SyntaxTree, _ *core.Diagram) {
				for _, v := range csdf.ElementsOf[*csdf.StateVarSyntax](tree.Body) {
					v.NamePos = csdf.Pos{}
				}
			},
			wantErr: "the text has no position",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, d := read(t, machine)
			tt.mutate(tree, d)

			// Execute
			_, err := Decorate(machine, tree, d, English, core.AsWritten)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Decorate() error = %v, want one telling %q", err, tt.wantErr)
			}
		})
	}
}

func TestDecorateShouldLeaveTheSourceOfAnEdgeTheDiagramMakesAsItIs(t *testing.T) {
	const startLine = 7
	tests := map[string]struct {
		mutate func(*core.Diagram)
		// undecorated is the line of machine left as written, 0 for none.
		undecorated int
	}{
		"a start edge made": {mutate: func(d *core.Diagram) { d.InitLine = 0 }, undecorated: startLine},
		"an edge made": {mutate: func(d *core.Diagram) {
			d.Edges = append(d.Edges, core.Edge{Src: "idle", Dst: "idle", Event: core.Event{Channel: "made"}})
		}},
		"an end edge made": {mutate: func(d *core.Diagram) { d.Ends = append(d.Ends, core.End{Src: "idle"}) }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, d := read(t, machine)
			want := decorated(t, machine, tree, d, English)
			if tt.undecorated > 0 {
				want[tt.undecorated-1] = strings.Split(machine, "\n")[tt.undecorated-1]
			}
			tt.mutate(d)

			// Execute
			got := decorated(t, machine, tree, d, English)

			// Assert
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Decorate() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
