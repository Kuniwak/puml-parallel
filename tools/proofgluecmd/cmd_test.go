package proofgluecmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func run(p Prover, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	status := tools.NewCommandFunc(NewParseOptionsFunc(p), NewMainFunc(p))(args, spy.New())
	return status, spy
}

const hello = `{"op": "hello", "protocol": 3}` + "\n"

func TestAnArgumentItCannotRunWithExitsWithItsStatusBeforeHello(t *testing.T) {
	cases := map[string]struct {
		prover Prover
		args   []string
		status int
		said   string
	}{
		"DEFS it cannot read":                {Isabelle, []string{"/no/such/Defs.thy"}, 2, "csdfglue-isabelle: cannot read the DEFS /no/such/Defs.thy"},
		"DEFS named after no theory":         {Isabelle, []string{"/no/such/my-defs.thy"}, 2, "is no Isabelle file"},
		"DEFS of another prover's extension": {Lean, []string{"/no/such/Defs.thy"}, 2, "is no Lean file"},
		"DEFS named after the base theory":   {Isabelle, []string{"/no/such/Csdf_Value.thy"}, 2, "named after the theory Csdf_Value"},
		"DEFS named after the base module":   {Lean, []string{"/no/such/CsdfValue.lean"}, 2, "named after the module CsdfValue"},
		"DEFS named after the obligation":    {Lean, []string{"/no/such/Refinement_Obligation.lean"}, 2, "named after the module Refinement_Obligation"},
		"more than one DEFS":                 {Lean, []string{"a.lean", "b.lean"}, 1, "at most one DEFS"},
		"an unknown option":                  {Lean, []string{"-bogus"}, 1, "-bogus"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, spy := run(c.prover, hello, c.args...)

			// Assert
			if status != c.status || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), c.said) {
				t.Errorf("status = %d, stdout %q, stderr %q; want %d saying %q", status, spy.Stdout.String(), spy.Stderr.String(), c.status, c.said)
			}
		})
	}
}

func TestItsHelloSaysItsProver(t *testing.T) {
	for _, p := range Provers {
		t.Run(p.Name, func(t *testing.T) {
			// Execute
			status, spy := run(p, hello)

			// Assert
			var answer struct{ Language string }
			if status != 0 || json.Unmarshal([]byte(spy.Stdout.String()), &answer) != nil || answer.Language != p.Name {
				t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
			}
		})
	}
}

func TestAProofGlueAnswersDefsWithItsDEFSVerbatimByItsBaseName(t *testing.T) {
	// Setup
	text := "theory Defs imports Csdf_Value begin\ndefinition Waste :: \"val \\<Rightarrow> bool\" where \"Waste v \\<equiv> True\"\nend\n"
	defs := filepath.Join(t.TempDir(), "Defs.thy")
	if err := os.WriteFile(defs, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := run(Isabelle, hello+`{"op": "defs"}`+"\n", defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	var answer struct{ Files map[string]string }
	if status != 0 || len(lines) != 2 || json.Unmarshal([]byte(lines[1]), &answer) != nil || len(answer.Files) != 1 || answer.Files["Defs.thy"] != text {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: t.TempDir removes the DEFS.
}

func TestHelpSaysTheGluesDEFS(t *testing.T) {
	// Execute
	status, spy := run(Lean, "", "-h")

	// Assert
	if status != 0 || !strings.Contains(spy.Stderr.String(), "Usage: csdfglue-lean") || !strings.Contains(spy.Stderr.String(), Lean.Definitions()) {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}
}
