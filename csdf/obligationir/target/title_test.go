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
