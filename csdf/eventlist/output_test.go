package eventlist

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestWrite(t *testing.T) {
	type testCase struct {
		Name string
		Want string
	}

	testCases := map[string]testCase{
		"text (representative value)": {Name: OutputNameText, Want: "a\nb?x\n"},
		"tsv (representative value)":  {Name: OutputNameTSV, Want: "event\na\nb?x\n"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			o, err := ParseOutput(testCase.Name)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer

			// Execute
			if err := Write(&buf, []string{"a", "b?x"}, o); err != nil {
				t.Fatal(err)
			}

			// Verify
			if diff := cmp.Diff(testCase.Want, buf.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestWriteReportsAFailedWrite(t *testing.T) {
	for _, name := range []string{OutputNameText, OutputNameTSV} {
		t.Run(name, func(t *testing.T) {
			// Setup
			o, err := ParseOutput(name)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			err = Write(failingWriter{}, []string{"a"}, o)

			// Verify
			if err == nil {
				t.Error("want not nil, got nil")
			}
		})
	}
}

func TestParseOutputRefusesAnUnknownName(t *testing.T) {
	if _, err := ParseOutput("json"); err == nil {
		t.Error("want not nil, got nil")
	}
}
