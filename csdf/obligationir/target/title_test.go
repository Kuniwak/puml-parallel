package target_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir/target"
)

func TestTitleIsTheProversNameAsProseWritesIt(t *testing.T) {
	tests := map[string]struct {
		name    target.Name
		want    string
		wantErr bool
	}{
		"isabelle": {target.NameIsabelle, "Isabelle", false},
		"lean":     {target.NameLean, "Lean", false},
		"ir-json":  {target.NameIRJSON, "", true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := target.Title(tt.name)

			// Assert
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("got %q, %v; want %q (error %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestDefsNameOfSaysWhatADefsOfTheProverIs(t *testing.T) {
	tests := map[string]struct {
		name              target.Name
		wantExt, wantNoun string
		wantBase          string
		wantErr           bool
	}{
		"isabelle": {name: target.NameIsabelle, wantExt: ".thy", wantNoun: "theory", wantBase: "Csdf_Value"},
		"lean":     {name: target.NameLean, wantExt: ".lean", wantNoun: "module", wantBase: "CsdfValue"},
		"ir-json":  {name: target.NameIRJSON, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := target.DefsNameOf(tt.name)

			// Assert
			if (err != nil) != tt.wantErr || got.Ext != tt.wantExt || got.Noun != tt.wantNoun || got.Base != tt.wantBase {
				t.Errorf("got %+v, %v; want %s %s %s (error %v)", got, err, tt.wantExt, tt.wantNoun, tt.wantBase, tt.wantErr)
			}
		})
	}
}
