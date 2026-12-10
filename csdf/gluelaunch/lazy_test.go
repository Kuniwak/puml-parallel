package gluelaunch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/google/go-cmp/cmp"
)

// lazy is the Lazy glue of the checks data data, of the language go,
// none given and none on the PATH.
func lazy(t *testing.T, data string) *gluelaunch.Lazy {
	t.Helper()
	parsed, err := checks.ReadData(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return gluelaunch.NewLazy(gluelaunch.GivenGlues{}, &core.Language{Name: "go"}, []byte(data), len(parsed.Ghosts) > 0 || len(parsed.Invariants) > 0, func(string) string { return "" }, io.Discard)
}

func TestReadsAskNoGlueOfChecksDataOfNoProperty(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 1, "types": {}}`)

	// Execute
	got, err := g.Reads()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if g.Started() {
		t.Error("the glue was started")
	}
	if diff := cmp.Diff(glue.Checks{}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestReadsRefuseAnInvariantNoGlueTellsTheReadsOf(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "I"}]}`)

	// Execute
	_, err := g.Reads()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "whose reads only their glue tells") {
		t.Errorf("err = %v, want a refusal naming the glue", err)
	}
}

func TestCloseOfAGlueNeverAskedStartsNone(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 1, "types": {}}`)

	// Execute
	err := g.Close()

	// Assert
	if err != nil || g.Started() {
		t.Errorf("Close = %v, started %v", err, g.Started())
	}
}
