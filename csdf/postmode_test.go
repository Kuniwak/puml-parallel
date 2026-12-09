package csdf

import (
	"errors"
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
		{name: "next-state-func", extra: "' CSDF-POST-MODE next-state-func\n", want: "next-state-func"},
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

func TestPostModeOfIsTheOneLineRecordingThePostMode(t *testing.T) {
	tests := map[string]struct {
		source   string
		wantMode string
		wantLine int
		wantErr  string
	}{
		"none": {source: "@startuml\n[*] --> a\n@enduml\n"},
		"one":  {source: "@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n", wantMode: "predicate", wantLine: 3},
		"two":  {source: "@startuml\n' CSDF-POST-MODE predicate\n[*] --> a\n' CSDF-POST-MODE next-state-func\n@enduml\n", wantErr: "the CSDF-POST-MODE at line 4: the diagram records its post mode at line 2 already"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := Parse("test.puml", strings.NewReader(tt.source))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := PostModeOf(tree.Body)

			// Assert
			if tt.wantErr != "" {
				var parseErr *ParseError
				if !errors.As(err, &parseErr) || !strings.Contains(err.Error(), tt.wantErr) || parseErr.Line != 4 {
					t.Fatalf("PostModeOf() = %v, want a ParseError at line 4 mentioning %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantMode == "" {
				if got != nil {
					t.Fatalf("PostModeOf() = %+v, want nil", got)
				}
				return
			}
			if got == nil || got.Mode != tt.wantMode || got.Line != tt.wantLine {
				t.Fatalf("PostModeOf() = %+v, want %s at line %d", got, tt.wantMode, tt.wantLine)
			}
		})
	}
}
