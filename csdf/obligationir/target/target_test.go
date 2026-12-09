package target

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
)

func mustBuildIR(t *testing.T) obligationir.LivelockFree {
	t.Helper()
	d, err := step2test.Read("test.puml", strings.NewReader(`@startuml
state "a" as a
a : n ; n
[*] --> a : $n' = 10
a --> a : tau ; $n > 0 ; $n' = $n - 1
' CSDF-POST-MODE predicate
@enduml
`))

	if err != nil {
		t.Fatalf("step2test.Read() error = %v", err)
	}
	ir, err := obligationir.BuildLivelockFree(d)
	if err != nil {
		t.Fatalf("BuildLivelockFree() error = %v", err)
	}
	return ir
}

func TestValidate(t *testing.T) {
	for _, name := range []Name{NameIRJSON, NameIsabelle, NameLean} {
		if err := Validate(name); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", name, err)
		}
	}
	if err := Validate("bogus"); err == nil {
		t.Error("Validate(\"bogus\") = nil, want error")
	}
}

func TestCompileRoutesToBackend(t *testing.T) {
	ir := mustBuildIR(t)

	testCases := map[Name]struct{ path, marker string }{
		NameIsabelle: {"Livelock_Obligation.thy", "theorem livelock_free: \"wf_on {s. reachable s} {(s', s). tau_step s s'}\""},
		NameLean:     {"Livelock_Obligation.lean", "WellFounded (fun s' s => Reachable s ∧ tauStep s s') := by"},
	}
	for name, tc := range testCases {
		var files Files
		out := Out{Stdout: io.Discard, Write: func(f Files) error { files = f; return nil }}
		if err := Compile(out, ir, name, NoDefinitions); err != nil {
			t.Fatalf("Compile(%q) error = %v", name, err)
		}
		if !strings.Contains(string(files[tc.path]), tc.marker) {
			t.Errorf("Compile(%q) %s missing %q\n%s", name, tc.path, tc.marker, files[tc.path])
		}
	}

	// ir-json emits decodable obligation IR JSON.
	var buf bytes.Buffer
	if err := Compile(Out{Stdout: &buf}, ir, NameIRJSON, NoDefinitions); err != nil {
		t.Fatalf("Compile(%q) error = %v", NameIRJSON, err)
	}
	var got obligationir.LivelockFree
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Errorf("Compile(%q) output is not ObligationIR JSON: %v", NameIRJSON, err)
	}

	// An unknown target is an error rather than a silent fallback to ir-json:
	// a caller that misspells a target must not get output it did not ask for.
	if err := Compile(Out{Stdout: io.Discard}, ir, "anything-else", NoDefinitions); err == nil {
		t.Error("Compile(\"anything-else\") error = nil, want an error")
	}
}
