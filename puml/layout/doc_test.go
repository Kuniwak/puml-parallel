package layout

import (
	"strings"
	"testing"
)

func TestReadDocReadsADocOfThisKindAndVersion(t *testing.T) {
	// Setup
	raw := []byte(`{"kind": "puml-layout", "version": 1, "width": 10, "groups": []}`)

	// Execute
	doc, err := ReadDoc(raw)

	// Assert
	if err != nil || doc.Kind != DocKind || doc.Version != DocVersion || doc.Width != 10 {
		t.Errorf("ReadDoc = %+v, %v; want the doc of width 10", doc, err)
	}
}

func TestReadDocRefuses(t *testing.T) {
	tests := map[string]struct {
		raw  string
		want string
	}{
		"no JSON":           {raw: "@startuml\n@enduml\n", want: "JSON"},
		"another kind":      {raw: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `"puml-layout"`},
		"a version to come": {raw: `{"kind": "puml-layout", "version": 2}`, want: "version 2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := ReadDoc([]byte(tt.raw))

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want one telling %q", err, tt.want)
			}
		})
	}
}

func TestReadDocNamesNoTool(t *testing.T) {
	// Execute
	_, err := ReadDoc([]byte(`{"kind": "puml-layout", "version": 2}`))

	// Assert
	if want := "the input is of version 2, and this package reads version 1"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
