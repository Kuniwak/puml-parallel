package eventlist_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/eventlist"
	"github.com/google/go-cmp/cmp"
)

func TestEntries(t *testing.T) {
	testCases := map[string]struct {
		Query eventlist.Query
		Want  []string
	}{
		"every channel":       {Query: eventlist.Query{}, Want: []string{"a", "b", "c"}},
		"the common channels": {Query: eventlist.Query{OnlyCommon: true}, Want: []string{"b"}},
		"every event":         {Query: eventlist.Query{Fields: true}, Want: []string{"a", "b", "c"}},
		"the common events":   {Query: eventlist.Query{Fields: true, OnlyCommon: true}, Want: []string{"b"}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			diagrams := []*core.Diagram{
				read(t, "@startuml\nstate \"A\" as A\n[*] --> A\nA --> A : a\nA --> A : b\n' CSDF-POST-MODE predicate\n@enduml\n"),
				read(t, "@startuml\nstate \"A\" as A\n[*] --> A\nA --> A : b\nA --> A : c\n' CSDF-POST-MODE predicate\n@enduml\n"),
			}

			// Execute
			got := eventlist.Entries(diagrams, tc.Query)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func read(t *testing.T, source string) *core.Diagram {
	t.Helper()
	d, err := coreio.ReadBytes("test.puml", strings.NewReader(source), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
