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

func TestEveryOptionOfCsdfirbmcIsTakenOrRefusedByNameByEachDriver(t *testing.T) {
	// Setup: what each driver takes; the glue options name no exploration,
	// an emitted model having its glue compiled in.
	glue := []string{"evaluator", "evaluator-module"}
	drivers := map[string]struct {
		taken    []string
		refusals []refusal
	}{
		"the bounded model checker": {taken: []string{"max-states", "jobs", "json", "env"}, refusals: checkRefusals},
		"the witness search":        {taken: []string{"max-states", "jobs", "env"}, refusals: witnessRefusals},
	}
	for name, d := range drivers {
		t.Run(name, func(t *testing.T) {
			// Execute
			options := csdfirbmcOptions(t)

			// Verify
			for _, o := range options {
				refused := slices.ContainsFunc(d.refusals, func(r refusal) bool { return r.name == o })
				taken := slices.Contains(d.taken, o)
				if refused == (taken || slices.Contains(glue, o)) {
					t.Errorf("csdfirbmc's --%s: refused %t, taken %t; want one of them", o, refused, taken)
				}
			}
		})
	}
}
