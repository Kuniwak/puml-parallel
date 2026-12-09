package layout_test

import (
	"encoding/json"
	"errors"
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

const drawnSource = `@startuml
[*] --> a
a --> b : x
a --> b : y
b --> a : back
' CSDF-POST-MODE predicate
@enduml
`

// drawnFrom is the drawing of src, its source embedded, as pumllayout
// writes it.
func drawnFrom(t *testing.T, src string) layout.Doc {
	t.Helper()
	doc, _, err := layout.LayoutSource("", strings.NewReader(src), state.NoIncluder, layout.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// summary is a mismatch told by names: a state by its name, a link by the
// names of its ends and its label.
func summary(m layout.Mismatch) map[string][]string {
	tell := func(its []layout.Item) []string {
		var out []string
		for _, it := range its {
			out = append(out, told(it))
		}
		return out
	}
	out := map[string][]string{"missing": tell(m.Missing), "extra": tell(m.Extra)}
	for _, r := range m.Relabelled() {
		out["relabelled"] = append(out["relabelled"], told(layout.Item{Group: r.Drawn, Ends: r.Ends})+" => "+r.Source.Text())
	}
	return out
}

func told(it layout.Item) string {
	if it.Class != svgclass.Link {
		return it.Name
	}
	return it.Ends.From + "->" + it.Ends.To + " " + it.Text()
}

func TestCompareTellsHowTheDrawingDiffersFromItsSource(t *testing.T) {
	tests := map[string]struct {
		src  string
		want map[string][]string
	}{
		"the source drawn": {
			src:  drawnSource,
			want: map[string][]string{"missing": nil, "extra": nil},
		},
		"what the source has and the drawing lacks": {
			src:  strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1),
			want: map[string][]string{"missing": {"c", "b->c on"}, "extra": nil},
		},
		"what the drawing has and the source lacks": {
			src:  "@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want: map[string][]string{"missing": nil, "extra": {"b", "a->b x", "a->b y", "b->a back"}},
		},
		"edges of the same ends swapped": {
			src:  strings.Replace(drawnSource, "a --> b : x\na --> b : y", "a --> b : y\na --> b : x", 1),
			want: map[string][]string{"missing": nil, "extra": nil},
		},
		"a label rewritten": {
			src:  strings.Replace(drawnSource, "a --> b : x\n", "a --> b : x2\n", 1),
			want: map[string][]string{"missing": nil, "extra": nil, "relabelled": {"a->b x => x2"}},
		},
		"an edge removed of two of the same ends": {
			src:  strings.Replace(drawnSource, "a --> b : x\n", "", 1),
			want: map[string][]string{"missing": nil, "extra": {"a->b x"}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := drawnFrom(t, drawnSource)
			doc.Source.Text = tt.src

			// Execute
			m, err := layout.Compare(doc)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, summary(m)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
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
' CSDF-POST-MODE predicate
@enduml
`

var leftToRight = strings.Replace(nestedSource, "@startuml\n", "@startuml\nleft to right direction\n", 1)

const secondComposite = "state \"Second\" as second {\n  [*] --> p\n  p --> q\n}\nafter --> second\n@enduml"

// edits are drawings, each with the source edited after it was drawn.
var edits = map[string]struct{ drawn, src string }{
	"what the source lacks removed":          {drawnSource, "@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n"},
	"a label rewritten, a line added above":  {drawnSource, strings.Replace(strings.Replace(drawnSource, "a --> b : x\n", "a --> b : x2\n", 1), "@startuml\n", "@startuml\n' a line more\n", 1)},
	"a state added at the top":               {drawnSource, strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1)},
	"a state added inside a composite state": {nestedSource, strings.Replace(nestedSource, "  x --> y : go\n", "  x --> y : go\n  y --> z : on\n", 1)},
	"a composite state added":                {nestedSource, strings.Replace(nestedSource, "@enduml", secondComposite, 1)},
	"a composite state added, left to right": {leftToRight, strings.Replace(leftToRight, "@enduml", secondComposite, 1)},
	"a self-loop added beside one":           {nestedSource, strings.Replace(nestedSource, "@enduml", "after --> after : tock\n@enduml", 1)},
}

// editedBy is the drawing of the edit of edits named name, failing t when
// edits has none of that name.
func editedBy(t *testing.T, name string) layout.Doc {
	t.Helper()
	e, ok := edits[name]
	if !ok {
		t.Fatalf("Setup: edits has no edit %q", name)
	}
	return edited(t, e.drawn, e.src)
}

// edited is the drawing of drawn carrying src as its source.
func edited(t *testing.T, drawn, src string) layout.Doc {
	t.Helper()
	doc := drawnFrom(t, drawn)
	doc.Source.Text = src
	return doc
}

// mend is doc mended, failing t on an error.
func mend(t *testing.T, doc layout.Doc) layout.Doc {
	t.Helper()
	out, _, err := layout.Mend(doc)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// overlapsIn are the problems Check finds of a box over another or out of
// the drawing.
func overlapsIn(doc layout.Doc) []layoutcheck.Problem {
	var out []layoutcheck.Problem
	for _, p := range layoutcheck.Check(doc) {
		if p.Kind == layoutcheck.Overlap || p.Kind == layoutcheck.OutOfBounds {
			out = append(out, p)
		}
	}
	return out
}

func TestMendMakesADrawingAgreeWithItsSourceDrawingNoBoxOverAnother(t *testing.T) {
	for name, e := range edits {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := edited(t, e.drawn, e.src)

			// Execute
			out := mend(t, doc)

			// Assert
			m, err := layout.Compare(out)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(map[string][]string{"missing": nil, "extra": nil}, summary(m)); diff != "" {
				t.Errorf("the drawing mended differs from its source (-want +got):\n%s", diff)
			}
			if p := overlapsIn(out); len(p) > 0 {
				t.Errorf("Check() = %v", p)
			}
		})
	}
}

func TestMendChangesNothingOfADrawingMended(t *testing.T) {
	for name, e := range edits {
		t.Run(name, func(t *testing.T) {
			// Setup
			once := mend(t, edited(t, e.drawn, e.src))

			// Execute
			twice := mend(t, once)

			// Assert
			if diff := cmp.Diff(once, twice); diff != "" {
				t.Errorf("mending again changed the drawing (-once +twice):\n%s", diff)
			}
		})
	}
}

func TestMendLeavesTheDrawingItIsGivenAsItWas(t *testing.T) {
	for name, e := range edits {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := edited(t, e.drawn, e.src)
			was, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			mend(t, doc)

			// Assert
			now, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(was), string(now)); diff != "" {
				t.Errorf("Mend changed the drawing it was given (-was +now):\n%s", diff)
			}
		})
	}
}

// unmoved fails t unless the states of the names are where they were.
func unmoved(t *testing.T, was, now layout.Doc, names ...string) {
	t.Helper()
	for _, name := range names {
		if diff := cmp.Diff(stateNamed(t, was, name).Box, stateNamed(t, now, name).Box); diff != "" {
			t.Errorf("%s moved (-was +now):\n%s", name, diff)
		}
	}
}

// laidOutInside checks that the composite state second was added with p
// and q inside it, q after p as after says the drawing goes.
func laidOutInside(after func(p, q layout.Rect) bool) func(t *testing.T, was, out layout.Doc) {
	return func(t *testing.T, _, out layout.Doc) {
		second := stateNamed(t, out, "second")
		if second.Class != svgclass.Cluster {
			t.Fatalf("second is a %q", second.Class)
		}
		p, q := stateNamed(t, out, "second.p").Box, stateNamed(t, out, "second.q").Box
		for _, r := range []layout.Rect{p, q} {
			if !r.Inside(second.Box) {
				t.Errorf("%v is not inside second %v", r, second.Box)
			}
		}
		if !after(p, q) {
			t.Errorf("q %v is not after p %v", q, p)
		}
	}
}

func TestMendPlacesWhatItAddsAndRemoves(t *testing.T) {
	tests := map[string]struct {
		edit string
		// check fails t unless out, the drawing was mended, is as the row says.
		check func(t *testing.T, was, out layout.Doc)
	}{
		"what the source lacks removed, nothing else moved": {
			edit: "what the source lacks removed",
			check: func(t *testing.T, was, out layout.Doc) {
				unmoved(t, was, out, "a", ".start.")
				if n := len(out.GroupsOf(svgclass.Link)); n != 1 {
					t.Errorf("want the one link left, got %d", n)
				}
			},
		},
		"a state added below what the drawing draws, nothing moved": {
			edit: "a state added at the top",
			check: func(t *testing.T, was, out layout.Doc) {
				unmoved(t, was, out, "a", "b", ".start.")
				if c, b := stateNamed(t, out, "c").Box, stateNamed(t, was, "b").Box; c.Y < b.Y+b.H {
					t.Errorf("c is at %v, want it below b, %v", c, b)
				}
			},
		},
		"a state added inside its composite state, what is below moved down": {
			edit: "a state added inside a composite state",
			check: func(t *testing.T, was, out layout.Doc) {
				outer, z := stateNamed(t, out, "outer"), stateNamed(t, out, "outer.z")
				if !z.Box.Inside(outer.Box) {
					t.Errorf("z %v is not inside outer %v", z.Box, outer.Box)
				}
				grown := outer.Box.H - stateNamed(t, was, "outer").Box.H
				if grown <= 0 {
					t.Fatalf("outer did not grow: %v", outer.Box)
				}
				if before, now := stateNamed(t, was, "after").Box, stateNamed(t, out, "after").Box; math.Abs(now.Y-(before.Y+grown)) > 0.011 || now.X != before.X {
					t.Errorf("after is at %v, want %v moved down by %v", now, before, grown)
				}
				unmoved(t, was, out, "outer.x", "outer.y")
			},
		},
		"a self-loop added around the loops of its state": {
			edit: "a self-loop added beside one",
			check: func(t *testing.T, was, out layout.Doc) {
				after := stateNamed(t, out, "after").ID
				var rights []float64
				for _, g := range out.GroupsOf(svgclass.Link) {
					if g.From == after && g.To == after {
						rights = append(rights, g.Box.X+g.Box.W)
					}
				}
				if len(rights) != 2 || rights[1] <= rights[0] {
					t.Errorf("want the loop added right of the loop drawn, got the loops reaching %v", rights)
				}
			},
		},
		"a link relabelled where it is, its line kept": {
			edit: "a label rewritten, a line added above",
			check: func(t *testing.T, was, out layout.Doc) {
				links := was.GroupsOf(svgclass.Link)
				i := slices.IndexFunc(links, func(g layout.Group) bool { return g.Text() == "x" })
				if i < 0 {
					t.Fatal("no link reads x")
				}
				before := links[i]
				now, ok := out.GroupByID(before.ID)
				if !ok {
					t.Fatalf("the link %s is not drawn after mending", before.ID)
				}
				if now.Text() != "x2" {
					t.Fatalf("the link reads %q, want x2", now.Text())
				}
				if diff := cmp.Diff(before.Shapes[:2], now.Shapes[:2]); diff != "" {
					t.Errorf("the line or its head moved (-was +now):\n%s", diff)
				}
				if now.Label.X != before.Label.X || now.Label.Y != before.Label.Y {
					t.Errorf("the label moved from %v to %v", *before.Label, *now.Label)
				}
				if now.Line != before.Line+1 {
					t.Errorf("the link is at line %d, want %d, where the source now writes it", now.Line, before.Line+1)
				}
			},
		},
		"a composite state added, laid out top to bottom": {
			edit:  "a composite state added",
			check: laidOutInside(func(p, q layout.Rect) bool { return q.Y >= p.Y+p.H }),
		},
		"a composite state added, laid out left to right": {
			edit:  "a composite state added, left to right",
			check: laidOutInside(func(p, q layout.Rect) bool { return q.X >= p.X+p.W }),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := editedBy(t, tt.edit)

			// Execute
			out := mend(t, doc)

			// Assert
			tt.check(t, doc, out)
		})
	}
}

func TestCompareReadsTheSourceWithoutLayingItOut(t *testing.T) {
	// Setup
	doc := editedBy(t, "a state added at the top")

	// Execute
	m, err := layout.Compare(doc)

	// Assert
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

func TestCompareRefusesADrawingItCannotMatchWithItsSource(t *testing.T) {
	tests := map[string]struct {
		edit   func(t *testing.T, doc *layout.Doc)
		want   string
		wantIs error
	}{
		"a drawing without its source": {
			edit:   func(_ *testing.T, doc *layout.Doc) { doc.Source = nil },
			wantIs: layout.ErrNoSource,
		},
		"a way the ranks go no drawing has": {
			edit: func(_ *testing.T, doc *layout.Doc) { doc.Direction = "BT" },
			want: `"BT"`,
		},
		"a state drawn twice": {
			edit: func(t *testing.T, doc *layout.Doc) {
				twice := stateNamed(t, *doc, "a")
				twice.ID = "ent0099"
				doc.Groups = append(doc.Groups, twice)
			},
			want: `the state "a" twice`,
		},
		"a link from a state not drawn": {
			edit: func(_ *testing.T, doc *layout.Doc) { linkOf(doc).From = "ent0099" },
			want: `"ent0099"`,
		},
		"a link to a state not drawn": {
			edit: func(_ *testing.T, doc *layout.Doc) { linkOf(doc).To = "ent0099" },
			want: `"ent0099"`,
		},
		"a group of a class no drawing has": {
			edit: func(_ *testing.T, doc *layout.Doc) { doc.Groups[0].Class = "ghost" },
			want: `"ghost"`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := drawnFrom(t, drawnSource)
			tt.edit(t, &doc)

			// Execute
			_, err := layout.Compare(doc)

			// Assert
			if tt.wantIs != nil {
				if !errors.Is(err, tt.wantIs) {
					t.Errorf("want %v, got %v", tt.wantIs, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("want an error telling %s, got %v", tt.want, err)
			}
		})
	}
}

// linkOf is the first link doc draws.
func linkOf(doc *layout.Doc) *layout.Group {
	return &doc.Groups[slices.IndexFunc(doc.Groups, func(g layout.Group) bool { return g.Class == svgclass.Link })]
}

func TestMendRefusesToRelabelALinkThatDrawsNoLineAsSegSays(t *testing.T) {
	tests := map[string]func(shapes []layout.Shape) []layout.Shape{
		"no line": func(shapes []layout.Shape) []layout.Shape {
			return slices.DeleteFunc(shapes, func(s layout.Shape) bool { return s.Part == layout.PartLine })
		},
		"a line of no points": func(shapes []layout.Shape) []layout.Shape {
			for i := range shapes {
				if shapes[i].Part == layout.PartLine {
					shapes[i].D = nil
				}
			}
			return shapes
		},
		"a line of a curve short of points": func(shapes []layout.Shape) []layout.Shape {
			for i := range shapes {
				if shapes[i].Part == layout.PartLine && shapes[i].Kind == "path" {
					shapes[i].D = []layout.Seg{{Op: "M", Pts: []layout.Point{{}}}, {Op: "C", Pts: []layout.Point{{X: 1, Y: 1}}}}
				}
			}
			return shapes
		},
	}
	for name, unline := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			doc := edited(t, drawnSource, strings.Replace(drawnSource, "a --> b : x\n", "a --> b : x2\n", 1))
			link := &doc.Groups[slices.IndexFunc(doc.Groups, func(g layout.Group) bool { return g.Text() == "x" })]
			link.Shapes = unline(slices.Clone(link.Shapes))

			// Execute
			_, _, err := layout.Mend(doc)

			// Assert
			if err == nil || !strings.Contains(err.Error(), link.ID) {
				t.Errorf("want an error naming the link %s, got %v", link.ID, err)
			}
		})
	}
}
