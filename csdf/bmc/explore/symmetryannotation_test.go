package explore

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestSymmetryAnnotated(t *testing.T) {
	tests := map[string]struct {
		symmetric bool
		want      *core.Symmetry
		wantErr   string
	}{
		"what renaming a state reads annotated": {symmetric: true,
			want: &core.Symmetry{Groups: [][]string{{"m1", "m2"}}, Names: []string{"members", "会員ID"}, Fields: []string{}, Maps: []string{"members"}}},
		"a declaration refused": {wantErr: "--symmetry needs the checks module to declare SYMMETRIC"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
			if err != nil {
				t.Fatal(err)
			}
			d, err := core.ReadDiagram(bytes.NewReader(raw))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			out, err := SymmetryAnnotated(raw, d, memberChecks(tc.symmetric), &fakeSide{}, symmetric)

			// Assert
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("err = %v, want one saying %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := diagramOf(t, out).Symmetry()
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("symmetry (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSortedKeysOfNoKeyAreAnEmptyListNotNone(t *testing.T) {
	// Execute
	got := sortedKeys(map[string]bool{})

	// Assert
	if got == nil || len(got) != 0 {
		t.Errorf("sortedKeys = %#v, want an empty list, written [] not null", got)
	}
}
