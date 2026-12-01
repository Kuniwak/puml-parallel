package csdf

import (
	"strings"
	"testing"
)

func TestParsePostModeLine(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  string
	}{
		{name: "none", extra: "", want: ""},
		{name: "predicate", extra: "' CSDF-POST-MODE predicate\n", want: "predicate"},
		{name: "tabs around it", extra: "\t'\tCSDF-POST-MODE\tpredicate\t\n", want: "predicate"},
		{name: "POST-MODE-X is a plain comment", extra: "' CSDF-POST-MODE-X predicate\n", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			d, err := parseAccepting(withInputs(tt.extra))

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			if d.PostMode != tt.want {
				t.Errorf("PostMode = %q, want %q", d.PostMode, tt.want)
			}
		})
	}
}

func TestParseRefusesPostModeLines(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  string
	}{
		{name: "an unknown mode", extra: "' CSDF-POST-MODE functions\n", want: "the CSDF-POST-MODE line at line 6: expected predicate or next-state-func, not \"functions\""},
		{name: "next-state-func", extra: "' CSDF-POST-MODE next-state-func\n", want: "the CSDF-POST-MODE next-state-func at line 6 is not supported yet"},
		{name: "two lines", extra: "' CSDF-POST-MODE predicate\n' CSDF-POST-MODE predicate\n", want: "the CSDF-POST-MODE at line 7: the diagram records its post mode at line 6 already"},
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
