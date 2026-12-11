package tracechk_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestReadTraceNamesTheTraceInItsError(t *testing.T) {
	// Setup
	r := strings.NewReader(`{"version": 2}`)

	// Execute
	_, err := tracechk.ReadTrace("trace.json", r)

	// Verify
	var readErr *tracechk.ReadError
	if !errors.As(err, &readErr) {
		t.Fatalf("want a *ReadError, got %#v", err)
	}
	if want := "trace.json: a trace JSON of version 2: want version 3"; err.Error() != want {
		t.Errorf("want %q, got %q", want, err.Error())
	}
}

func TestReadTraceListTSV(t *testing.T) {
	type testCase struct {
		Input string
		// Want is the paths; nil when an error is wanted.
		Want []string
	}

	testCases := map[string]testCase{
		"one path per row under a path header": {
			Input: "path\ntraces/a.tsv\ntraces/b.tsv\n",
			Want:  []string{"traces/a.tsv", "traces/b.tsv"},
		},
		"quoted fields follow CSV with a tab delimiter, blank lines are skipped": {
			Input: "path\n\"a\tb.tsv\"\n\nc.tsv",
			Want:  []string{"a\tb.tsv", "c.tsv"},
		},
		"header only (lower boundary value)": {
			Input: "path\n",
			Want:  []string{},
		},
		"trace header instead": {Input: "csdf-trace\t2\nevent\ninsert?coin\n"},
		"empty input":          {Input: ""},
		"two columns":          {Input: "path\na.tsv\tb.tsv\n"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(testCase.Input)

			// Execute
			got, err := tracechk.ReadTraceListTSV(r)

			// Verify
			if testCase.Want == nil {
				if err == nil {
					t.Errorf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("want nil, got %v", err)
			}
			if diff := cmp.Diff(testCase.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadTraceFiles(t *testing.T) {
	// Setup
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	if err := os.WriteFile(a, []byte(`{"version": 3, "steps": [{"event": "x"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(`{"version": 3, "refusals": [{"after": 1, "events": ["z"]}], "steps": [{"event": "y"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	testCases := map[string]struct {
		List    string
		Want    []tracechk.Trace
		WantErr string
	}{
		"each trace the list names, named by its path, in the list's order": {
			List: "path\n" + b + "\n" + a + "\n",
			Want: []tracechk.Trace{
				{Name: b, Events: []string{"y"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"z"}}}},
				{Name: a, Events: []string{"x"}},
			},
		},
		"no trace of a list of no path (lower boundary value)": {List: "path\n", Want: []tracechk.Trace{}},
		"a path naming no file":                                {List: "path\n" + filepath.Join(dir, "none.json") + "\n", WantErr: "none.json"},
		"a list without its header":                            {List: a + "\n", WantErr: "want a header row"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tracechk.ReadTraceFiles(strings.NewReader(tc.List))

			// Verify
			if tc.WantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
					t.Errorf("want an error containing %q, got %v", tc.WantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}
