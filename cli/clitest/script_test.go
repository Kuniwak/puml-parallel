package clitest_test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli/clitest"
)

func TestScriptIsACommandOfItsNameRunningItsBody(t *testing.T) {
	// Setup
	if runtime.GOOS == "windows" {
		t.Skip("a script here is a shell script")
	}

	// Execute
	path := clitest.Script(t, "tool", `echo "ran $1"`)

	// Assert
	out, err := exec.Command(path, "x").Output()
	if filepath.Base(path) != "tool" || err != nil || strings.TrimSpace(string(out)) != "ran x" {
		t.Errorf("%s x = %q, %v; want a command tool writing ran x", path, out, err)
	}
}

func TestChecksGlueAnswersHelloAndChecksAndRefusesTheRest(t *testing.T) {
	// Setup
	if runtime.GOOS == "windows" {
		t.Skip("a script here is a shell script")
	}
	dir := clitest.ChecksGlue(t, "go", `{"types":{}}`)
	cmd := exec.Command(filepath.Join(dir, "csdfglue-go"))
	cmd.Stdin = strings.NewReader("{\"op\":\"hello\"}\n{\"op\":\"checks\"}\n{\"op\":\"decide\"}\n")

	// Execute
	out, err := cmd.Output()

	// Assert
	want := `{"language":"go","protocol":3,"supports":["checks"]}` + "\n" + `{"types":{}}` + "\n" + `{"error":"no such request"}` + "\n"
	if err != nil || string(out) != want {
		t.Errorf("answered %q, %v; want %q", out, err, want)
	}
}
