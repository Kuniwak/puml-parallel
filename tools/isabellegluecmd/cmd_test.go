package isabellegluecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

func TestItRunsTheIsabelleGlueByTheIsabelleItFinds(t *testing.T) {
	// Setup
	env := isabellegluetest.Env(t)

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, gluetest.Hello)

	// Assert
	var answer struct{ Language string }
	if err := json.Unmarshal([]byte(spy.Stdout.String()), &answer); status != 0 || err != nil || answer.Language != "isabelle" {
		t.Errorf("status = %d, stdout %q, stderr %q; want hello answered in isabelle", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestItExitsBeforeHelloSayingWhyOnHelpOrARefusal(t *testing.T) {
	// Setup
	cases := map[string]struct {
		isabelle   bool
		release    string
		env        map[string]string
		args       []string
		wantStatus int
		wantStderr []string
	}{
		"help":                               {env: map[string]string{}, args: []string{"-h"}, wantStatus: 0, wantStderr: []string{"Usage: csdfglue-isabelle", "DEFS", "CsdfDefs.thy"}},
		"DEFS it cannot read":                {isabelle: true, args: []string{"/no/such/CsdfDefs.thy"}, wantStatus: 2, wantStderr: []string{"/no/such/CsdfDefs.thy"}},
		"DEFS named after no theory":         {isabelle: true, args: []string{"/no/such/csdf-defs.thy"}, wantStatus: 2, wantStderr: []string{"/no/such/csdf-defs.thy", "not named after a theory"}},
		"DEFS of another prover":             {isabelle: true, args: []string{"/no/such/CsdfDefs.lean"}, wantStatus: 2, wantStderr: []string{"/no/such/CsdfDefs.lean", "not named after a theory"}},
		"DEFS named Csdf_Value":              {isabelle: true, args: []string{"/no/such/Csdf_Value.thy"}, wantStatus: 2, wantStderr: []string{"/no/such/Csdf_Value.thy", "base theory Csdf_Value"}},
		"an isabelle it cannot find":         {env: map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}, wantStatus: 2, wantStderr: []string{"CSDF_ISABELLE"}},
		"an unsupported release of Isabelle": {release: "Isabelle2025", wantStatus: 2, wantStderr: []string{"Isabelle2025", "Isabelle2025-2"}},
		"more than one DEFS":                 {env: map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}, args: []string{"a.thy", "b.thy"}, wantStatus: 1, wantStderr: []string{"at most one DEFS"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := c.env
			if c.isabelle {
				env = isabellegluetest.Env(t)
			}
			if c.release != "" {
				env = map[string]string{"CSDF_ISABELLE": isabellegluetest.FakeIsabelle(t, c.release)}
			}

			// Execute
			status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, gluetest.Hello, c.args...)

			// Assert
			said := true
			for _, w := range c.wantStderr {
				said = said && strings.Contains(spy.Stderr.String(), w)
			}
			if status != c.wantStatus || spy.Stdout.String() != "" || !said {
				t.Errorf("status = %d, stdout %q, stderr %q; want %d, nothing answered, and %q said", status, spy.Stdout.String(), spy.Stderr.String(), c.wantStatus, c.wantStderr)
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestItNamesItsConvention(t *testing.T) {
	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), map[string]string{}, "", "--convention")

	// Assert
	if status != 0 || spy.Stdout.String() != "CsdfDefs.thy\n" {
		t.Errorf("status = %d, stdout %q", status, spy.Stdout.String())
	}

	// Teardown: nothing to undo.
}
