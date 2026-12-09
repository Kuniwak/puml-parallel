package gluelaunch_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/google/go-cmp/cmp"
)

func TestPropertyReadsAskNoGlueOfChecksDataOfNoProperty(t *testing.T) {
	// Setup: no glue given, none on the PATH.
	env := func(string) string { return "" }

	// Execute
	got, err := gluelaunch.PropertyReads(gluelaunch.GivenGlues{}, &core.Language{Name: "go"}, strings.NewReader(`{"csdf-checks": 1, "types": {}}`), env, io.Discard)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(glue.Checks{}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestPropertyReadsRefuseAnInvariantNoGlueTellsTheReadsOf(t *testing.T) {
	// Setup: no glue given, none on the PATH.
	env := func(string) string { return "" }
	data := []byte(`{"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "I"}]}`)

	// Execute
	_, err := gluelaunch.PropertyReads(gluelaunch.GivenGlues{}, &core.Language{Name: "go"}, bytes.NewReader(data), env, io.Discard)

	// Verify
	if err == nil || !strings.Contains(err.Error(), "whose reads only their glue tells") {
		t.Errorf("err = %v, want a refusal naming the glue", err)
	}
}
