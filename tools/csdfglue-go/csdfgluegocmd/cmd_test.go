package csdfgluegocmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

func run(t *testing.T, env map[string]string, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return status, spy
}

const (
	hello = `{"op": "hello", "protocol": 3}` + "\n"
	defs  = "../../../examples/csdfirbmc/printer_retry_go/defs/defs.go"
)

func TestTheGoGlueEvaluatesAnAtomWithItsDEFS(t *testing.T) {
	gluetest.RequireGoBuild(t)
	// Setup
	guard := `{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[1], [4]]}` + "\n"

	// Execute
	status, spy := run(t, buildEnv(t), hello+guard, defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	if status != 0 || len(lines) != 2 || !strings.HasPrefix(lines[0], `{"language":"go"`) || lines[1] != `{"results":[true,false]}` {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestTheGoGlueAnswersTheChecksOfTheChecksDataByItsDEFS(t *testing.T) {
	gluetest.RequireGoBuild(t)
	// Setup
	data, err := os.ReadFile("../../../examples/csdfirbmc/printer_retry_go/checks.json")
	if err != nil {
		t.Fatal(err)
	}
	checks := `{"op": "checks", "data": ` + strings.ReplaceAll(string(data), "\n", "") + "}\n"
	ghosts := `{"op": "ghosts", "event": "補充", "envs": [{"総補充": 1, "補充数": 2, "総印刷": 0, "総損紙": 0, "回収済み損紙": 0}]}` + "\n"

	// Execute
	status, spy := run(t, buildEnv(t), hello+checks+ghosts, defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	if status != 0 || len(lines) != 3 || !strings.Contains(lines[1], `"updates":{"補充":["総補充","補充数"]}`) || lines[2] != `{"results":[[3,0,0,0]]}` {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestTheGoGlueThatCannotStartIsExit2BeforeHello(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(broken, []byte("package defs\n\nvar X = undefinedName\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		env     map[string]string
		args    []string
		needsGo bool
		want    string
	}{
		"DEFS that do not compile": {env: cli.EnvMapOf(os.Environ()), args: []string{broken}, needsGo: true, want: "undefinedName"},
		"a directory as DEFS":      {env: map[string]string{}, args: []string{t.TempDir()}, want: "a directory"},
		"a CSDF_GO not found":      {env: map[string]string{"CSDF_GO": "/no/such/go"}, want: "/no/such/go"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			if tc.needsGo {
				gluetest.RequireGoBuild(t)
			}
			tc.env["CSDF_CACHE"] = t.TempDir()

			// Execute
			status, spy := run(t, tc.env, hello, tc.args...)

			// Assert
			if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), tc.want) {
				t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
			}
		})
	}
}

func TestTheGoGlueIsBuiltInTheEnvironmentOfTheTool(t *testing.T) {
	// Setup: a go command that records $MARK and fails.
	goCmd, recorded := gluetest.EnvRecordingGo(t, "MARK")
	env := map[string]string{"CSDF_CACHE": t.TempDir(), "CSDF_GO": goCmd, "MARK": "of the tool"}

	// Execute
	status, spy := run(t, env, hello, defs)

	// Assert
	mark, err := recorded()
	if status != 2 || err != nil || mark != "of the tool" {
		t.Errorf("status = %d, $MARK %q (%v); want 2 and %q\nstderr: %s", status, mark, err, "of the tool", spy.Stderr.String())
	}
}

// buildEnv is the environment of the test, which a build of the go
// command needs, the cache a directory of the test's.
func buildEnv(t *testing.T) map[string]string {
	env := cli.EnvMapOf(os.Environ())
	env["CSDF_CACHE"] = t.TempDir()
	return env
}
