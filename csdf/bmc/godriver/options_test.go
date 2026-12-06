package godriver

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// csdfirbmcOptions are the options csdfirbmc declares, read from its
// sources: csdfirbmc is the Python package csdfbmc, which no Go code can
// import, so the list the driver refuses is kept by hand and held to these.
func csdfirbmcOptions(t *testing.T) []string {
	t.Helper()
	declared := regexp.MustCompile(`add_argument\("--([a-z-]+)"`)
	var out []string
	for _, f := range []string{"../../../csdfbmc/__main__.py", "../../../csdfbmc/cli.py"} {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range declared.FindAllStringSubmatch(string(src), -1) {
			out = append(out, m[1])
		}
	}
	return out
}

func TestEveryOptionOfCsdfirbmcIsTakenOrRefusedByName(t *testing.T) {
	// Setup: the driver takes these; the glue options name no exploration,
	// an emitted model having its glue compiled in.
	taken := []string{"max-states", "jobs", "json", "env"}
	glue := []string{"evaluator", "evaluator-module"}

	// Execute
	options := csdfirbmcOptions(t)

	// Verify
	for _, o := range options {
		refused := slices.ContainsFunc(unsupported, func(u struct {
			name   string
			isBool bool
		}) bool {
			return u.name == o
		})
		if !refused && !slices.Contains(taken, o) && !slices.Contains(glue, o) {
			t.Errorf("csdfirbmc's --%s is neither taken nor refused by name", o)
		}
	}
}
