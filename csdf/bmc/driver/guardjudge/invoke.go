package guardjudge

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// InvokeError is Invoke's error of a model that failed (Failed), Why its
// standard error, or printed what is not the guard judge's lines, Why
// saying what.
type InvokeError struct {
	Failed bool
	Why    string
}

func (e *InvokeError) Error() string { return e.Why }

// Invoke runs the guard judge of the built model argv names, its
// environment env, never nil, over the traces at names, within maxRuns runs of each prefix: it
// gives the model the trace list (tracechk.WriteTraceListTSV) on its
// standard input by --guard-traces - and --max-runs, and reads the line it prints of each trace (Judged, as
// Run prints it) by the trace's name. A model that fails, a trace a prefix of
// which more than maxRuns runs perform among the failures, or that prints no line of a trace
// or a line not of a trace, is an *InvokeError.
func Invoke(ctx context.Context, argv, env []string, maxRuns int, names []string) (map[string]Judged, error) {
	if env == nil {
		return nil, errors.New("guardjudge.Invoke: no environment given; give the model's, os.Environ() to pass this process's")
	}
	var list bytes.Buffer
	if err := tracechk.WriteTraceListTSV(&list, names); err != nil {
		return nil, fmt.Errorf("guardjudge.Invoke: %w", err)
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, argv[0], slices.Concat(argv[1:], []string{"--guard-traces", "-", "--max-runs", strconv.Itoa(maxRuns)})...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.Env = &list, &stdout, &stderr, env
	if err := cmd.Run(); err != nil {
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = err.Error()
		}
		return nil, &InvokeError{Failed: true, Why: why}
	}
	out := map[string]Judged{}
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(nil, 1<<26)
	for sc.Scan() {
		var j Judged
		if err := json.Unmarshal(sc.Bytes(), &j); err != nil {
			return nil, &InvokeError{Why: fmt.Sprintf("printed %q, not a line of a trace's guard items: %v", sc.Text(), err)}
		}
		out[j.Trace] = j
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("guardjudge.Invoke: %w", err)
	}
	for _, n := range names {
		if _, ok := out[n]; !ok {
			return nil, &InvokeError{Why: "printed no line of " + n}
		}
	}
	return out, nil
}
