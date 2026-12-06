package goglue

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
	"github.com/google/go-cmp/cmp"
)

func TestEmitAnswersTheFilesOfTheModelOfTheDiagramAndTheChecksData(t *testing.T) {
	// Setup
	var asked compile.EmitInputs
	emit := func(in compile.EmitInputs) (map[string][]byte, error) {
		asked = in
		return map[string][]byte{"main.go": []byte("package main\n")}, nil
	}

	// Execute
	got := served(t, NewEmitting([]string{"defs.go"}, (&spyStart{}).start, emit), `{"op": "emit", "diagram": {"states": []}, "checks": {"csdf-checks": 1, "types": {}}}`)

	// Assert
	if d := cmp.Diff([]string{`{"files":{"main.go":"package main\n"}}`}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
	want := compile.EmitInputs{Diagram: []byte(`{"states": []}`), Defs: []string{"defs.go"}, Checks: []byte(`{"csdf-checks": 1, "types": {}}`)}
	if d := cmp.Diff(want, asked); d != "" {
		t.Errorf("emitted of (-want +got):\n%s", d)
	}
}

func TestEmitRefusesARequestItCannotAnswer(t *testing.T) {
	emit := func(compile.EmitInputs) (map[string][]byte, error) { return nil, nil }
	tests := map[string]struct {
		glue          *Glue
		request, want string
	}{
		"no diagram":                {NewEmitting(nil, (&spyStart{}).start, emit), `{"op": "emit", "checks": {"csdf-checks": 1, "types": {}}}`, "no diagram"},
		"no checks data":            {NewEmitting(nil, (&spyStart{}).start, emit), `{"op": "emit", "diagram": {}}`, "no checks data"},
		"a glue that does not emit": {New(nil, (&spyStart{}).start), `{"op": "emit", "diagram": {}, "checks": {"csdf-checks": 1, "types": {}}}`, "does not provide emit"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := served(t, tc.glue, tc.request)

			// Assert
			if len(got) != 1 || !strings.Contains(got[0], `"error"`) || !strings.Contains(got[0], tc.want) {
				t.Errorf("got %q, want an error saying %q", got, tc.want)
			}
		})
	}
}
