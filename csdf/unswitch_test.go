package csdf

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const unswitchSource = "@startuml\n' CSDF-REPRESENTATIONS ja go\n' CSDF-LANGUAGE go go 1\nstate \"S\" as s\ns : n ; N\n[*] --> s : n は 0 \\n @eq(n', 0)\ns --> s : e ; n は正 ; n は同じ \\n ; $n > 0 ; @eq(n', n)\n@enduml\n"

func TestSwitchStep2ReadsTheToolsOwnSyntax(t *testing.T) {
	// Setup
	want := "@startuml\n\n' CSDF-LANGUAGE go 1\nstate \"S\" as s\ns : n ; N\n[*] --> s : @eq(n', 0)\ns --> s : e ; $n > 0 ; @eq(n', n)\n@enduml\n"

	// Execute
	got, err := SwitchStep2("", strings.NewReader(unswitchSource), "go")

	// Assert
	if err != nil || got != want {
		t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(want, got))
	}

	// Teardown: nothing to undo.
}

func TestUnswitchWritesBackTheLinesOfOneRepresentation(t *testing.T) {
	crlf := strings.ReplaceAll(unswitchSource, "\n", "\r\n")
	tests := map[string]struct {
		source string
		edit   func(string) string
		want   string
	}{
		"nothing changed (lower boundary value)": {
			source: unswitchSource,
			edit:   func(s string) string { return s },
			want:   unswitchSource,
		},
		"a post added to a segment of a guard alone": {
			source: unswitchSource,
			edit: func(s string) string {
				return strings.Replace(s, "s --> s : e ; $n > 0 ; @eq(n', n)", "s --> s : e ; $n > 0 ; @eq(n', n) ∧ x", 1)
			},
			want: strings.Replace(unswitchSource, "; @eq(n', n)\n", "; @eq(n', n) ∧ x\n", 1),
		},
		"clauses and the language changed (representative value)": {
			source: unswitchSource,
			edit: func(s string) string {
				s = strings.Replace(s, "' CSDF-LANGUAGE go 1", "' CSDF-LANGUAGE go 2", 1)
				s = strings.Replace(s, "[*] --> s : @eq(n', 0)", "[*] --> s : csdfbuiltin.Eq($n', 0)", 1)
				return strings.Replace(s, "; @eq(n', n)", "; csdfbuiltin.Eq($n', $n)", 1)
			},
			want: "@startuml\n' CSDF-REPRESENTATIONS ja go\n' CSDF-LANGUAGE go go 2\nstate \"S\" as s\ns : n ; N\n[*] --> s : n は 0 \\n csdfbuiltin.Eq($n', 0)\ns --> s : e ; n は正 ; n は同じ \\n ; $n > 0 ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
		"the carriage return of a line kept": {
			source: crlf,
			edit:   func(s string) string { return strings.Replace(s, "@eq(n', 0)", "x", 1) },
			want:   strings.Replace(crlf, "@eq(n', 0)", "x", 1),
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			printed, err := SwitchStep2("", strings.NewReader(tt.source), "go")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := Unswitch("", strings.NewReader(tt.source), "go", strings.NewReader(tt.edit(printed)))

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("got %v (-want +got):\n%s", err, cmp.Diff(tt.want, got))
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestUnswitchRefuses(t *testing.T) {
	continued := "@startuml\n' CSDF-REPRESENTATIONS ja go\nstate \"S\" as s\ns --> s : e ; a /' x\n'/ \\n ; b\n@enduml\n"
	tests := map[string]struct {
		source  string
		edit    func(string) string
		wantErr string
	}{
		"a line added": {
			source:  unswitchSource,
			edit:    func(s string) string { return strings.Replace(s, "@startuml\n", "@startuml\n' added\n", 1) },
			wantErr: "adds or removes lines",
		},
		"a line of no clause changed": {
			source:  unswitchSource,
			edit:    func(s string) string { return strings.Replace(s, "s : n ; N", "s : n ; M", 1) },
			wantErr: "line 5",
		},
		"a directive of another representation changed": {
			source: unswitchSource,
			edit: func(s string) string {
				return strings.Replace(s, "\n\n' CSDF-LANGUAGE go 1", "\n' x\n' CSDF-LANGUAGE go 1", 1)
			},
			wantErr: "line 2",
		},
		"the marker of a directive of the representation changed": {
			source:  unswitchSource,
			edit:    func(s string) string { return strings.Replace(s, "' CSDF-LANGUAGE go 1", "' CSDF-POST-MODE go 1", 1) },
			wantErr: "line 3",
		},
		"an event changed": {
			source:  unswitchSource,
			edit:    func(s string) string { return strings.Replace(s, "s --> s : e ;", "s --> s : f ;", 1) },
			wantErr: "line 7",
		},
		"a label continued onto later lines": {
			source:  continued,
			edit:    func(s string) string { return strings.Replace(s, "; b", "; c", 1) },
			wantErr: "line 4",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			printed, err := SwitchStep2("", strings.NewReader(tt.source), "go")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = Unswitch("", strings.NewReader(tt.source), "go", strings.NewReader(tt.edit(printed)))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error holding %q", err, tt.wantErr)
			}

			// Teardown: nothing to undo.
		})
	}
}
