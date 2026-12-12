// Package gocheck is csdfirbmc go's executable, whose side is compiled in
// (docs/glues/go.md, The executable): it answers csdfirbmc next. The walk it
// once ran is removed (#515, step 1.8): a diagram is walked by the model
// csdfiremit emits.
package gocheck

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
)

// ErrWalkRemoved is csdfirbmc go given other than next: its walk is
// removed (#515, step 1.8), and the model csdfiremit emits walks a diagram.
var ErrWalkRemoved = errors.New("csdfirbmc go walks no diagram any more; it answers next only. Walk the model csdfiremit emits: csdfiremit -evaluator 'go=csdfglue-go DEFS-DIR/*.go' -o DIR DIAGRAM checks.json, then go build in DIR")

// Main is csdfirbmc next on args after their first, next, with the side
// atoms and module answer by, its output written to stdout and stderr
// (mainNext); any other arguments are refused with the exit status 2.
func Main(args []string, stdout, stderr io.Writer, atoms inprocess.Atoms, module inprocess.Module) int {
	if len(args) > 0 && args[0] == "next" {
		return mainNext(args[1:], stdout, stderr, atoms, module.Checks, os.ReadFile)
	}
	fmt.Fprintf(stderr, "csdfirbmc: %v\n", ErrWalkRemoved)
	return 2
}
