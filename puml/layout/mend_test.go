package layout

import (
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
func summary(doc, fresh Doc, m Mismatch) map[string][]string {
	tell := func(d Doc, gs []Group) []string {
		var out []string
		for _, g := range gs {
			out = append(out, told(d, g))
		}
		return out
	}
	out := map[string][]string{"missing": tell(fresh, m.Missing), "extra": tell(doc, m.Extra)}
	for _, r := range m.Relabelled {
		out["relabelled"] = append(out["relabelled"], told(doc, r.Drawn)+" => "+strings.TrimSuffix(textOf(r.Source), "|"))
	}
	return out
}

func told(d Doc, g Group) string {
	if g.Class != "link" {
		return g.Name
	}
	return nameOfID(d, g.From) + "->" + nameOfID(d, g.To) + " " + strings.TrimSuffix(textOf(g), "|")
}

func nameOfID(d Doc, id string) string {
	for _, g := range d.Groups {
		if g.ID == id {
			return g.Name
		}
	}
	return "?" + id
}

func TestCompareFindsTheDrawingOfItsSourceTheSame(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	m, fresh, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string][]string{"missing": nil, "extra": nil}, summary(doc, fresh, m)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCompareTellsWhatTheSourceHasAndTheDrawingLacks(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = strings.Replace(drawnSource, "@enduml", "b --> c : on\n@enduml", 1)
	m, fresh, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"missing": {"c", "b->c on"}, "extra": nil}
	if diff := cmp.Diff(want, summary(doc, fresh, m)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestCompareTellsWhatTheDrawingHasAndTheSourceLacks(t *testing.T) {
	doc := drawnFrom(t, drawnSource)
	doc.Source.Text = "@startuml\n[*] --> a\n@enduml\n"
	m, fresh, err := Compare(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"missing": nil, "extra": {"b", "a->b x", "a->b y", "b->a back"}}
	if diff := cmp.Diff(want, summary(doc, fresh, m)); diff != "" {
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
			m, fresh, err := Compare(doc)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, summary(doc, fresh, m)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCompareRefusesADrawingWithoutItsSource(t *testing.T) {
	doc := Layout(parse(t, drawnSource, nil), Options{})
	if _, _, err := Compare(doc); err == nil {
		t.Error("want an error, got nil")
	}
}
