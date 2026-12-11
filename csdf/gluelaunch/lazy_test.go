package gluelaunch_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/google/go-cmp/cmp"
)

// lazy is the Lazy glue of the checks data data, of the language go,
// none given and none on the PATH.
func lazy(t *testing.T, data string) *gluelaunch.Lazy {
	t.Helper()
	return lazyOn(t, data, "")
}

// lazyOn is lazy with path the PATH.
func lazyOn(t *testing.T, data, path string) *gluelaunch.Lazy {
	t.Helper()
	parsed, err := checks.ReadData(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	env := func(name string) string {
		if name == "PATH" {
			return path
		}
		return ""
	}
	return gluelaunch.NewLazy(gluelaunch.GivenGlues{}, &core.Language{Name: "go"}, []byte(data), parsed.NamesProperties(), env, io.Discard)
}

// typesGlue is the directory of a csdfglue-go answering checks with the
// type L of three values.
func typesGlue(t *testing.T) string {
	t.Helper()
	return clitest.ChecksGlue(t, "go", `{"types":{"L":{"values":["l0","l1","l2"]}},"ghosts":[],"invariants":[],"environment":{}}`)
}

func TestTypesAreThoseTheGlueGives(t *testing.T) {
	// Setup
	g := lazyOn(t, `{"csdf-checks": 2, "types": {"L": "Lamps"}}`, typesGlue(t))
	t.Cleanup(func() { _ = g.Close() })

	// Execute
	got, err := g.Types()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"L":{"values":["l0","l1","l2"]}}`; string(got) != want {
		t.Errorf("Types = %s, want %s", got, want)
	}
}

func TestTypesRefuseATypeNoGlueGives(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 2, "types": {"L": "Lamps"}}`)

	// Execute
	_, err := g.Types()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "whose values only their glue gives") {
		t.Errorf("err = %v, want a refusal naming the glue", err)
	}
}

func TestReadsAskNoGlueOfChecksDataOfNoProperty(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 2, "types": {}}`)

	// Execute
	got, err := g.Reads()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if g.Started() {
		t.Error("the glue was started")
	}
	if diff := cmp.Diff(protocol.Checks{}, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestReadsRefuseAnInvariantNoGlueTellsTheReadsOf(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "I"}]}`)

	// Execute
	_, err := g.Reads()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "whose reads only their glue tells") {
		t.Errorf("err = %v, want a refusal naming the glue", err)
	}
}

func TestCloseOfAGlueNeverAskedStartsNone(t *testing.T) {
	// Setup
	g := lazy(t, `{"csdf-checks": 2, "types": {}}`)

	// Execute
	err := g.Close()

	// Assert
	if err != nil || g.Started() {
		t.Errorf("Close = %v, started %v", err, g.Started())
	}
}
