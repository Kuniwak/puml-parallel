package cliflag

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
	// Setup: csdfirbmc's options, and what each driver takes; the glue
	// options name no exploration, an emitted model having its glue
	// compiled in.
	options := csdfirbmcOptions(t)
	glue := []string{"evaluator", "evaluator-module"}
	drivers := map[string]struct {
		taken    []string
		refusals []Refusal
	}{
		"the bounded model checker": {taken: []string{"max-states", "jobs", "json", "env", "por", "symmetry", "stats"}, refusals: CheckRefusals()},
		"the witness search":        {taken: []string{"max-states", "jobs", "env"}, refusals: WitnessRefusals()},
	}
	for name, d := range drivers {
		t.Run(name, func(t *testing.T) {
			// Execute: the options both or neither taken and refused.
			var got []string
			for _, o := range options {
				refused := slices.ContainsFunc(d.refusals, func(r Refusal) bool { return r.Name == o })
				if refused == (slices.Contains(d.taken, o) || slices.Contains(glue, o)) {
					got = append(got, o)
				}
			}

			// Verify
			if len(got) > 0 {
				t.Errorf("csdfirbmc's options %q are both or neither taken and refused; want one of them", got)
			}
		})
	}
}
