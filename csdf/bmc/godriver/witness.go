package godriver

import (
	"context"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/witness"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
)

// mainWitness is the witness search: it searches the witnesses of m by
// args and writes them under the directory --witness gives, listing them
// on stdout (witness.Write), warning on stderr of what has no witness
// (witness.Witnesses.Warnings); the exit status: 0 when written, 2 when
// the search failed.
func mainWitness(args []string, stdout, stderr io.Writer, m model.Model) int {
	o, err := cliflag.ParseWitness(args, stderr)
	if err == nil {
		m, err = model.Prepare(m, o.Env)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if err := tracedir.Prepare(o.Dir); err != nil {
		fmt.Fprintf(stderr, "--witness: %v\n", err)
		return 2
	}
	w, err := witness.Search(context.Background(), m, o.MaxStates, o.Jobs)
	if err == nil {
		err = witness.Write(o.Dir, w, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	for _, line := range w.Warnings(m.Edges(), o.MaxStates) {
		fmt.Fprintln(stderr, line)
	}
	return 0
}
