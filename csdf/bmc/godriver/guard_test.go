package godriver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
)

func TestMainJudgesTheGuardItemsOfTheTracesListedOrRefusesWhatItCannotDo(t *testing.T) {
	// Setup: a trace of e0, over a chain of one run of it and one of two.
	dir := t.TempDir()
	trace := filepath.Join(dir, "t.json")
	if err := os.WriteFile(trace, []byte(`{"version": 3, "steps": [{"event": "e0"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	chain := modeltest.Chain(2)
	chain.Guards = modeltest.NoGuards
	twice := modeltest.Chain(2)
	twice.Pairs["s0"] = append(twice.Pairs["s0"], modeltest.Pair{Edge: 0, Next: "s0"})
	twice.Guards = modeltest.NoGuards
	tests := map[string]struct {
		args       []string
		model      model.Model
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"the items of each trace": {args: []string{"--guard-traces", "-"}, model: chain, wantStatus: 0,
			wantStdout: `{"trace":"` + trace + `","runs":1,"all":[],"some":[]}` + "\n"},
		"as many runs as the bound": {args: []string{"--guard-traces", "-", "--max-runs", "1"}, model: chain, wantStatus: 0,
			wantStdout: `{"trace":"` + trace + `","runs":1,"all":[],"some":[]}` + "\n"},
		"more runs than the bound, told to raise it": {args: []string{"--guard-traces", "-", "--max-runs", "1"}, model: twice, wantStatus: 2,
			wantStderr: trace + ": guard.Replay: event 1: too many runs: more than 1; raise --max-runs\n"},
		"the bounded model checker's --max-states": {args: []string{"--guard-traces", "-", "--max-states", "3"}, model: chain, wantStatus: 2,
			wantStderr: "--max-states: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			// Execute
			status := Main(t.Context(), tc.args, strings.NewReader("path\n"+trace+"\n"), &stdout, &stderr, tc.model)

			// Verify
			if status != tc.wantStatus || stdout.String() != tc.wantStdout || stderr.String() != tc.wantStderr {
				t.Errorf("Main = %d, %q, %q; want %d, %q, %q", status, stdout.String(), stderr.String(), tc.wantStatus, tc.wantStdout, tc.wantStderr)
			}
		})
	}
}
