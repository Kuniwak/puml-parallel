package conformance

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/emitted"
)

// caseIn is the case of the directory dir: its diagram, its checks data
// and its DEFS in Go under go/.
func caseIn(t *testing.T, dir string) testCase {
	t.Helper()
	c := testCase{name: filepath.Base(dir), dir: dir}
	var err error
	if c.diagram, err = os.ReadFile(filepath.Join(dir, "diagram.json")); err != nil {
		t.Fatal(err)
	}
	if c.checks, err = os.ReadFile(filepath.Join(dir, "checks.json")); err != nil {
		t.Fatal(err)
	}
	return c
}

// failure is the exit status and the standard error of exe run on args
// in dir, which a report, of status 0 or 1, is not.
func failure(t *testing.T, dir, exe string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() <= 1 {
		t.Fatalf("%s reported, not failed: %v\n%s", exe, err, out)
	}
	return exit.ExitCode(), stderr.String()
}

func TestAReadOfWhatIsMissingFailsTheWalkAndTheEmittedModelAlike(t *testing.T) {
	// Each case of missing/ reads, of a map holding k1 alone, the entry at
	// k2 as the input of an input function (inputs), no conjunct before
	// it failing: the walk fails, and so does the emitted model. Of a
	// value of a post, the read gives no successor (testdata/post_missing).
	goCmd := goCommand(t)
	dirs, err := filepath.Glob("missing/*/diagram.json")
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no case: %v", err)
	}
	for _, d := range dirs {
		dir := filepath.Dir(d)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			// Setup
			c := caseIn(t, dir)
			walk := nativeBuilt(t, goCmd, c, c.diagram)
			emittedDir, model := emittedBuilt(t, emittingBuilder(goCmd), c)

			// Execute
			walkStatus, walkErr := failure(t, ".", walk, filepath.Join(dir, "diagram.json"), "--json")
			modelStatus, modelErr := failure(t, emittedDir, model, "--json")

			// Assert
			if walkStatus != modelStatus {
				t.Errorf("the walk exits %d, the emitted model %d", walkStatus, modelStatus)
			}
			if !strings.Contains(walkErr, "an entry its map does not have") {
				t.Errorf("the walk failed otherwise: %s", walkErr)
			}
			if !strings.Contains(modelErr, emitted.ErrMissing.Error()) {
				t.Errorf("the emitted model failed otherwise: %s", modelErr)
			}
		})
	}
}
