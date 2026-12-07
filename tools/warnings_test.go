package tools

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

type said string

func (s said) String() string { return string(s) }

func TestWriteWarningsWarnsOfEachWarningOnceInTheOrderGiven(t *testing.T) {
	tests := map[string]struct {
		warnings []said
		want     string
	}{
		"two warnings, in the order given": {
			warnings: []said{"line 3: hide is not drawn", "line 2: skinparam is not drawn"},
			want:     "Warning: line 3: hide is not drawn\nWarning: line 2: skinparam is not drawn\n",
		},
		"a warning the same as one before it, once": {
			warnings: []said{"line 3: hide is not drawn", "line 3: hide is not drawn"},
			want:     "Warning: line 3: hide is not drawn\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer

			// Execute
			WriteWarnings(cli.NewWarner(&buf), tt.warnings)

			// Assert
			if got := buf.String(); got != tt.want {
				t.Errorf("WriteWarnings() wrote %q, want %q", got, tt.want)
			}
		})
	}
}
