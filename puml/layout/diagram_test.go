package layout

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/google/go-cmp/cmp"
)

func parse(t *testing.T, src string, includes map[string]string) *state.Diagram {
	t.Helper()
	inc := func(from, path string) (string, []byte, error) { return path, []byte(includes[path]), nil }
	d, err := state.Parse("", []byte(src), inc)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return d
}

func groupsOf(doc Doc, class string) []Group {
	var out []Group
	for _, g := range doc.Groups {
		if g.Class == class {
			out = append(out, g)
		}
	}
	return out
}

func byName(doc Doc, name string) Group {
	for _, g := range doc.Groups {
		if g.Name == name {
			return g
		}
	}
	return Group{}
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
@enduml
`

func TestLayoutDrawsEveryStateAndEdge(t *testing.T) {
	doc := Layout(parse(t, counter, nil), Options{})

	if doc.Kind != DocKind || doc.Version != DocVersion {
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
	for _, g := range groupsOf(doc, svgclass.Link) {
		links = append(links, ids[g.From]+" -> "+ids[g.To]+" "+g.Text())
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
	if problems := Check(doc); len(problems) > 0 {
		t.Errorf("Check() = %v", problems)
	}
}

func TestLayoutWritesAStateVariableAsOne(t *testing.T) {
	doc := Layout(parse(t, counter, nil), Options{})
	idle := byName(doc, "idle")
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

func TestLayoutGoesAsTheDiagramSaysOrAsTold(t *testing.T) {
	src := "@startuml\nleft to right direction\n[*] --> a\na --> b\n@enduml\n"
	tests := map[string]struct {
		opts Options
		lr   bool
	}{
		"as the diagram says":       {lr: true},
		"as told, top to bottom":    {opts: Options{Direction: state.TopToBottom}},
		"as told, left to right":    {opts: Options{Direction: state.LeftToRight}, lr: true},
		"as the diagram says again": {opts: Options{}, lr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			doc := Layout(parse(t, src, nil), tt.opts)
			a, b := byName(doc, "a").Box, byName(doc, "b").Box
			if gotLR := b.X >= a.X+a.W; gotLR != tt.lr {
				t.Errorf("a %v, b %v: want left to right %v", a, b, tt.lr)
			}
			if problems := Check(doc); len(problems) > 0 {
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
@enduml
`
	user := "@startuml\nstate \"None\" as none\n[*] --> none\nnone --> none : JOIN\n@enduml\n"
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := Layout(parse(t, src, map[string]string{"USER.puml": user}), Options{Direction: dir})
			running, users, none := byName(doc, "running"), byName(doc, "running.runningUsers"), byName(doc, "running.runningUsers.none")
			if running.Class != svgclass.Cluster || users.Class != svgclass.Cluster {
				t.Fatalf("classes %q %q", running.Class, users.Class)
			}
			if !inside(users.Box, running.Box) || !inside(none.Box, users.Box) {
				t.Errorf("not nested: %v %v %v", running.Box, users.Box, none.Box)
			}
			if !strings.Contains(users.Text(), "«promote»") {
				t.Errorf("users reads %q", users.Text())
			}
			start := byName(doc, "running.runningUsers..start.runningUsers")
			if start.Class != svgclass.Start || !inside(start.Box, users.Box) {
				t.Errorf("the start of users is %v", start)
			}
			if n := len(groupsOf(doc, svgclass.Note)); n != 2 {
				t.Errorf("want 2 notes, got %d", n)
			}
			if problems := Check(doc); len(problems) > 0 {
				t.Errorf("Check() = %v", problems)
			}
		})
	}
}

// isOnSide tells, by side, whether a box is wholly on that side of another.
var isOnSide = map[string]func(box, of Rect) bool{
	"left":   func(box, of Rect) bool { return box.X+box.W <= of.X },
	"right":  func(box, of Rect) bool { return box.X >= of.X+of.W },
	"top":    func(box, of Rect) bool { return box.Y+box.H <= of.Y },
	"bottom": func(box, of Rect) bool { return box.Y >= of.Y+of.H },
}

func TestLayoutPutsAnAnchoredNoteOnItsSide(t *testing.T) {
	for _, side := range []string{"left", "right", "top", "bottom"} {
		for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
			t.Run(side+" "+string(dir), func(t *testing.T) {
				src := "@startuml\n[*] --> a\na --> b : go\nnote " + side + " of a : note\n@enduml\n"
				doc := Layout(parse(t, src, nil), Options{Direction: dir})
				a, note := byName(doc, "a").Box, groupsOf(doc, svgclass.Note)[0].Box
				if !isOnSide[side](note, a) {
					t.Errorf("note %v is not %s of a %v", note, side, a)
				}
				if problems := Check(doc); len(problems) > 0 {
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
				doc := Layout(parse(t, src, nil), Options{Direction: dir})
				note := groupsOf(doc, svgclass.Note)[0].Box
				for _, g := range doc.Groups {
					if g.Class == svgclass.Note || g.Class == svgclass.Title {
						continue
					}
					if !isOnSide[side](note, g.Box) {
						t.Errorf("note %v is not %s of %s %v", note, side, g.Name, g.Box)
					}
				}
				if problems := Check(doc); len(problems) > 0 {
					t.Errorf("Check() = %v", problems)
				}
			})
		}
	}
}

func TestLayoutDrawsTheTitleAboveAll(t *testing.T) {
	doc := Layout(parse(t, "@startuml\ntitle T\n[*] --> a\n@enduml\n", nil), Options{})
	titles := groupsOf(doc, svgclass.Title)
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
	src := "@startuml\nstate \"B\" as b\nstate \"A\" as a\n[*] --> a\na --> b : x\nb --> a : y\n@enduml\n"
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := Layout(parse(t, src, nil), Options{Direction: dir})
			start, a, b := byName(doc, ".start.").Box, byName(doc, "a").Box, byName(doc, "b").Box
			before := func(x, y Rect) bool {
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
	src := "@startuml\n[*] --> s\ns --> s : a\\nmore\\nand more\ns --> s : b\\nmore\\nand more\ns --> s : c\n@enduml\n"
	doc := Layout(parse(t, src, nil), Options{})
	s := byName(doc, "s").Box
	right := s.X + s.W
	n := 0
	for _, g := range groupsOf(doc, svgclass.Link) {
		if g.From != g.To {
			continue
		}
		n++
		b := bounds(g.Shapes[0].D)
		if b.X < right-1e-6 || b.X+b.W > right+loopReach {
			t.Errorf("%s reaches from %v to %v, beyond an ear of the state ending at %v", g.ID, b.X, b.X+b.W, right)
		}
		first := g.Label.Y + firstLine/2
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
	if problems := Check(doc); len(problems) > 0 {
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
@enduml
`
	doc := Layout(parse(t, src, nil), Options{})
	for _, g := range groupsOf(doc, svgclass.Link) {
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
	if problems := Check(doc); len(problems) > 0 {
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
@enduml
`
	for _, dir := range []state.Direction{state.TopToBottom, state.LeftToRight} {
		t.Run(string(dir), func(t *testing.T) {
			doc := Layout(parse(t, src, nil), Options{Direction: dir})

			if problems := Check(doc); len(problems) > 0 {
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
@enduml
`
	doc := Layout(parse(t, src, nil), Options{})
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

func TestLayoutRecordsTheWayItsRanksGo(t *testing.T) {
	tests := map[string]struct {
		src  string
		opts Options
		want state.Direction
	}{
		"top to bottom by default":  {src: "@startuml\n[*] --> a\n@enduml\n", want: state.TopToBottom},
		"as the diagram says":       {src: "@startuml\nleft to right direction\n[*] --> a\n@enduml\n", want: state.LeftToRight},
		"as told, over the diagram": {src: "@startuml\nleft to right direction\n[*] --> a\n@enduml\n", opts: Options{Direction: state.TopToBottom}, want: state.TopToBottom},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := parse(t, tt.src, nil)

			doc := Layout(d, tt.opts)

			if doc.Direction != tt.want {
				t.Errorf("Direction = %q, want %q", doc.Direction, tt.want)
			}
		})
	}
}

func TestLayoutWritesTheGroupsInTheOrderOfTheirClasses(t *testing.T) {
	src := "@startuml\ntitle T\nstate \"O\" as o {\n  [*] --> x\n}\n[*] --> o\no --> [*] : done\nnote right of o : n\n@enduml\n"

	doc := Layout(parse(t, src, nil), Options{})

	if !slices.IsSortedFunc(doc.Groups, func(a, b Group) int { return classRank(a.Class) - classRank(b.Class) }) {
		var classes []string
		for _, g := range doc.Groups {
			classes = append(classes, g.Class)
		}
		t.Errorf("the groups are not in the order of classRank: %v", classes)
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
// records them to read by includeFile.
var sourcesIncluding = map[string]struct {
	src  string
	read []Included
}{
	"no !include": {
		src: "@startuml\n[*] --> a\na --> b\n@enduml\n",
	},
	"an !include of the diagram": {
		src:  "@startuml\n[*] --> a\na --> b\n!include more.puml\n@enduml\n",
		read: []Included{{From: "d.puml", Path: "more.puml", Name: "lib/more.puml", Text: includedFiles["more.puml"]}},
	},
	"an !include of an included file": {
		src: "@startuml\n[*] --> a\na --> b\n!include nested.puml\n@enduml\n",
		read: []Included{
			{From: "d.puml", Path: "nested.puml", Name: "lib/nested.puml", Text: includedFiles["nested.puml"]},
			{From: "lib/nested.puml", Path: "deeper.puml", Name: "lib/deeper.puml", Text: includedFiles["deeper.puml"]},
		},
	},
}

// includeFile reads an !include of includedFiles, by the name lib/ and its
// path.
func includeFile(_, path string) (string, []byte, error) {
	text, ok := includedFiles[path]
	if !ok {
		return "", nil, fmt.Errorf("no file %s", path)
	}
	return "lib/" + path, []byte(text), nil
}

func TestLayoutSourceCarriesTheSourceAndWhatItsIncludesRead(t *testing.T) {
	for name, tt := range sourcesIncluding {
		t.Run(name, func(t *testing.T) {
			// Execute
			doc, _, err := LayoutSource("d.puml", tt.src, includeFile, Options{})

			// Assert
			if err != nil {
				t.Fatalf("LayoutSource() error = %v", err)
			}
			want := &Source{Name: "d.puml", Text: tt.src, Includes: tt.read}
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
			doc, _, err := LayoutSource("d.puml", tt.src, includeFile, Options{})
			if err != nil {
				t.Fatalf("Setup: LayoutSource() error = %v", err)
			}

			// Execute
			again, _, err := LayoutSource(doc.Source.Name, doc.Source.Text, doc.Source.Includer(), Options{})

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
