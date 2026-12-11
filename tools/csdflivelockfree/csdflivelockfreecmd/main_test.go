package csdflivelockfreecmd

import (
	"flag"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// glueEnv is the environment whose PATH holds only the glue commands, built
// for this test binary by TestMain (gluetest.RunBuildingGlues).
var glueEnv map[string]string

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(gluetest.RunBuildingGlues(m, &glueEnv))
}
