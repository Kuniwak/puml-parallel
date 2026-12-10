package csdfreplcmd

import (
	"os"
	"path/filepath"
	"testing"
)

const givenReport = `{"deadlocks": [{"replay": {"initial": [0], "steps": []}}], "environment": {"given": ["f"], "decided": []}}`

func TestLoadReplayReadsTheFindingOfTheReportIfAny(t *testing.T) {
	for name, report := range map[string]bool{"a report": true, "no report": false} {
		t.Run(name, func(t *testing.T) {
			// Setup
			opts := &Options{}
			if report {
				opts.Replay = filepath.Join(t.TempDir(), "findings.json")
				if err := os.WriteFile(opts.Replay, []byte(givenReport), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			// Execute
			replay, err := loadReplay(opts)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if report != (replay != nil) || (replay != nil && string(replay.Initial) != "[0]") {
				t.Errorf("loadReplay() replay = %+v, want the deadlock's, if any", replay)
			}
		})
	}
}
