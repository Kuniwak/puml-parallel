package leangluecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

func TestItRunsTheLeanGlueItFinds(t *testing.T) {
	// Setup
	glue := leangluetest.Glue(t)

	// Execute
	status, spy := cli.RunSpied(t.Context(), newCommandFunc(found(glue)), map[string]string{}, gluetest.Hello)

	// Assert
	var answer struct {
		Language string
		Supports []string
	}
	if err := json.Unmarshal([]byte(spy.Stdout.String()), &answer); status != 0 || err != nil || answer.Language != "lean" || !strings.Contains(strings.Join(answer.Supports, " "), "lint") {
		t.Errorf("status = %d, stdout %q, stderr %q; want hello answered in lean, supporting lint", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestHelpNamesTheDefaultDEFS(t *testing.T) {
	// Setup
	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), map[string]string{}, "", "-h")

	// Assert
	if status != 0 || !strings.Contains(spy.Stderr.String(), "CsdfDefs.lean") {
		t.Errorf("status = %d, stderr %q; want 0 and CsdfDefs.lean named", status, spy.Stderr.String())
	}
}

// A glue the launcher cannot start is exit 2 before gluetest.Hello, answering
// nothing and saying why.
func TestAGlueItCannotStartIsExit2BeforeHello(t *testing.T) {
	tests := map[string]struct {
		glue func(t testing.TB) string
		args []string
		said []string
	}{
		"a Lean glue it cannot find": {glue: func(testing.TB) string { return "csdf-no-such-leanglue" }, said: []string{"lake build", "csdf-no-such-leanglue"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			find := func() (string, error) { return gluelaunch.LookPath(tt.glue(t)) }

			// Execute
			status, spy := cli.RunSpied(t.Context(), newCommandFunc(find), map[string]string{}, gluetest.Hello, tt.args...)

			// Assert
			if status != 2 || spy.Stdout.String() != "" {
				t.Errorf("status = %d, stdout %q; want 2 and nothing answered", status, spy.Stdout.String())
			}
			for _, word := range tt.said {
				if !strings.Contains(spy.Stderr.String(), word) {
					t.Errorf("stderr %q; want %q said", spy.Stderr.String(), word)
				}
			}
		})
	}
}

func TestItNamesItsConvention(t *testing.T) {
	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), map[string]string{}, "", "--convention")

	// Assert
	if status != 0 || spy.Stdout.String() != "CsdfDefs.lean\n" {
		t.Errorf("status = %d, stdout %q", status, spy.Stdout.String())
	}

	// Teardown: nothing to undo.
}

// No environment variable names the Lean glue: a $CSDF_LEAN_GLUE is not
// read, the glue being the leanglue on the PATH.
func TestTheLeanGlueIsNotChosenByTheEnvironment(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_LEAN_GLUE": "/no/such/leanglue"}

	// Execute
	_, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, gluetest.Hello)

	// Assert
	if strings.Contains(spy.Stderr.String(), "/no/such/leanglue") {
		t.Errorf("stderr %q; want $CSDF_LEAN_GLUE not read", spy.Stderr.String())
	}

	// Teardown: nothing to undo.
}

// found is a lookup of the Lean glue at path.
func found(path string) func() (string, error) {
	return func() (string, error) { return path, nil }
}
