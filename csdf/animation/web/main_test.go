package web

import (
	"flag"
	"io"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// glueEnv is the environment whose PATH holds only the glue commands, built
// for this test binary by TestMain (gluetest.RunBuildingGlues).
var glueEnv map[string]string

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(gluetest.RunBuildingGlues(m, &glueEnv))
}

// readThroughGlues reads the diagram file as ReadDiagramLifted does, its
// clauses lifted through the glue of the language it records, on the PATH
// of glueEnv (gluelaunch.WithSpelling), as csdfreplweb lifts them when it
// builds a page.
func readThroughGlues(t *testing.T, file string) (source string, includes map[string]string, d *core.Diagram) {
	t.Helper()
	err := gluelaunch.WithSpelling(gluelaunch.GivenGlues{}, cli.NewEnvFunc(glueEnv), io.Discard, func(lift coreio.Lift, _ core.Spell) error {
		var err error
		source, includes, d, err = ReadDiagramLifted(file, lift)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return source, includes, d
}
