package replweb

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestReadDiagramLiftsTheGoGluesMarkers(t *testing.T) {
	// Execute
	_, _, d, err := ReadDiagram(lifttest.Written(t, lifttest.GoMarkers))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d.InitPost.Conjuncts[0].(clause.Builtin); !ok {
		t.Errorf("want the start edge's post lifted to a builtin, got %#v", d.InitPost)
	}
}

func TestReadDiagramRefusesALanguageOtherThanGo(t *testing.T) {
	// Execute
	_, _, _, err := ReadDiagram(lifttest.Written(t, lifttest.PythonMarkers))

	// Assert
	if err == nil || !strings.Contains(err.Error(), "python 1") || !strings.Contains(err.Error(), "Go glue") {
		t.Errorf("want python 1 refused naming the Go glue, got %v", err)
	}
}
