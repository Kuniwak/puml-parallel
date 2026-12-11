package glue_test

import (
	"encoding/json"
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

func TestChecksCodeSaysWhatTheFunctionsOfTheChecksDataRead(t *testing.T) {
	reads := func(names ...string) *[]string { return &names }
	tests := map[string]struct {
		answer  string
		want    glue.DataChecks
		wantErr string
	}{
		"the reads": {answer: `{"types": {}, "ghosts": [{"name": "g", "updates": {"e": ["a", "b"]}}], "invariants": [{"name": "i", "reads": null}], "environment": {}}`,
			want: glue.DataChecks{Types: json.RawMessage(`{}`), Ghosts: []glue.Ghost{{Name: "g", Updates: map[string]*[]string{"e": reads("a", "b")}}}, Invariants: []glue.Invariant{{Name: "i"}}}},
		"an error": {answer: `{"error": "no Missing"}`, wantErr: "no Missing"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := glue.Start(bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "provides": ["checks"]}`, tc.answer))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.ChecksCode([]byte(`{"csdf-checks": 2, "types": {}}`))

			// Verify
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("err = %v, want one saying %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("code (-want +got):\n%s", diff)
			}
		})
	}
}
