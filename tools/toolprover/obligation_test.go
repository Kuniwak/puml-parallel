package toolprover_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	toolsgluetest "github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolinput"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolprover"
)

// emitCase is a file of the emit cases of the glue of prover.
func emitCase(prover, file string) string {
	return filepath.Join("..", "..", "csdf", "glue", prover, "testdata", "emit", file)
}

func readInput(t *testing.T, path string) toolinput.FileInput {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return toolinput.FileInput{Name: path, Bytes: b}
}

func TestObligationWritesDEFSTheModelAndTheTheoremTheProofGlueAnswers(t *testing.T) {
	tests := map[string][]string{
		"isabelle": {"CsdfDefs.thy", "Csdf_Diagram.thy", "Csdf_Model.thy", "Csdf_Obligation.thy", "Csdf_Value.thy", "ROOT"},
		"lean":     {"CsdfDefs.lean", "CsdfModel.lean", "CsdfValue.lean", "Csdf_Diagram.lean", "Csdf_Obligation.lean", "lakefile.toml"},
	}
	for prover, want := range tests {
		t.Run(prover, func(t *testing.T) {
			// Setup
			defs := emitCase(prover, "CsdfDefs.thy")
			if prover == "lean" {
				defs = emitCase(prover, "CsdfDefs.lean")
			}
			o := toolprover.ProverOptions{Out: filepath.Join(t.TempDir(), "out"), Checks: writeChecks(t, `{"csdf-checks": 2, "types": {"Count": "CountValues"}}`)}
			if err := o.Provers.Give(prover + "=" + toolsgluetest.Built(t, "csdfglue-"+prover+"-noprover") + " " + defs); err != nil {
				t.Fatal(err)
			}

			// Execute
			err := toolprover.Obligation(o, "deadlock-free", []toolinput.FileInput{readInput(t, filepath.Join("testdata", "counter_"+prover+".puml"))}, cli.SpyProcInout().New(t.Context()))

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(o.Out)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if !slices.Equal(got, want) {
				t.Errorf("files = %v; want %v", got, want)
			}
		})
	}
}

func TestObligationRefusesWhatItCannotRun(t *testing.T) {
	glue := "isabelle=" + toolsgluetest.Built(t, "csdfglue-isabelle-noprover")
	tests := map[string]struct {
		checks, want string
	}{
		"checks data of version 1": {`{"csdf-checks": 1, "types": {}}`, "csdf-checks"},
		"a shape the glue refuses": {`{"csdf-checks": 2, "types": {}}`, "gives no type Count"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			o := toolprover.ProverOptions{Out: filepath.Join(t.TempDir(), "out"), Checks: writeChecks(t, tt.checks)}
			if err := o.Provers.Give(glue); err != nil {
				t.Fatal(err)
			}

			// Execute
			err := toolprover.Obligation(o, "deadlock-free", []toolinput.FileInput{readInput(t, filepath.Join("testdata", "counter_isabelle.puml"))}, cli.SpyProcInout().New(t.Context()))

			// Assert
			var exit *tools.ExitStatusError
			if !errors.As(err, &exit) || exit.Status != 2 || !strings.Contains(exit.Message, tt.want) {
				t.Errorf("want exit 2 saying %q, got %v", tt.want, err)
			}
		})
	}
}
