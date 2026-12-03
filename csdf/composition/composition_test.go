package composition

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestExpandNamesTheLanguageARecordingTreeFailedIn(t *testing.T) {
	tests := map[string]struct {
		source string
		want   *core.Language
	}{
		"a tree recording a language": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : csdfbuiltin.Exists(\"Count\", $k, csdfbuiltin.Eq($n', $k))\n@enduml\n",
			want:   &core.Language{Name: "go", Version: "1"},
		},
		"a tree recording none": {
			source: "@startuml\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : @eq(n', k)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tree, err := csdf.Parse("t.puml", tt.source)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, err = Expand(rendering.ComposingWithoutGlue, tree, nil)

			// Assert
			if err == nil {
				t.Fatal("want an error")
			}
			var expand *ExpandError
			switch {
			case tt.want == nil && errors.As(err, &expand):
				t.Errorf("want no ExpandError, got one recording %v", expand.Recorded)
			case tt.want != nil && !errors.As(err, &expand):
				t.Errorf("want an ExpandError, got %v", err)
			case tt.want != nil && expand.Recorded != *tt.want:
				t.Errorf("want %v, got %v", *tt.want, expand.Recorded)
			}
		})
	}
}
