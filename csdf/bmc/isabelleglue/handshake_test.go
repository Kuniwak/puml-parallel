package isabelleglue_test

import (
	"bytes"
	"flag"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

var update = flag.Bool("update", false, "write testdata/*/*.answers from csdfbmc.prover_glue isabelle")

// assertConformance holds the Python glue and then the Isabelle glue, each
// started with args, to the answers of dir/name.answers to dir/name.jsonl;
// with -update the Python glue writes them.
func assertConformance(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	requests := filepath.Join(dir, name+".jsonl")
	answers := filepath.Join(dir, name+".answers")
	t.Run("python", func(t *testing.T) {
		got := gluetest.Answers(t, gluetest.Python(t, "csdfbmc.prover_glue", append([]string{"isabelle"}, args...)...), requests)
		gluetest.AssertSameLines(t, requests, got, gluetest.Golden(t, answers, *update, got))
	})
	t.Run("isabelle", func(t *testing.T) {
		got := gluetest.Answers(t, exec.Command(isabellegluetest.Glue(t), args...), requests)
		gluetest.AssertSameLines(t, requests, got, gluetest.Read(t, answers))
	})
}

func abs(t *testing.T, path string) string {
	t.Helper()
	p, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestTheGluesAgreeOnHelloPreludeAndDefine(t *testing.T) {
	assertConformance(t, "testdata/handshake", "handshake", abs(t, "testdata/handshake/defs.thy"))
}

func TestTheIsabelleGlueRefusesDEFSItCannotReadWithExit2BeforeHello(t *testing.T) {
	// Setup
	cmd := exec.Command(isabellegluetest.Glue(t), "/no/such/defs.thy")
	cmd.Stdin = strings.NewReader(gluetest.Hello)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// Execute
	out, err := cmd.Output()

	// Assert
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 || len(out) != 0 || !strings.Contains(stderr.String(), "/no/such/defs.thy") {
		t.Errorf("got %v, stdout %q, stderr %q; want exit 2, nothing answered, and the DEFS named", err, out, stderr.String())
	}
}
