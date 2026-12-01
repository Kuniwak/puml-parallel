package csdf

import (
	"reflect"
	"strings"
	"testing"
)

// withInputs is a diagram two of whose edges receive two fields on start
// and one sends on stop, with the lines extra after its states.
func withInputs(extra string) string {
	return `@startuml
state "Idle" as idle
idle : n
state "Busy" as busy
busy : n
` + extra + `[*] --> idle
idle --> busy : start?job?prio
busy --> idle : start?task?level
busy --> idle : stop!n
@enduml
`
}

func TestParseInputsLines(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  map[string]Inputs
	}{
		{name: "none", extra: "", want: nil},
		{
			name:  "one function of two fields",
			extra: "' CSDF-INPUTS start = Jobs; 2, 1\n",
			want:  map[string]Inputs{"start": {Channel: "start", Function: "Jobs", Positions: []int{2, 1}, Line: 6}},
		},
		{
			name:  "tabs and no spaces around =, ; and ,",
			extra: "\t'\tCSDF-INPUTS\tstart=Jobs;1,2\t\n",
			want:  map[string]Inputs{"start": {Channel: "start", Function: "Jobs", Positions: []int{1, 2}, Line: 6}},
		},
		{name: "INPUTS-X is a plain comment", extra: "' CSDF-INPUTS-X start = Jobs; 1\n", want: nil},
		{name: "inside an ignore region", extra: "' CSDF-IGNORE-BEGIN\n' CSDF-INPUTS start = Jobs; 1\n' CSDF-IGNORE-END\n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			d, err := parseAccepting(withInputs(tt.extra))

			// Assert
			if err != nil {
				t.Fatalf("parseAccepting() error = %v", err)
			}
			if !reflect.DeepEqual(d.Inputs, tt.want) {
				t.Errorf("Inputs = %#v, want %#v", d.Inputs, tt.want)
			}
		})
	}
}

func TestParseRefusesInputsLines(t *testing.T) {
	tests := []struct {
		name  string
		extra string
		want  string
	}{
		{name: "no position", extra: "' CSDF-INPUTS start = Jobs;\n", want: "the CSDF-INPUTS line at line 6"},
		{name: "no function", extra: "' CSDF-INPUTS start = ; 1\n", want: "the CSDF-INPUTS line at line 6"},
		{name: "position zero", extra: "' CSDF-INPUTS start = Jobs; 0\n", want: "the CSDF-INPUTS line at line 6: expected a position"},
		{name: "a position with a sign", extra: "' CSDF-INPUTS start = Jobs; +1\n", want: "the CSDF-INPUTS line at line 6: expected a position"},
		{name: "a trailing comma", extra: "' CSDF-INPUTS start = Jobs; 1,\n", want: "the CSDF-INPUTS line at line 6"},
		{name: "a position twice", extra: "' CSDF-INPUTS start = Jobs; 1, 1\n", want: "the CSDF-INPUTS of start at line 6 lists the position 1 twice"},
		{name: "two lines for one channel", extra: "' CSDF-INPUTS start = Jobs; 1\n' CSDF-INPUTS start = Tasks; 2\n", want: "the CSDF-INPUTS of start at line 7: the channel start has one at line 6 already"},
		{name: "a channel no edge carries", extra: "' CSDF-INPUTS begin = Jobs; 1\n", want: "the CSDF-INPUTS of begin at line 6: no edge of the diagram is on begin"},
		{name: "a position past the fields", extra: "' CSDF-INPUTS start = Jobs; 3\n", want: "the CSDF-INPUTS of start at line 6: the edge idle --> busy at line 8 has no received field at position 3"},
		{name: "a sent field", extra: "' CSDF-INPUTS stop = Jobs; 1\n", want: "the CSDF-INPUTS of stop at line 6: the edge busy --> idle at line 10 has no received field at position 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Execute
			_, err := parseAccepting(withInputs(tt.extra))

			// Assert
			if err == nil {
				t.Fatal("parseAccepting() error = nil")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}
