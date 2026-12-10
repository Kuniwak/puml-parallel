package coreio_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// TestTheJSONOfADiagramWritesItBack reads a CSDF, writes its diagram as
// JSON, reads that back and writes it as a CSDF again: the CSDF is the one
// the diagram read first writes, nothing the JSON could drop dropped.
func TestTheJSONOfADiagramWritesItBack(t *testing.T) {
	cases := map[string]string{
		"an observation":               "@startuml\n' CSDF-OBSERVE live = a\n' CSDF-OBSERVE x\nstate \"n\" as n\nstate \"a\" as a\na : x ; N\n[*] --> n\nn --> a : MAKE\n' CSDF-POST-MODE predicate\n@enduml\n",
		"a family's blocks and labels": "@startuml\nstate \"r\" as r {\n  r : xs ; K ⇸ V\n  state \"xs : (k : K) ⇸ V\" as rXs <<family>> {\n    state \"none\" as n\n    state \"live one\" as l\n    l : c ; N\n    ' CSDF-OBSERVE c\n    [*] --> n\n  }\n}\n[*] --> r\n' CSDF-POST-MODE predicate\n@enduml\n",
		"the hint of an exists":        "@startuml\nstate \"s\" as s\ns : n ; N\n[*] --> s : @exists(x : N) (@eq(n', x))\n' CSDF-POST-MODE predicate\n@enduml\n",
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, err := step2test.Read("test.puml", strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			want, err := coreio.Write(d)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			raw, err := core.MarshalDiagram(d)
			if err != nil {
				t.Fatal(err)
			}
			read, err := core.ReadDiagram(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}
			got, err := coreio.Write(read)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("the CSDF of the JSON read back (-want +got):\n%s", cmp.Diff(want, got))
			}
			if !reflect.DeepEqual(d, read) {
				t.Errorf("the diagram of the JSON read back (-want +got):\n%s", cmp.Diff(d, read))
			}
		})
	}
}
