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

func TestDEFSItCannotReadAreExit2BeforeHello(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_ISABELLE": isabellegluetest.Require(t)}

	// Execute
	status, spy := run(env, gluetest.Hello, "/no/such/defs.thy")

	// Assert
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "/no/such/defs.thy") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 2, nothing answered, and the DEFS named", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

func TestAnIsabelleItCannotFindIsExit2NamingTheVariable(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}

	// Execute
	status, spy := run(env, gluetest.Hello)

	// Assert
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "CSDF_ISABELLE") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 2, naming $CSDF_ISABELLE", status, spy.Stdout.String(), spy.Stderr.String())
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

func TestMoreThanOneDEFSIsAUsageErrorWithExit1(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_ISABELLE": "/no/such/isabelle"}

	// Execute
	status, spy := run(env, gluetest.Hello, "a.thy", "b.thy")

	// Assert
	if status != 1 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "at most one DEFS") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 1, saying at most one DEFS", status, spy.Stdout.String(), spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}
