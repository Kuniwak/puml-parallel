package godriver

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/witness"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// mainWitness is the witness search: it parses args
// (cliflag.ParseWitness) and searches the witnesses of m by them
// (witness.Run), which it writes under the directory --witness gives,
// listing them on stdout, warning on stderr of what has no witness; the
// exit status: 0 when written, 2 when the search failed.
func mainWitness(ctx context.Context, args []string, stdout, stderr io.Writer, m model.Model) int {
	o, err := cliflag.ParseWitness(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	w, err := witness.Run(ctx, m, witness.Options{MaxStates: o.MaxStates, Jobs: o.Jobs, Env: o.Env, Dir: o.Dir}, stdout)
	if dirErr := (*witness.DirError)(nil); errors.As(err, &dirErr) {
		fmt.Fprintf(stderr, "--witness: %v\n", dirErr)
		return 2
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
