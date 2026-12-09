package explore_test

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func TestLeftOutTellsTheConeOfAModelWithoutWalkingIt(t *testing.T) {
	// Setup
	m, err := explore.Load(bytes.NewReader(diagramJSON(t, "client_server_formal")))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := explore.LeftOut(m, glue.Checks{})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]string{"server", "state"}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}
