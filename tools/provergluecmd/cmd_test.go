package provergluecmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/provergluecmd"
)

func TestTheGlueAnswersDefsAndRendersInItsProver(t *testing.T) {
	// Setup
	dir := t.TempDir()
	defs := filepath.Join(dir, "CsdfDefs.thy")
	if err := os.WriteFile(defs, []byte("theory CsdfDefs imports Main begin end\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	requests := gluetest.Hello + `{"op": "defs"}` + "\n" + `{"op": "render", "form": {"empty": [{"arg": 0}]}, "role": "guard", "primed": [false]}` + "\n"
	want := []string{
		`{"files": {"CsdfDefs.thy": "theory CsdfDefs imports Main begin end\n"}}`,
		`{"atom": {"text": ["csdf_empty ", ""], "holes": [0], "primed": [false]}}`,
	}

	// Execute
	status, spy := cli.RunSpied(provergluecmd.NewCommandFunc(), map[string]string{}, requests, "isabelle", defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	if status != 0 || len(lines) != 3 || !strings.Contains(lines[0], `"language": "isabelle"`) || lines[1] != want[0] || lines[2] != want[1] {
		t.Errorf("status = %d, stdout %q, stderr %q; want %q after hello", status, spy.Stdout.String(), spy.Stderr.String(), want)
	}
}

// What the glue says on standard error, answering nothing.
func TestTheGlueRefusesBeforeHello(t *testing.T) {
	tests := map[string]struct {
		args       []string
		wantStatus int
		said       []string
	}{
		"no PROVER":           {args: nil, wantStatus: 1, said: []string{"PROVER"}},
		"an unknown PROVER":   {args: []string{"coq"}, wantStatus: 1, said: []string{"coq", "isabelle, lean"}},
		"two DEFS":            {args: []string{"lean", "A.lean", "B.lean"}, wantStatus: 1, said: []string{"at most one DEFS"}},
		"a DEFS of no theory": {args: []string{"isabelle", "defs.py"}, wantStatus: 2, said: []string{"csdfglue-prover: the DEFS defs.py is not named after a theory of isabelle"}},
		"the base theory":     {args: []string{"lean", "CsdfValue.lean"}, wantStatus: 2, said: []string{"named after the base module CsdfValue"}},
		"a DEFS not there":    {args: []string{"isabelle", "/no/such/CsdfDefs.thy"}, wantStatus: 2, said: []string{"cannot read the DEFS /no/such/CsdfDefs.thy"}},
		"-h":                  {args: []string{"-h"}, said: []string{"Usage: csdfglue-prover [options] PROVER [DEFS]", "isabelle, lean"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(provergluecmd.NewCommandFunc(), map[string]string{}, gluetest.Hello, tt.args...)

			// Assert
			if status != tt.wantStatus || spy.Stdout.String() != "" {
				t.Errorf("status = %d, stdout %q; want %d and nothing answered", status, spy.Stdout.String(), tt.wantStatus)
			}
			for _, word := range tt.said {
				if !strings.Contains(spy.Stderr.String(), word) {
					t.Errorf("stderr %q; want %q said", spy.Stderr.String(), word)
				}
			}
		})
	}
}

func TestTheConventionIsTheDEFSOfTheProver(t *testing.T) {
	tests := map[string]string{"isabelle": "CsdfDefs.thy\n", "lean": "CsdfDefs.lean\n"}
	for prover, want := range tests {
		t.Run(prover, func(t *testing.T) {
			// Execute
			status, spy := cli.RunSpied(provergluecmd.NewCommandFunc(), map[string]string{}, "", "--convention", prover)

			// Assert
			if status != 0 || spy.Stdout.String() != want {
				t.Errorf("status = %d, stdout %q; want %q", status, spy.Stdout.String(), want)
			}
		})
	}
}
