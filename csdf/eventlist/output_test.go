package eventlist

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWrite(t *testing.T) {
	type testCase struct {
		Name    string
		Failing bool
		Want    string
	}

	testCases := map[string]testCase{
		"text (representative value)": {Name: OutputNameText, Want: "a\nb?x\n"},
		"tsv (representative value)":  {Name: OutputNameTSV, Want: "event\na\nb?x\n"},
		"text to a failing writer":    {Name: OutputNameText, Failing: true},
		"tsv to a failing writer":     {Name: OutputNameTSV, Failing: true},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			o, err := ParseOutput(testCase.Name)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			var w io.Writer = &buf
			if testCase.Failing {
				w = failingWriter{}
			}

			// Execute
			err = Write(w, []string{"a", "b?x"}, o)

			// Verify
			if testCase.Failing {
				if err == nil {
					t.Error("want not nil, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(testCase.Want, buf.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestParseOutputRefusesAnUnknownName(t *testing.T) {
	// Execute
	_, err := ParseOutput("json")

	// Verify
	if err == nil {
		t.Error("want not nil, got nil")
	}
}
