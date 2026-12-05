package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// step2Input is lint.NewInput of content written in the grammar of step 2,
// whose @ builtins these tests write the constructs in.
func step2Input(file string, content []byte) *lint.Input {
	d, err := step2test.ReadBytes(content, coreio.NoLift)
	if err != nil {
		return &lint.Input{File: file, ParseErr: err}
	}
	return &lint.Input{File: file, Diagram: d}
}

// mustInput is lint.NewInput of content a test knows holds no malformed
// CSDF-LINT-DISABLE line.
func mustInput(t *testing.T, file string, content []byte, lift coreio.Lift) *lint.Input {
	t.Helper()
	in, err := lint.NewInput(file, content, lift)
	if err != nil {
		t.Fatal(err)
	}
	return in
}
