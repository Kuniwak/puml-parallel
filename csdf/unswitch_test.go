package csdf

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const unswitchSource = "@startuml\n' CSDF-REPRESENTATIONS ja go\n' CSDF-LANGUAGE go go 1\nstate \"S\" as s\ns : n ; N\n[*] --> s : n は 0 \\n @eq(n', 0)\ns --> s : e ; n は正 ; n は同じ \\n ; $n > 0 ; @eq(n', n)\n@enduml\n"

func TestSwitchStep2ReadsTheToolsOwnSyntax(t *testing.T) {
	// Execute
	got, err := SwitchStep2("", unswitchSource, "go")

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	want := "@startuml\n\n' CSDF-LANGUAGE go 1\nstate \"S\" as s\ns : n ; N\n[*] --> s : @eq(n', 0)\ns --> s : e ; $n > 0 ; @eq(n', n)\n@enduml\n"
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestUnswitchWritesBackTheLinesOfOneRepresentation(t *testing.T) {
	tests := map[string]struct {
		edit func(string) string
		want string
	}{
		"nothing changed (lower boundary value)": {
			edit: func(s string) string { return s },
			want: unswitchSource,
		},
		"a post added to a segment of a guard alone": {
			edit: func(s string) string {
				return strings.Replace(s, "s --> s : e ; $n > 0 ; @eq(n', n)", "s --> s : e ; $n > 0 ; @eq(n', n) ∧ x", 1)
			},
			want: strings.Replace(unswitchSource, "; @eq(n', n)\n", "; @eq(n', n) ∧ x\n", 1),
		},
		"clauses and the language changed (representative value)": {
			edit: func(s string) string {
				s = strings.Replace(s, "' CSDF-LANGUAGE go 1", "' CSDF-LANGUAGE go 2", 1)
				s = strings.Replace(s, "[*] --> s : @eq(n', 0)", "[*] --> s : csdfbuiltin.Eq($n', 0)", 1)
				return strings.Replace(s, "; @eq(n', n)", "; csdfbuiltin.Eq($n', $n)", 1)
			},
			want: "@startuml\n' CSDF-REPRESENTATIONS ja go\n' CSDF-LANGUAGE go go 2\nstate \"S\" as s\ns : n ; N\n[*] --> s : n は 0 \\n csdfbuiltin.Eq($n', 0)\ns --> s : e ; n は正 ; n は同じ \\n ; $n > 0 ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			printed, err := SwitchStep2("", unswitchSource, "go")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := Unswitch("", unswitchSource, "go", tt.edit(printed))

			// Verify
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestUnswitchRefuses(t *testing.T) {
	tests := map[string]struct {
		edit    func(string) string
		wantErr string
	}{
		"a line added": {
			edit:    func(s string) string { return strings.Replace(s, "@startuml\n", "@startuml\n' added\n", 1) },
			wantErr: "adds or removes lines",
		},
		"a line of no clause changed": {
			edit:    func(s string) string { return strings.Replace(s, "s : n ; N", "s : n ; M", 1) },
			wantErr: "line 5",
		},
		"a directive of another representation changed": {
			edit: func(s string) string {
				return strings.Replace(s, "\n\n' CSDF-LANGUAGE go 1", "\n' x\n' CSDF-LANGUAGE go 1", 1)
			},
			wantErr: "line 2",
		},
		"an event changed": {
			edit:    func(s string) string { return strings.Replace(s, "s --> s : e ;", "s --> s : f ;", 1) },
			wantErr: "line 7",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			printed, err := SwitchStep2("", unswitchSource, "go")
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = Unswitch("", unswitchSource, "go", tt.edit(printed))

			// Verify
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error holding %q", err, tt.wantErr)
			}
		})
	}
}

func TestUnswitchKeepsTheCarriageReturnOfALine(t *testing.T) {
	// Setup
	source := strings.ReplaceAll(unswitchSource, "\n", "\r\n")
	printed, err := SwitchStep2("", source, "go")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := Unswitch("", source, "go", strings.Replace(printed, "@eq(n', 0)", "x", 1))

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(source, "@eq(n', 0)", "x", 1); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnswitchRefusesALabelContinuedOntoLaterLines(t *testing.T) {
	// Setup
	source := "@startuml\n' CSDF-REPRESENTATIONS ja go\nstate \"S\" as s\ns --> s : e ; a /' x\n'/ \\n ; b\n@enduml\n"
	printed, err := SwitchStep2("", source, "go")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = Unswitch("", source, "go", strings.Replace(printed, "; b", "; c", 1))

	// Verify
	if err == nil || !strings.Contains(err.Error(), "line 4") {
		t.Errorf("got %v, want the refusal of line 4", err)
	}
}
