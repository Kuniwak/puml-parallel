package tracesamp_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestParseAlphabet(t *testing.T) {
	testCases := map[string]struct {
		List    string
		TSV     string // "" for none
		Want    []string
		WantErr bool
	}{
		"the list, then the TSV, each element once": {
			List: "insert; stop;", TSV: "event\nreset\ninsert?x\nstop\n",
			Want: []string{"insert", "stop", "reset", "insert?x"},
		},
		"the TSV alone, quoted as a TSV is": {
			TSV:  "event\n\"in?x\"\n",
			Want: []string{"in?x"},
		},
		"no element in the list nor the TSV": {List: " ; ", TSV: "event\n", WantErr: true},
		"no element in the list alone":       {List: "", WantErr: true},
		"a TSV of another column":            {TSV: "path\na\n", WantErr: true},
		"an element that is no event":        {List: "a?", WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			var tsv io.Reader
			if tc.TSV != "" {
				tsv = strings.NewReader(tc.TSV)
			}

			// Execute
			got, err := tracesamp.ParseAlphabet(tc.List, tsv)

			// Assert
			if tc.WantErr {
				if err == nil {
					t.Errorf("want an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			texts := []string{}
			for _, e := range got {
				texts = append(texts, e.Text)
			}
			if diff := cmp.Diff(tc.Want, texts); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParseStrategyAndDistinctRefuseAnUnknownName(t *testing.T) {
	testCases := map[string]func(string) error{
		"a strategy": func(name string) error { _, err := tracesamp.ParseStrategy(name); return err },
		"a distinct": func(name string) error { _, err := tracesamp.ParseDistinct(name); return err },
	}
	for name, parse := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := parse("bogus")

			// Assert
			if err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestTheZeroAlphabetSourcePanics(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader(branching))
	defer func() {
		// Assert
		if recover() == nil {
			t.Error("want a panic")
		}
	}()

	// Execute
	tracesamp.AlphabetSource{}.Of(d)
}
