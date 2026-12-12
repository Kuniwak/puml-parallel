package csdfircovercmd

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// judgeGuards are the guard items each trace named in names covers, by
// the guard judge of the built model the command line model starts
// (docs/COMPILED_MODEL.md, Drivers): given the trace list on its standard
// input by --guard-traces - and --max-runs maxRuns, it prints a line per
// trace (guardjudge.Judged), read here by the trace's name. A model that
// fails, a trace of more runs than maxRuns among the failures, ends the
// tool with exit 2 and the model's standard error.
func judgeGuards(model string, maxRuns int, names []string, inout *cli.ProcInout) (map[string]guardjudge.Judged, error) {
	words, err := protocol.SplitCommand(model)
	if err != nil || len(words) == 0 {
		return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("-model %q: not a command line", model)}
	}
	var list bytes.Buffer
	list.WriteString(tracechk.TraceListHeader + "\n")
	for _, n := range names {
		list.WriteString(n + "\n")
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(inout.Context, words[0], slices.Concat(words[1:], []string{"--guard-traces", "-", "--max-runs", strconv.Itoa(maxRuns)})...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.Env = &list, &stdout, &stderr, inout.Environ()
	if err := cmd.Run(); err != nil {
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = err.Error()
		}
		return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("the guard judge of -model %s failed: %s", model, why)}
	}
	out := map[string]guardjudge.Judged{}
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(nil, 1<<26)
	for sc.Scan() {
		var j guardjudge.Judged
		if err := json.Unmarshal(sc.Bytes(), &j); err != nil {
			return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("the guard judge of -model %s printed %q, not a line of a trace's guard items: %v", model, sc.Text(), err)}
		}
		out[j.Trace] = j
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("csdfircovercmd.judgeGuards: %w", err)
	}
	for _, n := range names {
		if _, ok := out[n]; !ok {
			return nil, &tools.ExitStatusError{Status: 2, Message: fmt.Sprintf("the guard judge of -model %s printed no line of %s", model, n)}
		}
	}
	return out, nil
}

// errNoModel is the error of -max-runs given without -model.
var errNoModel = errors.New("-max-runs: given without -model, which it bounds")
