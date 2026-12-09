package isabellegluetest_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

func TestRunMLRunsAScriptAfterTheMarkersWithItsFilesInTheGlueHome(t *testing.T) {
	// Setup
	files := map[string]string{"word.txt": "hello"}
	script := `writeln ("read " ^ File.read (Path.explode (OS.Path.concat (the (OS.Process.getEnv "CSDF_GLUE_HOME"), "word.txt"))) ^ " " ^ Bool.toString (null (Csdf_Markers.read_constructs (Csdf_Json.List []))));`

	// Execute
	got := isabellegluetest.RunML(t, files, script)

	// Assert
	if !strings.Contains(got, "read hello true") {
		t.Errorf("RunML() = %s; want it to contain %q", got, "read hello true")
	}
}
