package tracetsv

import (
	"fmt"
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
						{Taken: &tracechk.EdgeGuard{Edge: 0, Values: [][]*bool{{tv, fv}, {tv}}}, Untaken: []tracechk.EdgeGuard{{Edge: 2, Values: [][]*bool{{fv}}}}},
						{Taken: &tracechk.EdgeGuard{Edge: 1, Values: [][]*bool{}}},
					},
					{{Untaken: []tracechk.EdgeGuard{{Edge: 3, Values: [][]*bool{{tv}}}}}},
				},
			},
		},
		"an empty guard cell gives no values of its event": {
			Input: versionRow + "event\trefuse\tguard\na\t\t\n\tc\t\nb\t\t0=F\n",
			Want: &tracechk.Trace{
				Events:   []string{"a", "b"},
				Refusals: []tracechk.Refusal{{After: 1, Events: []string{"c"}}},
				Guards:   [][]tracechk.GuardStep{nil, {{Taken: &tracechk.EdgeGuard{Edge: 0, Values: [][]*bool{{fv}}}}}},
			},
		},
		"a guard on a row of no event":           {Input: versionRow + "event\trefuse\tguard\n\tc\t0=T\n"},
		"a leaf neither T nor F":                 {Input: versionRow + "event\tguard\na\t0=Tx\n"},
		"a conjunct of no leaf":                  {Input: versionRow + "event\tguard\na\t0=T,\n"},
		"two spaces between steps in guard":      {Input: versionRow + "event\tguard\na\t0=T  0=T\n"},
		"an edge of no index":                    {Input: versionRow + "event\tguard\na\tT\n"},
		"a negative edge index":                  {Input: versionRow + "event\tguard\na\t-1=T\n"},
		"an end edge not taken":                  {Input: versionRow + "event\tguard\na\t0=T;✓\n"},
		"an empty edge after ;":                  {Input: versionRow + "event\tguard\na\t0=T;\n"},
		"✓ before another event":                 {Input: versionRow + "event\n✓\na\n"},
		"[*] is not the spelling of termination": {Input: versionRow + "event\n[*]\n"},
		"[*] in refuse":                          {Input: versionRow + "event\trefuse\na\t[*]\n"},
		"an empty event without a refusal":       {Input: versionRow + "event\trefuse\na\t\n\t\n"},
		"tau is not visible in refuse":           {Input: versionRow + "event\trefuse\na\ttau\n"},
		"two spaces in refuse":                   {Input: versionRow + "event\trefuse\na\tc  d\n"},
		"a leading space in refuse":              {Input: versionRow + "event\trefuse\na\t c\n"},
		"missing header":                         {Input: versionRow + "insert?coin\n"},
		"header in the wrong case":               {Input: versionRow + "Event\ninsert?coin\n"},
		"tau is not visible":                     {Input: versionRow + "event\ntau\n"},
		"two columns under a one-column header":  {Input: versionRow + "event\ninsert?coin\tfoo\n"},
		"a trace of version 1, without the version row, its rows counted from its header": {
			Input: "event\trefuse\ninsert?coin\tx\n",
			Want:  &tracechk.Trace{Events: []string{"insert?coin"}, Refusals: []tracechk.Refusal{{After: 1, Events: []string{"x"}}}},
		},
		"a row of version 1 numbered from its header": {Input: "event\ntau\n"},
		"a version row of another version":            {Input: "csdf-trace\t3\nevent\n"},
		"a version row of another kind":               {Input: "csdf-cover\t2\nevent\n"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(testCase.Input)

			// Execute
			got, err := Read(r)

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

func TestReadTSVNamesWhatIsWrongWithTheHeader(t *testing.T) {
	testCases := map[string]struct {
		Input string
		Want  string
	}{
		"an unknown column": {
			Input: versionRow + "event\tfoo\n",
			Want:  `want a header row "event", optionally with "refuse" and "guard", got an unknown column "foo"`,
		},
		"a repeated column": {
			Input: versionRow + "event\trefuse\trefuse\n",
			Want:  `want a header row "event", optionally with "refuse" and "guard", got "refuse" twice`,
		},
		"no event column": {
			Input: versionRow + "refuse\n",
			Want:  `want a header row "event", optionally with "refuse" and "guard", got no "event"`,
		},
		"no header": {
			Input: versionRow,
			Want:  `want a header row "event", optionally with "refuse" and "guard", got nothing`,
		},
		"a row of the kind of another version": {
			Input: "csdf-trace\t3\nevent\n",
			Want:  `want the first row "csdf-trace\t2", a trace TSV of version 2, got "csdf-trace\t3"`,
		},
		"a row of version 1 numbered from its header": {
			Input: "event\ntau\n",
			Want:  `row 2: "tau" is internal and cannot appear in a trace`,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(tc.Input)

			// Execute
			_, err := Read(r)

			// Verify
			if diff := cmp.Diff(tc.Want, fmt.Sprint(err)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// tv and fv are a leaf true and a leaf false; nil is a leaf not evaluated.
var tv, fv = new(bool), new(bool)

func init() { *tv = true }
