package guardjudge_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
)

// script is the command line of a model that is the shell script body.
func script(body string) []string { return []string{"sh", "-c", body, "sh"} }

func TestInvokeReadsTheLineOfEachTraceOrRefusesWhatTheModelGives(t *testing.T) {
	line := func(name string) string { return `{"trace":"` + name + `","runs":1,"all":[],"some":[]}` }
	tests := map[string]struct {
		argv       []string
		want       map[string]guardjudge.Judged
		wantFailed bool
		wantWhy    string
	}{
		"a line of each trace": {argv: script("cat >/dev/null; echo '" + line("a.json") + "'; echo '" + line("b.json") + "'"),
			want: map[string]guardjudge.Judged{"a.json": {Trace: "a.json", Runs: 1, All: []guard.Item{}, Some: []guard.Item{}}, "b.json": {Trace: "b.json", Runs: 1, All: []guard.Item{}, Some: []guard.Item{}}}},
		"a model failing, its standard error": {argv: script("cat >/dev/null; echo refused >&2; exit 2"), wantFailed: true,
			wantWhy: "refused"},
		"no line of a trace": {argv: script("cat >/dev/null; echo '" + line("a.json") + "'"),
			wantWhy: "printed no line of b.json"},
		"a line not of a trace's guard items": {argv: script("cat >/dev/null; echo oops"),
			wantWhy: `printed "oops", not a line of a trace's guard items: invalid character 'o' looking for beginning of value`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := guardjudge.Invoke(t.Context(), tc.argv, os.Environ(), 3, []string{"a.json", "b.json"})

			// Verify
			if tc.wantWhy == "" {
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(tc.want, got); diff != "" {
					t.Errorf("(-want +got):\n%s", diff)
				}
				return
			}
			var invokeErr *guardjudge.InvokeError
			if !errors.As(err, &invokeErr) || invokeErr.Failed != tc.wantFailed || invokeErr.Why != tc.wantWhy {
				t.Errorf("err = %#v, want an *InvokeError failed %t of %q", err, tc.wantFailed, tc.wantWhy)
			}
		})
	}
}

func TestInvokeGivesTheModelTheTraceListAsATraceListTSV(t *testing.T) {
	// Execute
	_, err := guardjudge.Invoke(t.Context(), script("cat >&2; exit 1"), os.Environ(), 3, []string{"a\"b.json", "c\td.json"})

	// Verify
	var invokeErr *guardjudge.InvokeError
	if !errors.As(err, &invokeErr) || !invokeErr.Failed {
		t.Fatalf("err = %v, want a failed *InvokeError", err)
	}
	if want := "path\n\"a\"\"b.json\"\n\"c\td.json\""; invokeErr.Why != want {
		t.Errorf("the list = %q, want %q", invokeErr.Why, want)
	}
}

func TestInvokeRefusesNoEnvironment(t *testing.T) {
	// Execute
	_, err := guardjudge.Invoke(t.Context(), script("exit 0"), nil, 3, nil)

	// Verify
	if err == nil || !strings.Contains(err.Error(), "no environment") {
		t.Errorf("err = %v, want a refusal of no environment", err)
	}
}
