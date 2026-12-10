package tracechk_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

// versionRow is the first row of a trace TSV of version 2.
const versionRow = "csdf-trace\t2\n"

func TestReadTSV(t *testing.T) {
	type testCase struct {
		Input string
		// Want is the trace; nil when an error is wanted.
		Want *tracechk.Trace
	}

	testCases := map[string]testCase{
		"one event per row under an event header": {
			Input: versionRow + "event\ninsert?coin\nshowPurchasable?purchasableProducts\n",
			Want:  &tracechk.Trace{Events: []string{"insert?coin", "showPurchasable?purchasableProducts"}},
		},
		"quoted fields follow CSV with a tab delimiter, CRLF and a missing last newline are accepted, blank lines are skipped": {
			Input: versionRow + "event\r\n\"a\tb\"\r\n\n\"say \"\"hi\"\"\"\nplain (x)",
			Want:  &tracechk.Trace{Events: []string{"a\tb", "say \"hi\"", "plain (x)"}},
		},
		"header only (lower boundary value)": {
			Input: versionRow + "event\n",
			Want:  &tracechk.Trace{Events: []string{}},
		},
		"a refuse column lists the events refused after the row's event, separated by spaces": {
			Input: versionRow + "event\trefuse\na\t\nb\tc d\n",
			Want: &tracechk.Trace{
				Events:   []string{"a", "b"},
				Refusals: []tracechk.Refusal{{After: 2, Events: []string{"c", "d"}}},
			},
		},
		"columns are found by their header": {
			Input: versionRow + "refuse\tevent\nc\ta\n",
			Want: &tracechk.Trace{
				Events:   []string{"a"},
				Refusals: []tracechk.Refusal{{After: 1, Events: []string{"c"}}},
			},
		},
		"an empty event with a refusal states the refusal without a new event": {
			Input: versionRow + "event\trefuse\n\tc\na\t\n\td\n",
			Want: &tracechk.Trace{
				Events:   []string{"a"},
				Refusals: []tracechk.Refusal{{After: 0, Events: []string{"c"}}, {After: 1, Events: []string{"d"}}},
			},
		},
		"✓ ends a trace, and may be refused": {
			Input: versionRow + "event\trefuse\na\t✓\n✓\t\n",
			Want: &tracechk.Trace{
				Events:   []string{"a", "✓"},
				Refusals: []tracechk.Refusal{{After: 1, Events: []string{"✓"}}},
			},
		},
		"a guard column gives per event each step up to it, the edge taken and those not taken": {
			Input: versionRow + "event\tguard\na\t0=TF,T;2=F 1=-\n✓\t✓;3=T\n",
			Want: &tracechk.Trace{
				Events: []string{"a", "✓"},
				Guards: [][]tracechk.GuardStep{
					{
						{Taken: tracechk.EdgeGuard{Edge: 0, Values: [][]bool{{true, false}, {true}}}, Untaken: []tracechk.EdgeGuard{{Edge: 2, Values: [][]bool{{false}}}}},
						{Taken: tracechk.EdgeGuard{Edge: 1, Values: [][]bool{}}},
					},
					{{End: true, Untaken: []tracechk.EdgeGuard{{Edge: 3, Values: [][]bool{{true}}}}}},
				},
			},
		},
		"an empty guard cell gives no values of its event": {
			Input: versionRow + "event\trefuse\tguard\na\t\t\n\tc\t\nb\t\t0=F\n",
			Want: &tracechk.Trace{
				Events:   []string{"a", "b"},
				Refusals: []tracechk.Refusal{{After: 1, Events: []string{"c"}}},
				Guards:   [][]tracechk.GuardStep{nil, {{Taken: tracechk.EdgeGuard{Edge: 0, Values: [][]bool{{false}}}}}},
			},
		},
		"a guard on a row of no event":                  {Input: versionRow + "event\trefuse\tguard\n\tc\t0=T\n"},
		"a leaf neither T nor F":                        {Input: versionRow + "event\tguard\na\t0=Tx\n"},
		"a conjunct of no leaf":                         {Input: versionRow + "event\tguard\na\t0=T,\n"},
		"two spaces between steps in guard":             {Input: versionRow + "event\tguard\na\t0=T  0=T\n"},
		"an edge of no index":                           {Input: versionRow + "event\tguard\na\tT\n"},
		"a negative edge index":                         {Input: versionRow + "event\tguard\na\t-1=T\n"},
		"an end edge not taken":                         {Input: versionRow + "event\tguard\na\t0=T;✓\n"},
		"an empty edge after ;":                         {Input: versionRow + "event\tguard\na\t0=T;\n"},
		"✓ before another event":                        {Input: versionRow + "event\n✓\na\n"},
		"[*] is not the spelling of termination":        {Input: versionRow + "event\n[*]\n"},
		"[*] in refuse":                                 {Input: versionRow + "event\trefuse\na\t[*]\n"},
		"an empty event without a refusal":              {Input: versionRow + "event\trefuse\na\t\n\t\n"},
		"tau is not visible in refuse":                  {Input: versionRow + "event\trefuse\na\ttau\n"},
		"two spaces in refuse":                          {Input: versionRow + "event\trefuse\na\tc  d\n"},
		"a leading space in refuse":                     {Input: versionRow + "event\trefuse\na\t c\n"},
		"missing header":                                {Input: versionRow + "insert?coin\n"},
		"header in the wrong case":                      {Input: versionRow + "Event\ninsert?coin\n"},
		"tau is not visible":                            {Input: versionRow + "event\ntau\n"},
		"two columns under a one-column header":         {Input: versionRow + "event\ninsert?coin\tfoo\n"},
		"a trace of version 1, without the version row": {Input: "event\ninsert?coin\n"},
		"a version row of another version":              {Input: "csdf-trace\t3\nevent\n"},
		"a version row of another kind":                 {Input: "csdf-cover\t2\nevent\n"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(testCase.Input)

			// Execute
			got, err := tracechk.ReadTSV(r)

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
			if diff := cmp.Diff(*testCase.Want, got); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadTraceNamesTheTraceInItsError(t *testing.T) {
	// Setup
	r := strings.NewReader(versionRow + "no header\n")

	// Execute
	_, err := tracechk.ReadTrace("trace.tsv", r)

	// Verify
	var readErr *tracechk.ReadError
	if !errors.As(err, &readErr) {
		t.Fatalf("want a *ReadError, got %#v", err)
	}
	if want := "trace.tsv: want a header row \"event\", optionally with \"refuse\" and \"guard\", got an unknown column \"no header\""; err.Error() != want {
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
		"trace header instead": {Input: versionRow + "event\ninsert?coin\n"},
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

func TestReadTSVNamesWhatIsWrongWithTheHeader(t *testing.T) {
	testCases := map[string]struct {
		Input string
		Want  string
	}{
		"an unknown column": {
			Input: versionRow + "event\tfoo\n",
			Want:  `tracechk.ReadTSV: want a header row "event", optionally with "refuse" and "guard", got an unknown column "foo"`,
		},
		"a repeated column": {
			Input: versionRow + "event\trefuse\trefuse\n",
			Want:  `tracechk.ReadTSV: want a header row "event", optionally with "refuse" and "guard", got "refuse" twice`,
		},
		"no event column": {
			Input: versionRow + "refuse\n",
			Want:  `tracechk.ReadTSV: want a header row "event", optionally with "refuse" and "guard", got no "event"`,
		},
		"no header": {
			Input: versionRow,
			Want:  `tracechk.ReadTSV: want a header row "event", optionally with "refuse" and "guard", got nothing`,
		},
		"no version row": {
			Input: "event\n",
			Want:  `tracechk.ReadTSV: want the first row "csdf-trace\t2", a trace TSV of version 2, got "event": a trace of version 1 is written again with the row first`,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(tc.Input)

			// Execute
			_, err := tracechk.ReadTSV(r)

			// Verify
			if diff := cmp.Diff(tc.Want, fmt.Sprint(err)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestReadTraceFiles(t *testing.T) {
	// Setup
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.tsv"), filepath.Join(dir, "b.tsv")
	if err := os.WriteFile(a, []byte(versionRow+"event\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(versionRow+"event\trefuse\ny\tz\n"), 0o644); err != nil {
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
		"a path naming no file":                                {List: "path\n" + filepath.Join(dir, "none.tsv") + "\n", WantErr: "none.tsv"},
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
