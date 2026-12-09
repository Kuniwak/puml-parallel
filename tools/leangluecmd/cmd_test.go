package leangluecmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/leanglue/leangluetest"
)

func TestItRunsTheLeanGlueItFinds(t *testing.T) {
	// Setup
	env := map[string]string{"CSDF_LEAN_GLUE": leangluetest.Glue(t)}

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, gluetest.Hello)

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
	env := map[string]string{"CSDF_LEAN_GLUE": "/no/such/leanglue"}

	// Execute
	status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, "", "-h")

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
		"DEFS it cannot read":        {glue: leangluetest.Glue, args: []string{"/no/such/defs.lean"}, said: []string{"/no/such/defs.lean"}},
		"a Lean glue it cannot find": {glue: func(testing.TB) string { return "/no/such/leanglue" }, said: []string{"lake build", "CSDF_LEAN_GLUE"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			env := map[string]string{"CSDF_LEAN_GLUE": tt.glue(t)}

			// Execute
			status, spy := cli.RunSpied(t.Context(), NewCommandFunc(), env, gluetest.Hello, tt.args...)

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
