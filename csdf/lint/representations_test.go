package lint_test

import (
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/google/go-cmp/cmp"
)

// twoRepresentations is a diagram of the representations a and b whose
// CSDF-LINT-DISABLE at line 5 is of the edge at line 6.
const twoRepresentations = "@startuml\n' CSDF-REPRESENTATIONS a b\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-repeatable why\ns0 --> s0 : e ; x \\n ; y\n@enduml\n"

// bRefused is twoRepresentations whose edge of line 6 writes no clause in
// b, which csdfswitch refuses.
const bRefused = "@startuml\n' CSDF-REPRESENTATIONS a b\nstate \"s0\" as s0\n[*] --> s0\n' CSDF-LINT-DISABLE self-transition-repeatable why\ns0 --> s0 : e ; x\n@enduml\n"

// firing is a rule of the ID self-transition-repeatable reporting the edge
// at line 6 of the inputs named in.
type firing struct{ in map[string]bool }

func (firing) ID() string          { return lint.SelfTransitionRepeatableRule{}.ID() }
func (firing) Description() string { return "fires on the edge of line 6 of some inputs" }
func (r firing) Check(in *lint.Input) []lint.Finding {
	if !r.in[in.File] {
		return nil
	}
	return []lint.Finding{{Row: lintreport.Row{File: in.File, StartLine: 6, EndLine: 6, RuleID: lint.SelfTransitionRepeatableRule{}.ID(), Severity: lint.SeverityHint}, EdgeLine: 6}}
}

func TestReadFilesReadsEachRepresentationOfADiagram(t *testing.T) {
	tests := map[string]struct {
		source         string
		wantInputs     []string
		wantUnreadable []bool
	}{
		"a diagram declaring representations": {source: twoRepresentations, wantInputs: []string{"d.puml#a", "d.puml#b"}, wantUnreadable: []bool{false, false}},
		"a representation csdfswitch refuses": {source: "@startuml\n' CSDF-REPRESENTATIONS a b\nstate \"s0\" as s0\n[*] --> s0 : x\n@enduml\n", wantInputs: []string{"d.puml#a", "d.puml#b"}, wantUnreadable: []bool{false, true}},
		"a diagram declaring none":            {source: loopOnA, wantInputs: []string{"d.puml"}, wantUnreadable: []bool{false}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			files, err := lint.ReadFiles([]lint.Source{{File: "d.puml", Content: []byte(tc.source)}}, coreio.NoLift)

			// Assert
			if err != nil || len(files) != 1 || files[0].Name != "d.puml" {
				t.Fatalf("got %v, %v; want the one file d.puml", files, err)
			}
			var inputs []string
			var unreadable []bool
			for _, in := range files[0].Inputs {
				inputs = append(inputs, in.File)
				unreadable = append(unreadable, in.ParseErr != nil)
			}
			if !cmp.Equal(inputs, tc.wantInputs) || !cmp.Equal(unreadable, tc.wantUnreadable) {
				t.Errorf("got %v %v, want %v %v", inputs, unreadable, tc.wantInputs, tc.wantUnreadable)
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestRunFileReportsADisableUnusedOnlyWhenUnusedInEveryRepresentation(t *testing.T) {
	tests := map[string]struct {
		source  string
		firesIn map[string]bool
		want    []string
	}{
		"used in one representation":             {source: twoRepresentations, firesIn: map[string]bool{"d.puml#a": true}},
		"used in none":                           {source: twoRepresentations, firesIn: map[string]bool{}, want: []string{"d.puml 5 unused-lint-disable"}},
		"used in none, a representation refused": {source: bRefused, firesIn: map[string]bool{}, want: []string{"d.puml#b 6 syntax-error", "d.puml 5 unused-lint-disable"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			files, err := lint.ReadFiles([]lint.Source{{File: "d.puml", Content: []byte(tc.source)}}, coreio.NoLift)
			if err != nil {
				t.Fatal(err)
			}
			rulesOf := func(*lint.Input) ([]lint.Rule, error) {
				return []lint.Rule{lint.SyntaxErrorRule{}, firing{in: tc.firesIn}}, nil
			}

			// Execute
			findings, err := lint.RunFile(files[0], rulesOf)
			if err != nil {
				t.Fatal(err)
			}

			// Assert
			var got []string
			for _, f := range findings {
				got = append(got, fmt.Sprintf("%s %d %s", f.File, f.StartLine, f.RuleID))
			}
			if !cmp.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}

			// Teardown: nothing to undo.
		})
	}
}
