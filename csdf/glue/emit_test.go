package glue_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/google/go-cmp/cmp"
)

// fakeEmitGlue is a glue whose hello lists provides and that answers every
// request after it with answer.
func fakeEmitGlue(provides, answer string) *exec.Cmd {
	hello := `{"language": "fake", "protocol": 3, "provides": [` + provides + `]}`
	return exec.Command("sh", "-c", `read line; echo '`+hello+`'; while read line; do printf '%s\n' '`+answer+`'; done`)
}

func TestEmitAsksTheGlueForTheFilesOfTheModel(t *testing.T) {
	tests := map[string]struct {
		provides, answer string
		want             map[string][]byte
		wantErr          string
	}{
		"the files": {provides: `"emit"`, answer: `{"files": {"go.mod": "module m\n", "a/b.go": "package a\n"}}`,
			want: map[string][]byte{"go.mod": []byte("module m\n"), "a/b.go": []byte("package a\n")}},
		"an error":                  {provides: `"emit"`, answer: `{"error": "no DEFS"}`, wantErr: "no DEFS"},
		"a glue not providing emit": {provides: `"evaluation"`, answer: `{"files": {}}`, wantErr: "the fake glue does not provide emit"},
		"an answer of no files":     {provides: `"emit"`, answer: `{}`, wantErr: "no files"},
		"a path outside":            {provides: `"emit"`, answer: `{"files": {"../x.go": ""}}`, wantErr: "not a slash-separated path inside"},
		"an absolute path":          {provides: `"emit"`, answer: `{"files": {"/x.go": ""}}`, wantErr: "not a slash-separated path inside"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := glue.Start(fakeEmitGlue(tc.provides, tc.answer))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Emit([]byte(`{"states": []}`), []byte(`{"csdf-checks": 1, "types": {}}`))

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
				t.Errorf("files (-want +got):\n%s", diff)
			}
		})
	}
}

func TestEmitSaysAGlueEndedWithoutAnswering(t *testing.T) {
	// Setup
	hello := `{"language": "fake", "protocol": 3, "provides": ["emit"]}`
	c, err := glue.Start(exec.Command("sh", "-c", `read line; echo '`+hello+`'; read line`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Emit([]byte(`{}`), []byte(`{}`))

	// Verify
	if err == nil || !strings.Contains(err.Error(), "glue.Client.Emit") {
		t.Errorf("err = %v, want one of Emit", err)
	}
}
