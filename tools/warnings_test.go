package tools

import (
	"bytes"
	"testing"
)

type said string

func (s said) String() string { return string(s) }

func TestWriteWarningsWritesEachWarningOnALineInTheOrderGiven(t *testing.T) {
	// Setup
	var buf bytes.Buffer

	// Execute
	WriteWarnings(&buf, []said{"line 3: hide is not drawn", "line 2: skinparam is not drawn"})

	// Assert
	want := "Warning: line 3: hide is not drawn\nWarning: line 2: skinparam is not drawn\n"
	if got := buf.String(); got != want {
		t.Errorf("WriteWarnings() wrote %q, want %q", got, want)
	}
}
