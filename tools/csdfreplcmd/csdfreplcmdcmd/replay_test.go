package csdfreplcmdcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/google/go-cmp/cmp"
)

func TestParseReplaySendsThePathOfTheFinding(t *testing.T) {
	tests := map[string]struct {
		report  string
		want    *animation.Replay
		wantErr string
	}{
		"a run given a function": {
			report: `{"deadlocks":[{"replay":{"initial":[0],"steps":[]}}],"environment":{"given":["f"],"decided":[]}}`,
			want:   &animation.Replay{Initial: []byte("[0]"), Steps: []animation.ReplayStep{}},
		},
		"a report of no environment": {
			report: `{"deadlocks":[{"replay":{"initial":[0],"steps":[]}}]}`,
			want:   &animation.Replay{Initial: []byte("[0]"), Steps: []animation.ReplayStep{}},
		},
		"a report of no finding": {
			report:  `{"deadlocks":[],"environment":{"given":[],"decided":[]}}`,
			wantErr: "records no finding",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := filepath.Join(t.TempDir(), "findings.json")
			if err := os.WriteFile(path, []byte(tt.report), 0o644); err != nil {
				t.Fatal(err)
			}
			spy := cli.SpyProcInout()

			// Execute
			opts, err := parseReplay()([]string{path}, spy.New(t.Context()))

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseReplay() error = %v, want one saying %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, opts.req.Replay); diff != "" {
				t.Errorf("the request's replay mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
