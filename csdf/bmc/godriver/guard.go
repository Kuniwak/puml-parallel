package godriver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// mainGuard is the guard judge: it parses args (cliflag.ParseGuard),
// reads the traces of the trace list --guard-traces gives, "-" of stdin
// (tracechk.ReadTraceFiles), and prints the guard items each covers
// (guardjudge.Run); the exit status: 0 when printed, 2 when it failed, a
// trace of more runs than --max-runs among the failures, told to raise
// it.
func mainGuard(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, m model.Model) int {
	o, err := cliflag.ParseGuard(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	traces, err := readTraces(o.List, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "--guard-traces: %v\n", err)
		return 2
	}
	err = guardjudge.Run(ctx, m, guardjudge.Options{MaxRuns: o.MaxRuns}, traces, stdout)
	if errors.Is(err, guard.ErrTooManyRuns) {
		fmt.Fprintf(stderr, "%v; raise --max-runs\n", err)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

// readTraces are the traces of the trace list at list, "-" of stdin.
func readTraces(list string, stdin io.Reader) ([]tracechk.Trace, error) {
	if list == "-" {
		return tracechk.ReadTraceFiles(stdin)
	}
	f, err := os.Open(list)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return tracechk.ReadTraceFiles(f)
}
