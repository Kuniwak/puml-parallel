package lint_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// step2Input is lint.NewInputFrom of content written in the grammar of
// step 2, whose @ builtins these tests write the constructs in.
func step2Input(t *testing.T, file string, content []byte) *lint.Input {
	t.Helper()
	tree, err := step2test.Diagram("", bytes.NewReader(content))
	if err != nil {
		return &lint.Input{File: file, ParseErr: err}
	}
	in, err := lint.NewInputFrom(file, tree, coreio.NoLift, nil)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// mustInput is lint.NewInput of content a test knows holds no malformed
// CSDF-LINT-DISABLE line.
func mustInput(t *testing.T, file string, content []byte, lift coreio.Lift) *lint.Input {
	t.Helper()
	in, err := lint.NewInput(file, bytes.NewReader(content), lift, nil)
	if err != nil {
		t.Fatal(err)
	}
	return in
}

// goSpell writes a clause back as a diagram of the Go glue spells it, a
// diagram recording no language's as it is (markers.SpellRecorded); a
// diagram recording another language is an error.
var goSpell = markers.SpellRecorded(func(clause.And, core.Role, *core.Language) (clause.And, error) {
	return clause.And{}, errors.New("no glue of another language")
})
