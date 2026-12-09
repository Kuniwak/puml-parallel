package csdfcompplantumlcmd

import (
	"flag"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// goGlueEnv is the environment whose PATH holds only csdfglue-go, built
// for this test binary by TestMain (gluetest.RunBuildingGoGlue); nil under
// -short, the tests needing it skipped (gluetest.RequireBuilt).
var goGlueEnv map[string]string

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(gluetest.RunBuildingGoGlue(m, &goGlueEnv))
}
