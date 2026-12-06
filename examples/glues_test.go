package examples_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
)

// bundledGlues are the glues of the release, built once for the tests
// running the commands an example gives them by name.
var bundledGlues = []string{"csdfglue-en", "csdfglue-ja", "csdfglue-lean", "csdfglue-python"}

// examplesDir is the directory of the examples, the working directory the
// tests start in, before a test changes into an example's.
var examplesDir, _ = os.Getwd()

var (
	glueBinOnce sync.Once
	glueBin     string
	glueBinErr  error
)

// requireGlues puts the bundled glues on the PATH of t, built once, and
// skips t when python3, which runs them, is not on the PATH.
func requireGlues(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	glueBinOnce.Do(func() {
		var tools string
		if tools, glueBinErr = filepath.Abs(filepath.Join(examplesDir, "..", "tools")); glueBinErr != nil {
			return
		}
		glueBin, glueBinErr = os.MkdirTemp("", "csdfglues")
		for _, g := range bundledGlues {
			if glueBinErr != nil {
				return
			}
			out, err := exec.Command("go", "build", "-o", glueBin, filepath.Join(tools, g)).CombinedOutput()
			if err != nil {
				glueBinErr = &buildError{g, err, out}
			}
		}
	})
	if glueBinErr != nil {
		t.Fatal(glueBinErr)
	}
	t.Setenv("PATH", glueBin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

type buildError struct {
	glue string
	err  error
	out  []byte
}

func (e *buildError) Error() string {
	return "go build " + e.glue + ": " + e.err.Error() + "\n" + string(e.out)
}

// representationLanguage matches a CSDF-LANGUAGE of a representation: the languages the representations of src
// record, but go, which the tools read in-process.
var representationLanguage = regexp.MustCompile(`(?m)^' CSDF-LANGUAGE \S+ (\S+) \S+`)

// switchGlues are the -evaluator arguments csdfswitch is given for src:
// a bundled glue for each language its representations record but go.
func switchGlues(src string) []string {
	var args []string
	given := map[string]bool{"go": true}
	for _, m := range representationLanguage.FindAllStringSubmatch(src, -1) {
		if !given[m[1]] {
			given[m[1]] = true
			args = append(args, "-evaluator", "csdfglue-"+m[1])
		}
	}
	return args
}

// TestMain removes the bundled glues requireGlues built, after the tests.
func TestMain(m *testing.M) {
	code := m.Run()
	if glueBin != "" {
		_ = os.RemoveAll(glueBin)
	}
	os.Exit(code)
}
