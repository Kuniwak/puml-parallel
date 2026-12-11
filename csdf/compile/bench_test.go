package compile

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// BenchmarkWalkPythonSide walks printer_retry_formal in this process with
// the atoms answered by csdfbmc.serve, the side process started once.
func BenchmarkWalkPythonSide(b *testing.B) {
	python := pythontest.Require(b)
	data, err := os.ReadFile("../bmc/explore/testdata/printer_retry_formal.json")
	if err != nil {
		b.Fatal(err)
	}
	m, err := explore.Load(bytes.NewReader(data))
	if err != nil {
		b.Fatal(err)
	}
	checks := "examples/csdfirbmc/printer_retry_formal_checks.py"
	cmd := exec.Command(python, "-E", "-s", "-B", "-m", "csdfbmc.serve", "--checks", checks, "csdfbmc.python_glue", checks)
	cmd.Dir = "../.."
	side, err := glue.Start(cmd)
	if err != nil {
		b.Fatal(err)
	}
	defer side.Close()
	c, err := side.Checks()
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := explore.Run(m, c, explore.Cached(side), explore.Options{MaxStates: report.DefaultMaxStates}); err != nil {
			b.Fatal(err)
		}
	}
}
