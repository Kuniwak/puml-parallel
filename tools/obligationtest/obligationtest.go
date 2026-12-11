// Package obligationtest runs an obligation tool (csdflivelockfree,
// csdfrefinement, obligationirc) in process for a test, and gives the
// obligation it writes whatever the target.
package obligationtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/tools/provergluecmd"
)

// Run runs cmd in the environment env on stdin and -target tg followed by args, with -o of a new
// directory for a prover's target, and gives its exit status, its spy and
// the obligation it writes: standard output for ir-json, the file of the
// obligation named obligation (target.ObligationFile) for a prover, "" when
// it fails.
func Run(t testing.TB, cmd func([]string, *cli.ProcInout) int, env map[string]string, stdin string, tg target.Name, obligation string, args []string) (int, *cli.ProcInoutSpy, string) {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	spy.Env = env
	all := append([]string{"-target", string(tg)}, args...)
	if tg == target.NameIRJSON {
		exitStatus := cmd(all, spy.New(t.Context()))
		return exitStatus, spy, spy.Stdout.String()
	}
	file, err := target.ObligationFile(tg, obligation)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "obligation")
	exitStatus := cmd(append([]string{"-o", dir}, all...), spy.New(t.Context()))
	if exitStatus != 0 {
		return exitStatus, spy, ""
	}
	text, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	return exitStatus, spy, string(text)
}

// ProverGlue is the arguments of an obligation tool naming the proof glue
// csdfglue-PROVER-noprover of prover, built for t, with defs, the path of its DEFS,
// if any; t is skipped as gluetest.Built says.
func ProverGlue(t testing.TB, prover string, defs ...string) []string {
	t.Helper()
	line := strings.Join(append([]string{gluetest.Built(t, provergluecmd.Name(target.Name(prover)))}, defs...), " ")
	return []string{"-prover", prover + "=" + line}
}
