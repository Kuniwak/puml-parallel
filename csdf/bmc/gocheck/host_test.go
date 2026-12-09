package gocheck

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

// hostDiagram is a diagram JSON, as core.MarshalDiagram writes it, of a
// start state holding no variable.
func hostDiagram(t *testing.T) []byte {
	t.Helper()
	d, err := step2test.ReadBytes("test.puml", strings.NewReader("@startuml\nstate \"S\" as s0\n[*] --> s0\n' CSDF-POST-MODE predicate\n@enduml\n"), coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := core.MarshalDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestHostAnswersNextOfTheDiagramItKeeps(t *testing.T) {
	// Setup
	h := NewHost(inprocess.Atoms{}, inprocess.Module{})
	h.WriteFile("/csdfrepl/d.json", hostDiagram(t))

	// Execute
	r := h.Run([]string{"next", "/csdfrepl/d.json", "--initial"})

	// Assert
	if r.Code != 0 || r.Stdout != "{\"candidates\": [{\"params\": {}, \"values\": []}]}\n" {
		t.Errorf("Run() = %+v, want the one candidate of no values", r)
	}
}

func TestHostAnswersNextOfADiagramWrittenWithMarkersAsOfItsBuiltins(t *testing.T) {
	for name, clause := range map[string]string{"builtins": "@eq(n', 3)", "markers": "csdfbuiltin.Eq($n', csdfbuiltin.Int(3))"} {
		t.Run(name, func(t *testing.T) {
			// Setup
			d, err := step2test.ReadBytes("test.puml", strings.NewReader("@startuml\n' CSDF-LANGUAGE go 2\nstate \"S\" as s0\ns0 : n ; Nat\n[*] --> s0 : "+clause+"\n' CSDF-POST-MODE predicate\n@enduml\n"), coreio.NoLift)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := core.MarshalDiagram(d)
			if err != nil {
				t.Fatal(err)
			}
			h := NewHost(inprocess.Atoms{}, inprocess.Module{})
			h.WriteFile("/csdfrepl/d.json", raw)

			// Execute
			r := h.Run([]string{"next", "/csdfrepl/d.json", "--initial"})

			// Assert
			if r.Code != 0 || r.Stdout != "{\"candidates\": [{\"params\": {}, \"values\": [3]}]}\n" {
				t.Errorf("Run() = %+v, want the one candidate of 3", r)
			}
		})
	}
}

func TestHostRefusesWhatItCannotAnswer(t *testing.T) {
	tests := map[string]struct {
		args   []string
		remove bool
		want   string
	}{
		"no command":          {args: nil, want: "csdfirbmc: the checker answers next alone"},
		"a walk":              {args: []string{"/csdfrepl/d.json"}, want: "csdfirbmc: the checker answers next alone"},
		"a removed diagram":   {args: []string{"next", "/csdfrepl/d.json", "--initial"}, remove: true, want: "/csdfrepl/d.json"},
		"a question it lacks": {args: []string{"next", "/csdfrepl/d.json"}, want: "give --initial"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			h := NewHost(inprocess.Atoms{}, inprocess.Module{})
			h.WriteFile("/csdfrepl/d.json", hostDiagram(t))
			if tc.remove {
				h.Remove("/csdfrepl/d.json")
			}

			// Execute
			r := h.Run(tc.args)

			// Assert
			if r.Code != 2 || !strings.Contains(r.Stderr, tc.want) {
				t.Errorf("Run() = %+v, want 2 and %q", r, tc.want)
			}
		})
	}
}
