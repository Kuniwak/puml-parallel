package lint_test

import (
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
