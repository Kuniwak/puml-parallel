package godriver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// unlabelled is a graph with the part of the edge labels, its pairs of no
// edge but ✓, enough for the driver to start a witness search.
type unlabelled struct{ *graph }

func (u *unlabelled) Edges() []model.Edge { return nil }

func (u *unlabelled) LabelledTransitions(model.State) ([]model.Labelled, error) { return nil, nil }

func TestWitnessWritesTheWitnessesOrRefusesWithExit2(t *testing.T) {
	full := t.TempDir()
	if err := os.WriteFile(filepath.Join(full, "x"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		model      model.Model
		dir        string
		args       []string
		wantStatus int
		want       string // on stdout when 0, on stderr when 2
	}{
		"a new directory":       {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), wantStatus: 0, want: "start.tsv"},
		"no edge labels":        {model: chain(2), dir: t.TempDir(), wantStatus: 2, want: "--witness: the model has no part of the edge labels"},
		"a directory not empty": {model: &unlabelled{chain(1)}, dir: full, wantStatus: 2, want: "is not empty"},
		"no directory":          {model: &unlabelled{chain(1)}, dir: "", wantStatus: 2, want: "--witness: no directory given"},
		"the report's --json": {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), args: []string{"--json"}, wantStatus: 2,
			want: "--json: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it"},
		"the checker's --por": {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), args: []string{"--por"}, wantStatus: 2,
			want: "--por: it is the option of another driver, csdfirbmc's bounded model checker; this driver does not take it"},
		"--first": {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), args: []string{"--first"}, wantStatus: 2,
			want: "--first: the driver does not plan to take it; csdfirbmc's bounded model checker takes it"},
		"the random walk's --walks": {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), args: []string{"--walks", "3"}, wantStatus: 2,
			want: "--walks: it is the option of another driver, csdfirbmc's random walk, which no Go driver provides; this driver does not take it"},
		"--cone": {model: &unlabelled{chain(1)}, dir: filepath.Join(t.TempDir(), "w"), args: []string{"--cone"}, wantStatus: 2,
			want: "--cone: the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup: the options of a witness search into tc.dir.
			args := append([]string{"--witness", tc.dir}, tc.args...)

			// Execute
			status, stdout, stderr := run(args, tc.model, model.Needs{})

			// Verify
			out := stdout
			if tc.wantStatus == 2 {
				out = stderr
				if stdout != "" {
					t.Errorf("stdout %q, want nothing", stdout)
				}
			}
			if status != tc.wantStatus || !strings.Contains(out, tc.want) {
				t.Errorf("status %d, stdout %q, stderr %q; want %d and %q", status, stdout, stderr, tc.wantStatus, tc.want)
			}
		})
	}
}
