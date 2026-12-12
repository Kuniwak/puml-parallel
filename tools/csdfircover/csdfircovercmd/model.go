package csdfircovercmd

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// judgeGuards are the guard items each trace named in names covers, by
// the guard judge of the built model the command line model starts
// (guardjudge.Invoke). A model that fails ends the tool with exit 2,
// saying why.
func judgeGuards(model string, maxRuns int, names []string, inout *cli.ProcInout) (map[string]guardjudge.Judged, error) {
	words, err := protocol.SplitCommand(model)
	if err != nil || len(words) == 0 {
		return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("-model %q: not a command line", model)}
	}
	judged, err := guardjudge.Invoke(inout.Context, words, inout.Environ(), maxRuns, names)
	if invokeErr := (*guardjudge.InvokeError)(nil); errors.As(err, &invokeErr) {
		what := invokeErr.Why
		if invokeErr.Failed {
			what = "failed: " + what
		}
		return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("the guard judge of -model %s %s", model, what)}
	}
	if err != nil {
		return nil, fmt.Errorf("csdfircovercmd.judgeGuards: %w", err)
	}
	return judged, nil
}

// errNoModel is the error of -max-runs given without -model.
var errNoModel = errors.New("-max-runs: given without -model, which it bounds")
