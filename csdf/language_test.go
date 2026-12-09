package csdf

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/google/go-cmp/cmp"
)

func TestParseLanguageLine(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  *Language
	}{
		{name: "none", extra: "", want: nil},
		{name: "a name and a version", extra: "' CSDF-LANGUAGE python 1\n", want: &Language{Name: "python", Version: "1", Line: 6}},
		{name: "tabs around it", extra: "\t'\tCSDF-LANGUAGE\tpython\t1.2\t\n", want: &Language{Name: "python", Version: "1.2", Line: 6}},
		{name: "LANGUAGE-X is a plain comment", extra: "' CSDF-LANGUAGE-X python 1\n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			d, err := parseAccepting(withInputs(tt.extra))

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			if diff := cmp.Diff(tt.want, d.Language); diff != "" {
				t.Errorf("Language mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseRefusesLanguageLines(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  string
	}{
		{name: "no version", extra: "' CSDF-LANGUAGE python\n", want: "the CSDF-LANGUAGE line at line 6: expected \"<name> <version>\", not \"python\""},
		{name: "three words", extra: "' CSDF-LANGUAGE python 1 2\n", want: "the CSDF-LANGUAGE line at line 6: expected \"<name> <version>\""},
		{name: "a name that is no identifier", extra: "' CSDF-LANGUAGE py-thon 1\n", want: "the CSDF-LANGUAGE line at line 6: the name"},
		{name: "two lines", extra: "' CSDF-LANGUAGE python 1\n' CSDF-LANGUAGE python 1\n", want: "the CSDF-LANGUAGE at line 7: the diagram records its language at line 6 already"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			_, err := parseAccepting(withInputs(tt.extra))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestALanguageLineCrossesTheSyntaxTreeJSON(t *testing.T) {
	// Setup
	tree, err := Parse("", strings.NewReader(withInputs("' CSDF-LANGUAGE python 1\n")))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	data, err := cst.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	back, err := cst.ReadSyntaxTree(bytes.NewReader(data))

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `{"kind":"language","line":6,"col":1,"representation":"","body_col":17,"name":"python","version":"1"}`) {
		t.Errorf("the syntax tree JSON holds no language element: %s", data)
	}
	if diff := cmp.Diff(tree, back); diff != "" {
		t.Errorf("the tree read back differs (-want +got):\n%s", diff)
	}
}
