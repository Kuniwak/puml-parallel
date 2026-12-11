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
	status, spy := cli.RunSpied(t.Context(), NewCommandFuncFinding(gluelaunch.Found(glue)), map[string]string{}, gluetest.Hello)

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
			find := gluelaunch.OnPath(tt.glue(t))

			// Execute
			status, spy := cli.RunSpied(t.Context(), NewCommandFuncFinding(find), map[string]string{}, gluetest.Hello, tt.args...)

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
