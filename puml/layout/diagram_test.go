package layout_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutcheck"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func parse(t *testing.T, src string, include state.Includer) *state.Diagram {
	t.Helper()
	d, err := state.Parse("", strings.NewReader(src), include)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return d
}

// stateNamed is the state of doc of the qualified name name, the test
// failed when doc draws none.
func stateNamed(t *testing.T, doc layout.Doc, name string) layout.Group {
	t.Helper()
	g, ok := doc.StateByName(name)
	if !ok {
		t.Fatalf("no state %q is drawn", name)
	}
	return g
}

const counter = `@startuml
state "Idle" as idle
idle : n ; Nat
[*] --> idle : init
idle --> busy : go
busy --> idle : done
idle --> idle : tick
idle --> idle : tock\nand more
busy --> [*]
' CSDF-POST-MODE predicate
@enduml
`

func TestLayoutDrawsEveryStateAndEdge(t *testing.T) {
	doc := layout.Layout(parse(t, counter, state.NoIncluder), layout.Options{})

	if doc.Kind != layout.DocKind || doc.Version != layout.DocVersion {
		t.Errorf("kind %q version %d", doc.Kind, doc.Version)
	}
	var entities []string
	for _, g := range doc.Groups {
		if g.Class != svgclass.Link {
			entities = append(entities, g.Class+" "+g.Name)
		}
	}
	slices.Sort(entities)
	want := []string{"end_entity .end.", "entity busy", "entity idle", "start_entity .start."}
	if diff := cmp.Diff(want, entities); diff != "" {
		t.Errorf("entities mismatch (-want +got):\n%s", diff)
	}
	ids := doc.Names()
	var links []string
	for _, g := range doc.GroupsOf(svgclass.Link) {
		links = append(links, layout.EndsOf(ids, g).String()+" "+g.Text())
		if g.Line == 0 {
			t.Errorf("link %s has no line", g.ID)
		}
	}
	wantLinks := []string{
		".start. -> idle init", "idle -> busy go", "busy -> idle done",
		"idle -> idle tick", "idle -> idle tock\nand more", "busy -> .end. ",
	}
	if diff := cmp.Diff(wantLinks, links); diff != "" {
		t.Errorf("links mismatch (-want +got):\n%s", diff)
	}
	if problems := layoutcheck.Check(doc); len(problems) > 0 {
		t.Errorf("Check() = %v", problems)
	}
}

func TestLayoutWritesAStateVariableAsOne(t *testing.T) {
	doc := layout.Layout(parse(t, counter, state.NoIncluder), layout.Options{})
	idle := stateNamed(t, doc, "idle")
	if got := idle.Text(); got != "Idle\nn\n : Nat" {
		t.Errorf("idle reads %q", got)
	}
	// Colouring is csdfdecorate's: the layout writes a variable as written.
	for _, s := range idle.Shapes {
		for _, sp := range s.Spans {
			if sp.Color != "" {
				t.Errorf("%q is in %q, want the colour of the text", sp.Text, sp.Color)
			}
		}
	}
}

func TestLayoutGoesAsTheDiagramSaysOrAsToldAndRecordsTheWay(t *testing.T) {
	const lr = "@startuml\nleft to right direction\n[*] --> a\na --> b\n' CSDF-POST-MODE predicate\n@enduml\n"
	tests := map[string]struct {
		src  string
		opts layout.Options
		want state.Direction
	}{
		"top to bottom by default": {src: "@startuml\n[*] --> a\na --> b\n' CSDF-POST-MODE predicate\n@enduml\n", want: state.TopToBottom},
		"as the diagram says":      {src: lr, want: state.LeftToRight},
		"as told, top to bottom":   {src: lr, opts: layout.Options{Direction: state.TopToBottom}, want: state.TopToBottom},
		"as told, left to right":   {src: lr, opts: layout.Options{Direction: state.LeftToRight}, want: state.LeftToRight},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			d := parse(t, tt.src, state.NoIncluder)

			// Execute
			doc := layout.Layout(d, tt.opts)

			// Assert
			if doc.Direction != tt.want {
				t.Errorf("Direction = %q, want %q", doc.Direction, tt.want)
			}
			a, b := stateNamed(t, doc, "a").Box, stateNamed(t, doc, "b").Box
			if gotLR, wantLR := b.X >= a.X+a.W, tt.want == state.LeftToRight; gotLR != wantLR {
				t.Errorf("a %v, b %v: want left to right %v", a, b, wantLR)
			}
			if problems := layoutcheck.Check(doc); len(problems) > 0 {
				t.Errorf("Check() = %v", problems)
			}
		})
	}
}

func TestLayoutDrawsACompositeStateAroundWhatItHolds(t *testing.T) {
	src := `@startuml
state "Running" as running {
  running : users ; UserId ⇸ User
  state "users" as runningUsers <<promote>> {
    !include USER.puml
  }
}
[*] --> running
running --> running : TICK
note bottom of runningUsers
  constrain JOIN?id ; ok
end note
note as channels
  channel TICK
end note
' CSDF-POST-MODE predicate
@enduml
`
	user := "@startuml\nstate \"None\" as none\n[*] --> none\nnone --> none : JOIN\n' CSDF-POST-MODE predicate\n@enduml\n"
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := layout.Layout(parse(t, src, state.MapIncluder(map[string]string{"USER.puml": user})), layout.Options{Direction: dir})
			running, users, none := stateNamed(t, doc, "running"), stateNamed(t, doc, "running.runningUsers"), stateNamed(t, doc, "running.runningUsers.none")
			if running.Class != svgclass.Cluster || users.Class != svgclass.Cluster {
				t.Fatalf("classes %q %q", running.Class, users.Class)
			}
			if !users.Box.Inside(running.Box) || !none.Box.Inside(users.Box) {
				t.Errorf("not nested: %v %v %v", running.Box, users.Box, none.Box)
			}
			if !strings.Contains(users.Text(), "«promote»") {
				t.Errorf("users reads %q", users.Text())
			}
			start := stateNamed(t, doc, "running.runningUsers..start.runningUsers")
			if start.Class != svgclass.Start || !start.Box.Inside(users.Box) {
				t.Errorf("the start of users is %v", start)
			}
			if n := len(doc.GroupsOf(svgclass.Note)); n != 2 {
				t.Errorf("want 2 notes, got %d", n)
			}
			if problems := layoutcheck.Check(doc); len(problems) > 0 {
				t.Errorf("Check() = %v", problems)
			}
		})
	}
}

// isOnSide tells, by side, whether a box is wholly on that side of another.
var isOnSide = map[string]func(box, of layout.Rect) bool{
	"left":   func(box, of layout.Rect) bool { return box.X+box.W <= of.X },
	"right":  func(box, of layout.Rect) bool { return box.X >= of.X+of.W },
	"top":    func(box, of layout.Rect) bool { return box.Y+box.H <= of.Y },
	"bottom": func(box, of layout.Rect) bool { return box.Y >= of.Y+of.H },
}

func TestLayoutPutsAnAnchoredNoteOnItsSide(t *testing.T) {
	for _, side := range []string{"left", "right", "top", "bottom"} {
		for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
			t.Run(side+" "+string(dir), func(t *testing.T) {
				src := "@startuml\n[*] --> a\na --> b : go\nnote " + side + " of a : note\n@enduml\n"
				doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{Direction: dir})
				a, note := stateNamed(t, doc, "a").Box, doc.GroupsOf(svgclass.Note)[0].Box
				if !isOnSide[side](note, a) {
					t.Errorf("note %v is not %s of a %v", note, side, a)
				}
				if problems := layoutcheck.Check(doc); len(problems) > 0 {
					t.Errorf("Check() = %v", problems)
				}
			})
		}
	}
}

func TestLayoutPutsANoteAttachedToNothingOnItsSideOfTheDiagram(t *testing.T) {
	for _, side := range []string{"left", "right", "top", "bottom"} {
		for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
			t.Run(side+" "+string(dir), func(t *testing.T) {
				src := "@startuml\ntitle T\n[*] --> a\na --> b : go\nnote " + side + "\n  a long line of the note\nend note\n@enduml\n"
				doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{Direction: dir})
				note := doc.GroupsOf(svgclass.Note)[0].Box
				for _, g := range doc.Groups {
					if g.Class == svgclass.Note || g.Class == svgclass.Title {
						continue
					}
					if !isOnSide[side](note, g.Box) {
						t.Errorf("note %v is not %s of %s %v", note, side, g.Name, g.Box)
					}
				}
				if problems := layoutcheck.Check(doc); len(problems) > 0 {
					t.Errorf("Check() = %v", problems)
				}
			})
		}
	}
}

func TestLayoutDrawsTheTitleAboveAll(t *testing.T) {
	doc := layout.Layout(parse(t, "@startuml\ntitle T\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n", state.NoIncluder), layout.Options{})
	titles := doc.GroupsOf(svgclass.Title)
	if len(titles) != 1 || titles[0].Text() != "T" {
		t.Fatalf("titles %v", titles)
	}
	for _, g := range doc.Groups {
		if g.Class != svgclass.Title && g.Box.Y < titles[0].Box.Y+titles[0].Box.H {
			t.Errorf("%s at %v is not below the title %v", g.ID, g.Box, titles[0].Box)
		}
	}
}

// TestLayoutPutsTheStartFirst draws the start of a diagram before every
// state, whichever state the diagram writes first: the cycles are broken
// from the start, so the state it leads to comes first.
func TestLayoutPutsTheStartFirst(t *testing.T) {
	src := "@startuml\nstate \"B\" as b\nstate \"A\" as a\n[*] --> a\na --> b : x\nb --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n"
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{Direction: dir})
			start, a, b := stateNamed(t, doc, ".start.").Box, stateNamed(t, doc, "a").Box, stateNamed(t, doc, "b").Box
			before := func(x, y layout.Rect) bool {
				if dir == state.LeftToRight {
					return x.X+x.W <= y.X
				}
				return x.Y+x.H <= y.Y
			}
			if !before(start, a) || !before(a, b) {
				t.Errorf("want start, a, b in order: %v %v %v", start, a, b)
			}
		})
	}
}

// TestLayoutDrawsASelfLoopAsAnEarBesideItsLabel draws each self-loop, when
// the ranks go down, as a small ear on the right of its state, level with
// the first line of its own label, the state as tall as its labels.
func TestLayoutDrawsASelfLoopAsAnEarBesideItsLabel(t *testing.T) {
	src := "@startuml\n[*] --> s\ns --> s : a\\nmore\\nand more\ns --> s : b\\nmore\\nand more\ns --> s : c\n' CSDF-POST-MODE predicate\n@enduml\n"
	doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{})
	s := stateNamed(t, doc, "s").Box
	right := s.X + s.W
	n := 0
	for _, g := range doc.GroupsOf(svgclass.Link) {
		if g.From != g.To {
			continue
		}
		n++
		b := layout.Bounds(g.Shapes[0].D)
		if b.X < right-1e-6 || b.X+b.W > right+layout.LoopReach {
			t.Errorf("%s reaches from %v to %v, beyond an ear of the state ending at %v", g.ID, b.X, b.X+b.W, right)
		}
		first := g.Label.Y + layout.FirstLine/2
		if mid := b.Y + b.H/2; math.Abs(mid-first) > 1 {
			t.Errorf("%s is level with %v, its label's first line with %v", g.ID, mid, first)
		}
		if g.Label.Y < s.Y-1e-6 || g.Label.Y+g.Label.H > s.Y+s.H+1e-6 {
			t.Errorf("%s's label %v is beyond the state %v", g.ID, *g.Label, s)
		}
	}
	if n != 3 {
		t.Fatalf("want 3 self-loops, got %d", n)
	}
	if problems := layoutcheck.Check(doc); len(problems) > 0 {
		t.Errorf("Check() = %v", problems)
	}
}

// TestLayoutBendsALongEdgeOnlyNearItsEnds draws an edge back over several
// ranks, as the client of the tutorial has, straight between its ends but
// for a bend as it leaves and one as it arrives, its label on whichever
// side of its line keeps it clear of the lines beside it.
func TestLayoutBendsALongEdgeOnlyNearItsEnds(t *testing.T) {
	src := `@startuml
state "Idle" as idle
state "Requesting" as requesting
state "Awaiting reply" as waiting
state "Succeeded" as succeeded
state "Failed" as failed
[*] --> idle
idle --> requesting : Event: send
requesting --> waiting : Event: request
waiting --> succeeded : Event: successReply
waiting --> failed : Event: failureReply
succeeded --> idle : Event: showSuccess
failed --> idle : Event: showFailure
' CSDF-POST-MODE predicate
@enduml
`
	doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{})
	for _, g := range doc.GroupsOf(svgclass.Link) {
		bends := 0
		for _, s := range g.Shapes[0].D {
			if s.Op == "C" {
				bends++
			}
		}
		if bends > 2 {
			t.Errorf("%s (%s to %s) bends %d times: %v", g.ID, g.From, g.To, bends, g.Shapes[0].D)
		}
	}
	if problems := layoutcheck.Check(doc); len(problems) > 0 {
		t.Errorf("Check() = %v", problems)
	}
}

// TestLayoutKeepsEachLineOfALabelNextToItsLine lays out edges side by side
// whose labels are aligned left and ragged: every line of a label ends next
// to the line of its edge, not only its longest.
func TestLayoutKeepsEachLineOfALabelNextToItsLine(t *testing.T) {
	src := `@startuml
[*] --> a
a --> b : a long first line\lx\lyy\l
a --> c : another long first line\lz\l
a --> d : a third long first line\lw\l
' CSDF-POST-MODE predicate
@enduml
`
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{Direction: dir})

			if problems := layoutcheck.Check(doc); len(problems) > 0 {
				t.Errorf("Check() = %v", problems)
			}
		})
	}
}

func TestLayoutNamesThePartOfEachShapeARendererPaints(t *testing.T) {
	src := `@startuml
state "Outer" as outer {
  outer : n ; Nat
  [*] --> a
  a : m ; Nat
}
[*] --> outer
outer --> [*]
note right of outer
  a note
end note
' CSDF-POST-MODE predicate
@enduml
`
	doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{})
	got := map[string]bool{}
	for _, g := range doc.Groups {
		for _, s := range g.Shapes {
			if s.Kind != "text" {
				got[g.Class+" "+s.Kind+" "+s.Part] = true
			}
		}
	}
	want := map[string]bool{
		"cluster rect body": true, "cluster line rule": true,
		"entity rect body": true, "entity line rule": true,
		"start_entity ellipse dot": true, "end_entity ellipse ring": true, "end_entity ellipse dot": true,
		"link path line": true, "link polygon head": true,
		"note polygon body": true, "note path fold": true, "note line connector": true,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parts mismatch (-want +got):\n%s", diff)
	}
}

func TestLayoutWritesTheGroupsInTheOrderOfTheirClasses(t *testing.T) {
	src := "@startuml\ntitle T\nstate \"O\" as o {\n  [*] --> x\n}\n[*] --> o\no --> [*] : done\nnote right of o : n\n' CSDF-POST-MODE predicate\n@enduml\n"

	doc := layout.Layout(parse(t, src, state.NoIncluder), layout.Options{})

	if diff := cmp.Diff(doc.Sorted().Groups, doc.Groups); diff != "" {
		t.Errorf("the groups are not sorted (-want +got):\n%s", diff)
	}
}

// includedFiles are the files the sources of sourcesIncluding read, by the
// path their !include lines write.
var includedFiles = map[string]string{
	"more.puml":   "b --> c\n",
	"nested.puml": "b --> c\n!include deeper.puml\n",
	"deeper.puml": "c --> d\n",
}

// sourcesIncluding are sources, by what they include, with what LayoutSource
// records them to read by state.MapIncluder(includedFiles).
var sourcesIncluding = map[string]struct {
	src  string
	read []layout.Included
}{
	"no !include": {
		src: "@startuml\n[*] --> a\na --> b\n' CSDF-POST-MODE predicate\n@enduml\n",
	},
	"an !include of the diagram": {
		src:  "@startuml\n[*] --> a\na --> b\n!include more.puml\n@enduml\n",
		read: []layout.Included{{From: "d.puml", Path: "more.puml", Name: "more.puml", Text: includedFiles["more.puml"]}},
	},
	"an !include of an included file": {
		src: "@startuml\n[*] --> a\na --> b\n!include nested.puml\n@enduml\n",
		read: []layout.Included{
			{From: "d.puml", Path: "nested.puml", Name: "nested.puml", Text: includedFiles["nested.puml"]},
			{From: "nested.puml", Path: "deeper.puml", Name: "deeper.puml", Text: includedFiles["deeper.puml"]},
		},
	},
}

func TestLayoutSourceCarriesTheSourceAndWhatItsIncludesRead(t *testing.T) {
	for name, tt := range sourcesIncluding {
		t.Run(name, func(t *testing.T) {
			// Execute
			doc, _, err := layout.LayoutSource("d.puml", strings.NewReader(tt.src), state.MapIncluder(includedFiles), layout.Options{})

			// Assert
			if err != nil {
				t.Fatalf("LayoutSource() error = %v", err)
			}
			want := &layout.Source{Name: "d.puml", Text: tt.src, Includes: tt.read}
			if diff := cmp.Diff(want, doc.Source); diff != "" {
				t.Errorf("source (-want +got):\n%s", diff)
			}
		})
	}
}

func TestLayoutSourceOfTheSourceCarriedLaysOutTheSame(t *testing.T) {
	for name, tt := range sourcesIncluding {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc, _, err := layout.LayoutSource("d.puml", strings.NewReader(tt.src), state.MapIncluder(includedFiles), layout.Options{})
			if err != nil {
				t.Fatalf("Setup: LayoutSource() error = %v", err)
			}

			// Execute
			again, _, err := layout.LayoutSource(doc.Source.Name, strings.NewReader(doc.Source.Text), doc.Source.Includer(), layout.Options{})

			// Assert
			if err != nil {
				t.Fatalf("the source carried does not read again: %v", err)
			}
			if diff := cmp.Diff(doc.Groups, again.Groups); diff != "" {
				t.Errorf("laid out again from the source carried (-was +again):\n%s", diff)
			}
		})
	}
}
