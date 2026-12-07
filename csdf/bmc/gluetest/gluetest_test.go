package gluetest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
)

func TestPythonGlueRunsTheReferenceGlueWhereCsdfbmcIsImportable(t *testing.T) {
	// Execute
	cmd := gluetest.PythonGlue(t)

	// Assert
	if got := cmd.Args[len(cmd.Args)-2:]; got[0] != "-m" || got[1] != "csdfbmc.python_glue" {
		t.Errorf("args %q, want them to end with -m csdfbmc.python_glue", cmd.Args)
	}
	if _, err := os.Stat(filepath.Join(cmd.Dir, "csdfbmc", "python_glue.py")); err != nil {
		t.Errorf("csdfbmc is not importable at %s: %v", cmd.Dir, err)
	}
}

func TestFakeSaysHelloAndAnswersEveryRequest(t *testing.T) {
	tests := map[string]struct {
		hello, answer string
	}{
		"plain lines":                {hello: `{"protocol": 3}`, answer: `{"value": 1}`},
		"lines quoting and escaping": {hello: `{"language": "it's"}`, answer: `{"error": "a\\nb %s"}`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmd := gluetest.Fake(tt.hello, tt.answer)
			cmd.Stdin = strings.NewReader("{}\n{}\n{}\n")

			// Execute
			out, err := cmd.Output()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if want := tt.hello + "\n" + tt.answer + "\n" + tt.answer + "\n"; string(out) != want {
				t.Errorf("got %q, want %q", out, want)
			}
		})
	}
}

func TestFakeThenSaysHelloAndRunsTheScript(t *testing.T) {
	// Setup
	cmd := gluetest.FakeThen(`{"protocol": 3}`, "read line; echo done")
	cmd.Stdin = strings.NewReader("{}\n{}\n")

	// Execute
	out, err := cmd.Output()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\"protocol\": 3}\ndone\n"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
}
