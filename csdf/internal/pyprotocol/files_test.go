package pyprotocol_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyprotocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

func TestOptionalStringIsTheFieldOrTheDefault(t *testing.T) {
	tests := map[string]struct {
		r    *pyvalue.Object
		want string
	}{
		"given":  {pyvalue.Obj("op", "emit", "theory", "Csdf_Spec"), "Csdf_Spec"},
		"absent": {pyvalue.Obj("op", "emit"), "Csdf_Diagram"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyprotocol.OptionalString(tc.r, "theory", "Csdf_Diagram")

			// Assert
			if err != nil || got != tc.want {
				t.Errorf("OptionalString = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestOptionalStringRefusesAFieldNotAString(t *testing.T) {
	// Execute
	_, err := pyprotocol.OptionalString(pyvalue.Obj("op", "emit", "theory", pyvalue.IntOf(1)), "theory", "")

	// Assert
	if err == nil {
		t.Error("OptionalString accepted a number")
	}
}

func TestFilesAnswerIsTheFilesOrTheError(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		err   error
		want  string
	}{
		"files":    {map[string]string{"b": "2", "a": "1"}, nil, `{"files": {"a": "1", "b": "2"}}`},
		"an error": {nil, errors.New("refused"), `{"error": "refused"}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := pyprotocol.FilesAnswer(tc.files, tc.err)

			// Assert
			if err != nil || pyvalue.Dumps(got) != tc.want {
				t.Errorf("FilesAnswer = %s, %v; want %s", pyvalue.Dumps(got), err, tc.want)
			}
		})
	}
}
