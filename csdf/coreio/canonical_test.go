package coreio_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

func TestCanonicalOrdersStatesAndEdgesAsTheOldToolsPrinted(t *testing.T) {
	// Setup
	d := &core.Diagram{PostMode: core.PostModePredicate,
		States: []string{"b", "a"},
		Init:   "a",
		Edges: []core.Edge{
			{Src: "b", Dst: "a", Event: core.Event{Channel: "x"}},
			{Src: "a", Dst: "b", Event: core.Event{Channel: "y"}},
			{Src: "a", Dst: "b", Event: core.Event{Channel: "x"}, Guard: coretest.MustParse(t, "$v < 2")},
			{Src: "a", Dst: "b", Event: core.Event{Channel: "x"}, Guard: coretest.MustParse(t, "$v < 1")},
		},
	}
	wantStates := []string{"a", "b"}
	wantEdges := []core.Edge{d.Edges[3], d.Edges[2], d.Edges[1], d.Edges[0]}

	// Execute
	got, err := coreio.Canonical(d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(wantStates, got.States); diff != "" {
		t.Errorf("States (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantEdges, got.Edges, sameClauses); diff != "" {
		t.Errorf("Edges (-want +got):\n%s", diff)
	}
}

func TestCanonicalOrdersTheEndEdgesBySource(t *testing.T) {
	// Setup
	d := &core.Diagram{PostMode: core.PostModePredicate,
		States: []string{"a", "b"},
		Init:   "a",
		Ends: []core.End{
			{Src: "b", Drawn: []core.Position{{File: "d.puml", Line: 5}}},
			{Src: "a", Drawn: []core.Position{{File: "d.puml", Line: 6}}},
		},
	}
	want := []core.End{d.Ends[1], d.Ends[0]}

	// Execute
	got, err := coreio.Canonical(d)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got.Ends, sameClauses); diff != "" {
		t.Errorf("Ends (-want +got):\n%s", diff)
	}
}

func TestWriteCanonical(t *testing.T) {
	cases := []struct {
		name    string
		d       *core.Diagram
		want    string
		wantErr string
	}{
		{
			name: "states and edges written in the canonical order",
			d: &core.Diagram{PostMode: core.PostModePredicate,
				States: []string{"b", "a"},
				Init:   "a",
				Edges: []core.Edge{
					{Src: "b", Dst: "a", Event: core.Event{Channel: "x"}},
					{Src: "a", Dst: "b", Event: core.Event{Channel: "y"}},
				},
			},
			want: `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : y
b --> a : x
' CSDF-POST-MODE predicate
@enduml
`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := coreio.WriteCanonical(c.d)

			// Assert
			if c.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), c.wantErr) {
					t.Errorf("WriteCanonical: got %v, want an error containing %q", err, c.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("WriteCanonical (-want +got):\n%s", diff)
			}
		})
	}
}

func TestWriteCanonicalBytesKeepsTheHintsOfAnEdge(t *testing.T) {
	cases := map[string]struct{ source, want string }{
		"a global diagram": {
			source: strings.Replace(goStocks, "running --> running : TICK", "' CSDF-HINT-UNCHANGED c\nrunning --> running : TICK", 1),
			want:   "' CSDF-HINT-UNCHANGED c\nrunning --> running : TICK ; ; Tick($c)\n",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := coreio.WriteCanonicalBytes("test.puml", strings.NewReader(c.source))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(got, c.want) {
				t.Errorf("WriteCanonicalBytes = %s, want it to hold %q", got, c.want)
			}
		})
	}
}
