package leangluecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func run(env map[string]string, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return status, spy
}

func TestItRunsTheLeanGlueItFinds(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_LEAN_GLUE": leangluetest.Glue(t)}

	// Execute
	status, spy := run(env, gluetest.Hello)

	// Assert
	var answer struct {
		Language string
		Supports []string
	}
	if err := json.Unmarshal([]byte(spy.Stdout.String()), &answer); status != 0 || err != nil || answer.Language != "lean" || !strings.Contains(strings.Join(answer.Supports, " "), "lint") {
		t.Errorf("status = %d, stdout %q, stderr %q; want hello answered in lean, supporting lint", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestDEFSItCannotReadAreExit2BeforeHello(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_LEAN_GLUE": leangluetest.Glue(t)}

	// Execute
	status, spy := run(env, gluetest.Hello, "/no/such/defs.lean")

	// Assert
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "/no/such/defs.lean") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 2, nothing answered, and the DEFS named", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestALeanGlueItCannotFindIsExit2SayingHowToBuildIt(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_LEAN_GLUE": "/no/such/leanglue"}

	// Execute
	status, spy := run(env, gluetest.Hello)

	// Assert
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "lake build") || !strings.Contains(spy.Stderr.String(), "CSDF_LEAN_GLUE") {
		t.Errorf("status = %d, stdout %q, stderr %q; want 2, naming lake build and $CSDF_LEAN_GLUE", status, spy.Stdout.String(), spy.Stderr.String())
	}
}
