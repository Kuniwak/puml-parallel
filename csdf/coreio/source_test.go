package coreio_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

const sourceGlobal = `@startuml
state "on" as on {
  on : members ; MemberId ⇸ Member
  state "members : (id : MemberId) ⇸ Member" as onMembers <<promote>> {
    !include local/M.puml
  }
}
state "off" as off {
  off : members ; MemberId ⇸ Member
}
[*] --> on
on --> off : PAUSE
' CSDF-POST-MODE predicate
@enduml
`

const sourceLocal = `@startuml M
state "none" as memNone
state "active" as memActive
[*] --> memNone
memNone --> memActive : OPEN
' CSDF-POST-MODE predicate
@enduml
`

const sourcePlain = `@startuml
state "a" as a
state "b" as b
[*] --> a
a --> b : GO
' CSDF-POST-MODE predicate
@enduml
`

func TestReadTreeDiagram(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		wantInit  string
		wantLine  int
		wantEvent string
	}{
		{"plain", sourcePlain, "a", 4, "GO"},
		{"global with an include", sourceGlobal, "on", 11, "PAUSE"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			include := coreio.SourcesIncluder(map[string]string{"local/M.puml": sourceLocal})
			tree, err := csdf.Parse("", strings.NewReader(c.source))
			if err != nil {
				t.Fatalf("Setup: csdf.Parse error = %v", err)
			}

			// Execute
			d, err := coreio.ReadTreeDiagram("test.puml", tree, include, coreio.NoLift, core.PredicatePostModes)

			// Assert
			if err != nil {
				t.Fatalf("ReadTreeDiagram() error = %v", err)
			}
			if line := core.LineIn(d.InitDrawn, "test.puml"); d.Init != c.wantInit || line != c.wantLine {
				t.Errorf("Init, the line of the start edge = %q, %d, want %q, %d", d.Init, line, c.wantInit, c.wantLine)
			}
			if len(d.Edges) != 1 || d.Edges[0].Event.Channel != c.wantEvent {
				t.Errorf("Edges = %+v, want one edge of %s", d.Edges, c.wantEvent)
			}
		})
	}
}
