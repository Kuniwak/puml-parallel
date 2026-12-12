package godriver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model/modeltest"
)

func TestMainJudgesTheGuardItemsOfTheTracesListedOrRefusesATraceOfTooManyRuns(t *testing.T) {
	// Setup: a trace of a chain, whose model gives no leaf of no guard.
	dir := t.TempDir()
	trace := filepath.Join(dir, "t.json")
	if err := os.WriteFile(trace, []byte(`{"version": 3, "steps": [{"event": "e0"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := modeltest.Chain(2)
	m.Guards = modeltest.NoGuards
	tests := map[string]struct {
		args       []string
		wantStatus int
		wantStdout string
		wantStderr string
	}{
		"the items of each trace": {args: []string{"--guard-traces", "-"}, wantStatus: 0,
			wantStdout: `{"trace":"` + trace + `","runs":1,"all":[],"some":[]}` + "\n"},
		"as many runs as the bound": {args: []string{"--guard-traces", "-", "--max-runs", "1"}, wantStatus: 0,
			wantStdout: `{"trace":"` + trace + `","runs":1,"all":[],"some":[]}` + "\n"},
		"the bounded model checker's --max-states": {args: []string{"--guard-traces", "-", "--max-states", "3"}, wantStatus: 2,
			wantStderr: "--max-states: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			// Execute
			status := Main(t.Context(), tc.args, strings.NewReader("path\n"+trace+"\n"), &stdout, &stderr, m)

			// Verify
			if status != tc.wantStatus || stdout.String() != tc.wantStdout || stderr.String() != tc.wantStderr {
				t.Errorf("Main = %d, %q, %q; want %d, %q, %q", status, stdout.String(), stderr.String(), tc.wantStatus, tc.wantStdout, tc.wantStderr)
			}
		})
	}
}

func TestMainRefusesATraceMoreRunsPerformThanTheBoundTellingToRaiseIt(t *testing.T) {
	// Setup: two runs of e0.
	dir := t.TempDir()
	trace := filepath.Join(dir, "t.json")
	if err := os.WriteFile(trace, []byte(`{"version": 3, "steps": [{"event": "e0"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m := modeltest.Chain(2)
	m.Pairs["s0"] = append(m.Pairs["s0"], modeltest.Pair{Edge: 0, Next: "s0"})
	m.Guards = modeltest.NoGuards
	var stdout, stderr bytes.Buffer

	// Execute
	status := Main(t.Context(), []string{"--guard-traces", "-", "--max-runs", "1"}, strings.NewReader("path\n"+trace+"\n"), &stdout, &stderr, m)

	// Verify
	want := trace + ": guard.Replay: event 1: too many runs: more than 1; raise --max-runs\n"
	if status != 2 || stderr.String() != want {
		t.Errorf("Main = %d, %q; want 2, %q", status, stderr.String(), want)
	}
}
