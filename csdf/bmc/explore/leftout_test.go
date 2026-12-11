//go:generate sh testdata/generate.sh

package explore_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestLeftOutTellsTheConeOfAModelWithoutWalkingIt(t *testing.T) {
	// Setup
	m, err := explore.Load(bytes.NewReader(diagramJSON(t, "client_server_formal")))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := explore.LeftOut(m, protocol.Checks{})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]string{"server", "state"}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

// diagramJSON is the diagram of the example name as csdfpromote -format json
// prints it, kept in testdata by generate.sh.
func diagramJSON(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}
