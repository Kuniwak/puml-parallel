package layout

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const drawnSource = `@startuml
[*] --> a
a --> b : x
a --> b : y
b --> a : back
@enduml
`

// drawnFrom is the drawing of src, its source embedded, as pumllayout
// writes it.
func drawnFrom(t *testing.T, src string) Doc {
	t.Helper()
	doc := Layout(parse(t, src, nil), Options{})
	doc.Source = &Source{Text: src}
	return doc
}

// summary is a mismatch told by names: a state by its name, a link by the
// names of its ends and its label.
func summary(m Mismatch) map[string][]string {
	tell := func(its []Item) []string {
		var out []string
		for _, it := range its {
			out = append(out, told(it))
		}
		return out
	}
	out := map[string][]string{"missing": tell(m.Missing), "extra": tell(m.Extra)}
	for _, r := range m.Relabelled() {
		out["relabelled"] = append(out["relabelled"], told(Item{Group: r.Drawn, Ends: r.Ends})+" => "+strings.TrimSuffix(textOf(r.Source), "|"))
	}
	return out
}

func told(it Item) string {
	if it.Class != "link" {
		return it.Name
	}
	return it.Ends.From + "->" + it.Ends.To + " " + strings.TrimSuffix(textOf(it.Group), "|")
}

func TestCompareFindsTheDrawingOfItsSourceTheSame(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	m, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string][]string{"missing": nil, "extra": nil}, summary(m)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCompareTellsWhatTheSourceHasAndTheDrawingLacks(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1)
	m, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"missing": {"c", "b->c on"}, "extra": nil}
	if diff := cmp.Diff(want, summary(m)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCompareTellsWhatTheDrawingHasAndTheSourceLacks(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = "@startuml\n[*] --> a\n@enduml\n"
	m, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"missing": nil, "extra": {"b", "a->b x", "a->b y", "b->a back"}}
	if diff := cmp.Diff(want, summary(m)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCompareMatchesEdgesOfTheSameEndsByLabelThenInOrder(t *testing.T) {
	tests := map[string]struct {
		src  string
		want map[string][]string
	}{
		"lines swapped": {
			src:  strings.Replace(drawnSource, "a --> b : x\na --> b : y", "a --> b : y\na --> b : x", 1),
			want: map[string][]string{"missing": nil, "extra": nil},
		},
		"a label rewritten": {
			src:  strings.Replace(drawnSource, "a --> b : x\n", "a --> b : x2\n", 1),
			want: map[string][]string{"missing": nil, "extra": nil, "relabelled": {"a->b x => x2"}},
		},
		"an edge removed of two": {
			src:  strings.Replace(drawnSource, "a --> b : x\n", "", 1),
			want: map[string][]string{"missing": nil, "extra": {"a->b x"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			doc := drawnFrom(t, drawnSource)
			doc.Source.Text = tt.src
			m, err := Compare(doc)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, summary(m)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCompareRefusesADrawingWithoutItsSource(t *testing.T) {
	doc := Layout(parse(t, drawnSource, nil), Options{})
	if _, err := Compare(doc); !errors.Is(err, ErrNoSource) {
		t.Errorf("want ErrNoSource, got %v", err)
	}
}

// agrees fails t unless doc agrees with its source.
func agrees(t *testing.T, doc Doc) {
	t.Helper()
	m, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string][]string{"missing": nil, "extra": nil}, summary(m)); diff != "" {
		t.Errorf("the mended drawing differs from its source (-want +got):\n%s", diff)
	}
}

func TestMendRemovesWhatTheSourceLacksAndMovesNothingElse(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = "@startuml\n[*] --> a\n@enduml\n"
	mended, _, err := Mend(doc)
	if err != nil {
		t.Fatal(err)
	}
	agrees(t, mended)
	for _, name := range []string{"a", ".start."} {
		if diff := cmp.Diff(byName(doc, name), byName(mended, name)); diff != "" {
			t.Errorf("%s moved (-was +now):\n%s", name, diff)
		}
	}
	if n := len(groupsOf(mended, "link")); n != 1 {
		t.Errorf("want the one link left, got %d", n)
	}
}

func TestMendRelabelsALinkWhereItIsAndKeepsItsLine(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = strings.Replace(strings.Replace(drawnSource, "a --> b : x\n", "a --> b : x2\n", 1), "@startuml\n", "@startuml\n' a line more\n", 1)
	mended, _, err := Mend(doc)
	if err != nil {
		t.Fatal(err)
	}
	agrees(t, mended)
	var was, now Group
	for i, g := range doc.Groups {
		if g.Class == "link" && g.Text() == "x" {
			was, now = g, mended.Groups[i]
		}
	}
	if now.Text() != "x2" {
		t.Fatalf("the link reads %q, want x2", now.Text())
	}
	if diff := cmp.Diff(was.Shapes[:2], now.Shapes[:2]); diff != "" {
		t.Errorf("the line or its head moved (-was +now):\n%s", diff)
	}
	if now.Label.X != was.Label.X || now.Label.Y != was.Label.Y {
		t.Errorf("the label moved from %v to %v", *was.Label, *now.Label)
	}
	if now.Line != was.Line+1 {
		t.Errorf("the link is at line %d, want %d, where the source now writes it", now.Line, was.Line+1)
	}
}

func TestCompareReadsTheSourceWithoutLayingItOut(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1)
	m, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range m.Missing {
		for _, s := range g.Shapes {
			if s.Kind != "text" {
				t.Errorf("%s %s has a %s: the source was laid out", g.Class, g.Name, s.Kind)
			}
		}
	}
}

// overlapsIn are the problems Check finds of a box over another or out of
// the drawing.
func overlapsIn(doc Doc) []Problem {
	var out []Problem
	for _, p := range Check(doc) {
		if p.Kind == Overlap || p.Kind == OutOfBounds {
			out = append(out, p)
		}
	}
	return out
}

func TestMendAddsAStateBelowWhatTheDrawingDrawsMovingNothing(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1)
	mended, _, err := Mend(doc)
	if err != nil {
		t.Fatal(err)
	}
	agrees(t, mended)
	for _, name := range []string{"a", "b", ".start."} {
		if diff := cmp.Diff(byName(doc, name).Box, byName(mended, name).Box); diff != "" {
			t.Errorf("%s moved (-was +now):\n%s", name, diff)
		}
	}
	c := byName(mended, "c")
	if c.Box.Y < byName(doc, "b").Box.Y+byName(doc, "b").Box.H {
		t.Errorf("c is at %v, want it below b, %v", c.Box, byName(doc, "b").Box)
	}
	if p := overlapsIn(mended); len(p) > 0 {
		t.Errorf("Check() = %v", p)
	}
	again, _, err := Mend(mended)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(mended, again); diff != "" {
		t.Errorf("mending again changed the drawing (-once +twice):\n%s", diff)
	}
}

const nestedSource = `@startuml
state "Outer" as outer {
  [*] --> x
  x --> y : go
}
[*] --> outer
outer --> after : done
after --> after : tick
@enduml
`

// mended is the drawing of drawn mended toward src, failing t unless it
// agrees with src, has no box over another and mends again into itself.
func mended(t *testing.T, drawn, src string) (Doc, Doc) {
	t.Helper()
	doc := drawnFrom(t, drawn)
	doc.Source.Text = src
	out, _, err := Mend(doc)
	if err != nil {
		t.Fatal(err)
	}
	agrees(t, out)
	if p := overlapsIn(out); len(p) > 0 {
		t.Errorf("Check() = %v", p)
	}
	again, _, err := Mend(out)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(out, again); diff != "" {
		t.Errorf("mending again changed the drawing (-once +twice):\n%s", diff)
	}
	return doc, out
}

func TestMendAddsAStateInsideItsCompositeStateMovingWhatIsBelowDown(t *testing.T) {
	doc, out := mended(t, nestedSource, strings.Replace(nestedSource, "  x --> y : go\n", "  x --> y : go\n  y --> z : on\n", 1))
	outer, z := byName(out, "outer"), byName(out, "outer.z")
	if !inside(z.Box, outer.Box) {
		t.Errorf("z %v is not inside outer %v", z.Box, outer.Box)
	}
	grown := outer.Box.H - byName(doc, "outer").Box.H
	if grown <= 0 {
		t.Fatalf("outer did not grow: %v", outer.Box)
	}
	if was, now := byName(doc, "after").Box, byName(out, "after").Box; math.Abs(now.Y-(was.Y+grown)) > 0.011 || now.X != was.X {
		t.Errorf("after is at %v, want %v moved down by %v", now, was, grown)
	}
	for _, name := range []string{"outer.x", "outer.y"} {
		if diff := cmp.Diff(byName(doc, name).Box, byName(out, name).Box); diff != "" {
			t.Errorf("%s moved (-was +now):\n%s", name, diff)
		}
	}
}

func TestMendAddsACompositeStateLaidOutInside(t *testing.T) {
	_, out := mended(t, nestedSource, strings.Replace(nestedSource, "@enduml", "state \"Second\" as second {\n  [*] --> p\n  p --> q\n}\nafter --> second\n@enduml", 1))
	second := byName(out, "second")
	if second.Class != "cluster" {
		t.Fatalf("second is a %q", second.Class)
	}
	for _, name := range []string{"second.p", "second.q"} {
		if !inside(byName(out, name).Box, second.Box) {
			t.Errorf("%s %v is not inside second %v", name, byName(out, name).Box, second.Box)
		}
	}
}

func TestMendAddsASelfLoop(t *testing.T) {
	mended(t, nestedSource, strings.Replace(nestedSource, "@enduml", "after --> after : tock\n@enduml", 1))
}

func TestMendLeavesTheDrawingItIsGivenAsItWas(t *testing.T) {
	doc := drawnFrom(t, nestedSource)
	doc.Source.Text = strings.Replace(nestedSource, "  x --> y : go\n", "  x --> y : went\n  y --> z : on\n", 1)
	was, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := Mend(doc); err != nil {
		t.Fatal(err)
	}

	now, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(was), string(now)); diff != "" {
		t.Errorf("Mend changed the drawing it was given (-was +now):\n%s", diff)
	}
}

func TestMendLaysACompositeStateAddedOutTheWayTheDrawingGoes(t *testing.T) {
	lr := strings.Replace(nestedSource, "@startuml\n", "@startuml\nleft to right direction\n", 1)
	_, out := mended(t, lr, strings.Replace(lr, "@enduml", "state \"Second\" as second {\n  [*] --> p\n  p --> q\n}\nafter --> second\n@enduml", 1))

	p, q := byName(out, "second.p").Box, byName(out, "second.q").Box
	if q.X < p.X+p.W {
		t.Errorf("q %v is not right of p %v", q, p)
	}
}

func TestCompareRefusesADrawingThatDrawsAStateTwice(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	twice := byName(doc, "a")
	twice.ID = "ent0099"
	doc.Groups = append(doc.Groups, twice)

	_, err := Compare(doc)

	if err == nil || !strings.Contains(err.Error(), `"a"`) {
		t.Errorf("want an error naming the state a, got %v", err)
	}
}
