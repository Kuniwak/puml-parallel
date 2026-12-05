package csdfgluegocmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func run(t *testing.T, env map[string]string, stdin string, args ...string) (int, *cli.ProcInoutSpy) {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	status := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())(args, spy.New())
	return status, spy
}

func needGo(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("go build is slow; skipped under -short")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the PATH")
	}
}

const (
	hello = `{"op": "hello", "protocol": 3}` + "\n"
	defs  = "../../../examples/csdfirbmc/printer_retry_go/defs/defs.go"
)

func TestTheGoGlueEvaluatesAnAtomWithItsDEFS(t *testing.T) {
	needGo(t)
	// Setup
	guard := `{"op": "guard", "atom": {"text": ["Lt(", ", Int(3))"], "holes": [0], "primed": [false]}, "values": [[1], [4]]}` + "\n"

	// Execute
	status, spy := run(t, map[string]string{"CSDF_CACHE": t.TempDir()}, hello+guard, defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	if status != 0 || len(lines) != 2 || !strings.HasPrefix(lines[0], `{"language":"go"`) || lines[1] != `{"results":[true,false]}` {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestTheGoGlueAnswersTheChecksOfTheChecksDataByItsDEFS(t *testing.T) {
	needGo(t)
	// Setup
	data, err := os.ReadFile("../../../examples/csdfirbmc/printer_retry_go/checks.json")
	if err != nil {
		t.Fatal(err)
	}
	checks := `{"op": "checks", "data": ` + strings.ReplaceAll(string(data), "\n", "") + "}\n"
	ghosts := `{"op": "ghosts", "event": "補充", "envs": [{"総補充": 1, "補充数": 2, "総印刷": 0, "総損紙": 0, "回収済み損紙": 0}]}` + "\n"

	// Execute
	status, spy := run(t, map[string]string{"CSDF_CACHE": t.TempDir()}, hello+checks+ghosts, defs)

	// Assert
	lines := strings.Split(strings.TrimSuffix(spy.Stdout.String(), "\n"), "\n")
	if status != 0 || len(lines) != 3 || !strings.Contains(lines[1], `"updates":{"補充":["総補充","補充数"]}`) || lines[2] != `{"results":[[3,0,0,0]]}` {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestDEFSThatDoNotCompileAreExit2BeforeHello(t *testing.T) {
	needGo(t)
	// Setup
	broken := filepath.Join(t.TempDir(), "defs.go")
	if err := os.WriteFile(broken, []byte("package defs\n\nvar X = undefinedName\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Execute
	status, spy := run(t, map[string]string{"CSDF_CACHE": t.TempDir()}, hello, broken)

	// Assert
	if status != 2 || spy.Stdout.String() != "" || !strings.Contains(spy.Stderr.String(), "undefinedName") {
		t.Errorf("status = %d, stdout %q, stderr %q", status, spy.Stdout.String(), spy.Stderr.String())
	}
}

func TestADirectoryIsNoDEFS(t *testing.T) {
	// Execute
	status, spy := run(t, map[string]string{"CSDF_CACHE": t.TempDir()}, hello, t.TempDir())

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "a directory") {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}
}

func TestTheGoCommandIsCSDF_GO(t *testing.T) {
	// Execute
	status, spy := run(t, map[string]string{"CSDF_CACHE": t.TempDir(), "CSDF_GO": "/no/such/go"}, hello)

	// Assert
	if status != 2 || !strings.Contains(spy.Stderr.String(), "/no/such/go") {
		t.Errorf("status = %d, stderr %q", status, spy.Stderr.String())
	}
}
