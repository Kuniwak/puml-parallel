package proofobligation_test

import (
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofmodel"
	"github.com/Kuniwak/puml-parallel/v14/csdf/proofobligation"
	"github.com/google/go-cmp/cmp"
)

// glue is a fake proof glue answering emit with the model file of the
// theory it is asked for, and obligation with the theorem file.
func glue(t *testing.T) *protocol.Client {
	t.Helper()
	c, err := protocol.Start(bmcgluetest.FakeThen(`{"language": "fake", "protocol": 3, "provides": ["proof", "emit"]}`,
		`while read line; do case "$line" in
  *'"theory":"Csdf_Spec"'*) printf '%s\n' '{"files": {"Csdf_Spec.thy": "spec"}}';;
  *'"theory":"Csdf_Impl"'*) printf '%s\n' '{"files": {"Csdf_Impl.thy": "impl"}}';;
  *'"op":"obligation"'*) printf '%s\n' '{"files": {"Csdf_Obligation.thy": "theorem"}}';;
  *) printf '%s\n' '{"error": "unexpected"}';;
esac; done`))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func diagram() *core.Diagram {
	return &core.Diagram{States: []string{"a"}, Init: "a", PostMode: core.PostModePredicate}
}

func TestFilesAreTheModelOfEachSideInItsTheoryAndTheTheorem(t *testing.T) {
	// Execute
	got, err := proofobligation.Files(glue(t), proofmodel.KindRefinement, proofmodel.ModeTrace, []*core.Diagram{diagram(), diagram()}, []byte(`{}`))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]byte{"Csdf_Spec.thy": []byte("spec"), "Csdf_Impl.thy": []byte("impl"), "Csdf_Obligation.thy": []byte("theorem")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("files (-want +got):\n%s", diff)
	}
}

func TestFilesRefusesAnotherNumberOfDiagramsThanTheKindTakes(t *testing.T) {
	// Execute
	_, err := proofobligation.Files(glue(t), proofmodel.KindDeadlockFree, "", []*core.Diagram{diagram(), diagram()}, []byte(`{}`))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "takes 1 diagram(s), not 2") {
		t.Errorf("err = %v; want a refusal of two diagrams", err)
	}
}
