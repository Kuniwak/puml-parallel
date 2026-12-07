package isabellegluecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func run(env map[string]string, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return status, spy
}

func TestItRunsTheIsabelleGlueByTheIsabelleItFinds(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_ISABELLE": isabellegluetest.Require(t)}

	// Execute
	status, spy := run(env, gluetest.Hello)

	// Assert
	var answer struct{ Language string }
	if err := json.Unmarshal([]byte(spy.Stdout.String()), &answer); status != 0 || err != nil || answer.Language != "isabelle" {
		t.Errorf("status = %d, stdout %q, stderr %q; want hello answered in isabelle", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestHelpSaysTheGluesDEFS(t *testing.T) {
	// Setup
	env := map[string]string{}

	// Execute
	status, spy := run(env, "", "-h")

	// Assert
	if status != 0 || !strings.Contains(spy.Stderr.String(), "Usage: csdfglue-isabelle") || !strings.Contains(spy.Stderr.String(), "DEFS") {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestARefusalExitsBeforeHelloSayingWhy(t *testing.T) {
	// Setup
	cases := map[string]struct {
		isabelle   bool
		env        map[string]string
		args       []string
		wantStatus int
		wantStderr string
	}{
		"DEFS it cannot read":        {isabelle: true, args: []string{"/no/such/defs.thy"}, wantStatus: 2, wantStderr: "/no/such/defs.thy"},
		"an isabelle it cannot find": {env: map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}, wantStatus: 2, wantStderr: "CSDF_ISABELLE"},
		"more than one DEFS":         {env: map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}, args: []string{"a.thy", "b.thy"}, wantStatus: 1, wantStderr: "at most one DEFS"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := c.env
			if c.isabelle {
				env = map[string]string{"CSDF_ISABELLE": isabellegluetest.Require(t)}
			}

			// Execute
			status, spy := run(env, gluetest.Hello, c.args...)

			// Assert
			if status != c.wantStatus || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), c.wantStderr) {
				t.Errorf("status = %d, stdout %q, stderr %q; want %d, nothing answered, and %q said", status, spy.Stdout.String(), spy.Stderr.String(), c.wantStatus, c.wantStderr)
			}

			// Teardown: nothing to undo.
		})
	}
}
