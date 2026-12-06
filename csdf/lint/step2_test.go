package lint_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// step2Input is lint.NewInputFrom of content written in the grammar of
// step 2, whose @ builtins these tests write the constructs in.
func step2Input(t *testing.T, file string, content []byte) *lint.Input {
	t.Helper()
	tree, err := step2test.Diagram("", string(content))
	if err != nil {
		return &lint.Input{File: file, ParseErr: err}
	}
	in, err := lint.NewInputFrom(file, tree, coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	return in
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
