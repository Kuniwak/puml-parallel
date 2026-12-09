package tracechk_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestGraphEnabledShapes(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader("@startuml\nstate \"a\" as a\nstate \"b\" as b\nb : n ; n\nstate \"c\" as c\n[*] --> a\na --> b : in?k ; ; $n' = $k\na --> c : in?j\na --> c : tau\nb --> a : out!n\nnote as channels\n  channel in : k\n  channel out : n\nend note\n' CSDF-POST-MODE predicate\n@enduml\n"))
	g := tracechk.GraphOf(d)

	// Execute
	got := g.EnabledShapes(map[string]bool{"a": true, "b": true})

	// Assert
	want := []core.Event{edge(t, d, "a --> b").Event, edge(t, d, "b --> a").Event}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

// cycle is a diagram where a does x into b, b steps by tau into c, and c does
// y back into a.
const cycle = "@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : x\nb --> c : tau\nc --> a : y\n' CSDF-POST-MODE predicate\n@enduml\n"

func TestGraphAfter(t *testing.T) {
	terminating := "@startuml\nstate \"a\" as a\n[*] --> a\na --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"
	testCases := map[string]struct {
		Diagram string
		Event   string
		Want    map[string]bool
	}{
		"an event is followed by the tau closure of its targets": {Diagram: cycle, Event: "x", Want: map[string]bool{"b": true, "c": true}},
		"an event no state has an edge for leads nowhere":        {Diagram: cycle, Event: "y", Want: map[string]bool{}},
		"✓ leads to Omega": {Diagram: terminating, Event: "✓", Want: map[string]bool{core.Omega: true}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			g := tracechk.GraphOf(step2test.MustRead(t, "test.puml", strings.NewReader(tc.Diagram)))

			// Execute
			got := g.After(map[string]bool{"a": true}, tc.Event)

			// Assert
			if diff := cmp.Diff(tc.Want, got, cmpopts.EquateEmpty()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestGraphStable(t *testing.T) {
	testCases := map[string]struct {
		State string
		Want  bool
	}{
		"a state with a tau edge is unstable": {State: "b", Want: false},
		"a state with no tau edge is stable":  {State: "c", Want: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			g := tracechk.GraphOf(step2test.MustRead(t, "test.puml", strings.NewReader(cycle)))

			// Execute
			got := g.Stable(tc.State)

			// Assert
			if got != tc.Want {
				t.Errorf("Stable(%q) = %v, want %v", tc.State, got, tc.Want)
			}
		})
	}
}

func TestGraphRefuses(t *testing.T) {
	testCases := map[string]struct {
		Event string
		Want  bool
	}{
		"a state refuses an event it has no edge for": {Event: "x", Want: true},
		"a state does not refuse an event it does":    {Event: "y", Want: false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			g := tracechk.GraphOf(step2test.MustRead(t, "test.puml", strings.NewReader(cycle)))

			// Execute
			got := g.Refuses("c", []string{tc.Event})

			// Assert
			if got != tc.Want {
				t.Errorf("Refuses(c, %q) = %v, want %v", tc.Event, got, tc.Want)
			}
		})
	}
}

func TestGraphBlockers(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader(cycle))
	g := tracechk.GraphOf(d)

	// Execute
	got := g.Blockers("b", []string{"y"})

	// Assert
	if diff := cmp.Diff([]core.Edge{edge(t, d, "b --> c")}, got); diff != "" {
		t.Error(diff)
	}
}

func TestEnabled(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader("@startuml\nstate \"a\" as a\nstate \"b\" as b\n[*] --> a\na --> b : x ; false\nb --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"))
	guarded := edge(t, d, "a --> b")
	byObligation, err := obligation.Enabled(*d, guarded)
	if err != nil {
		t.Fatal(err)
	}
	testCases := map[string]struct {
		Edge core.Edge
		Want logic.Formula
	}{
		"an edge is enabled as obligation.Enabled says": {Edge: guarded, Want: byObligation},
		"the ✓ edge of an end edge always is":           {Edge: tracechk.GraphOf(d)["b"][0], Want: logic.True},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tracechk.Enabled(d, tc.Edge)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.Want) {
				t.Errorf("Enabled = %#v, want %#v", got, tc.Want)
			}
		})
	}
}

func TestEndOf(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader("@startuml\nstate \"a\" as a\nstate \"b\" as b\nstate \"c\" as c\n[*] --> a\na --> b : x\na --> c : y\nb --> [*]\nc --> [*]\n' CSDF-POST-MODE predicate\n@enduml\n"))
	g := tracechk.GraphOf(d)
	testCases := map[string]struct {
		Edge   core.Edge
		Want   int
		WantOK bool
	}{
		"the ✓ edge of the first end edge":    {Edge: g["b"][0], Want: 0, WantOK: true},
		"the ✓ edge of the second end edge":   {Edge: g["c"][0], Want: 1, WantOK: true},
		"an edge of the diagram is no ✓ edge": {Edge: g["a"][0], Want: -1, WantOK: false},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, ok := tracechk.EndOf(d, tc.Edge)

			// Assert
			if got != tc.Want || ok != tc.WantOK {
				t.Errorf("EndOf = %d, %v, want %d, %v", got, ok, tc.Want, tc.WantOK)
			}
		})
	}
}

func TestEnded(t *testing.T) {
	testCases := map[string]struct {
		Events []string
		Want   bool
	}{
		"the empty trace has not ended":     {Events: []string{}, Want: false},
		"a trace of visible events has not": {Events: []string{"x"}, Want: false},
		"a trace ending in ✓ has":           {Events: []string{"x", "✓"}, Want: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := tracechk.Ended(tc.Events)

			// Assert
			if got != tc.Want {
				t.Errorf("Ended(%q) = %v, want %v", tc.Events, got, tc.Want)
			}
		})
	}
}

func TestRefusePseudo(t *testing.T) {
	testCases := map[string]struct {
		Event   string
		WantErr bool
	}{
		"a visible event is let through": {Event: "x", WantErr: false},
		"✓ is let through":               {Event: "✓", WantErr: false},
		"[*] is refused":                 {Event: "[*]", WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tracechk.RefusePseudo(tc.Event)

			// Assert
			if (err != nil) != tc.WantErr {
				t.Errorf("RefusePseudo(%q) = %v, want an error: %v", tc.Event, err, tc.WantErr)
			}
		})
	}
}
