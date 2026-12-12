package protocol_test

import (
	"os/exec"
	"strings"
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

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
			c, err := protocol.Start(bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "provides": [`+tc.provides+`]}`, tc.answer))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Emit([]byte(`{"states": []}`), []byte(`{"csdf-checks": 2, "types": {}}`), "")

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
	c, err := protocol.Start(bmcgluetest.FakeThen(`{"language": "fake", "protocol": 3, "provides": ["emit"]}`, "read line"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Emit([]byte(`{}`), []byte(`{}`), "")

	// Verify
	if err == nil || !strings.Contains(err.Error(), "protocol.Client.Emit") {
		t.Errorf("err = %v, want one of Emit", err)
	}
}

func TestObligationAsksAProofGlueForTheFilesOfTheTheorem(t *testing.T) {
	tests := map[string]struct {
		provides, answer string
		want             map[string][]byte
		wantErr          string
	}{
		"the files":                  {provides: `"proof"`, answer: `{"files": {"ROOT": "session\n"}}`, want: map[string][]byte{"ROOT": []byte("session\n")}},
		"an error":                   {provides: `"proof"`, answer: `{"error": "no invariant"}`, wantErr: "no invariant"},
		"a glue not providing proof": {provides: `"emit"`, answer: `{"files": {}}`, wantErr: "the fake glue does not provide proof"},
		"a path outside":             {provides: `"proof"`, answer: `{"files": {"../ROOT": ""}}`, wantErr: "not a slash-separated path inside"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.Fake(`{"language": "fake", "protocol": 3, "provides": [`+tc.provides+`]}`, tc.answer))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Obligation(protocol.ObligationRequest{Kind: "deadlock-free", Diagrams: [][]byte{[]byte(`{"states": []}`)}, Checks: []byte(`{"csdf-checks": 2, "types": {}}`)})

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

// echoing is a fake glue providing provides that answers a request holding
// want with a file, any other with an error.
func echoing(provides, want string) *exec.Cmd {
	return bmcgluetest.FakeThen(`{"language": "fake", "protocol": 3, "provides": [`+provides+`]}`,
		`while read line; do case "$line" in *"$2"*) printf '%s\n' '{"files": {"ok": ""}}';; *) printf '%s\n' '{"error": "not sent"}';; esac; done`, want)
}

func TestEmitSendsTheTheoryItIsGivenAndNoneForNone(t *testing.T) {
	tests := map[string]struct {
		theory, want string
	}{
		"a theory": {"Csdf_Spec", `"theory":"Csdf_Spec"`},
		"none":     {"", `"op":"emit"}`},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(echoing(`"emit"`, tc.want))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			_, err = c.Emit([]byte(`{}`), []byte(`{}`), tc.theory)

			// Verify
			if err != nil {
				t.Errorf("the request lacks %s: %v", tc.want, err)
			}
		})
	}
}

func TestObligationSendsTheModeItIsGiven(t *testing.T) {
	// Setup
	c, err := protocol.Start(echoing(`"proof"`, `"mode":"stable-failure"`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Obligation(protocol.ObligationRequest{Kind: "refinement", Mode: "stable-failure", Diagrams: [][]byte{[]byte(`{}`), []byte(`{}`)}, Checks: []byte(`{}`)})

	// Verify
	if err != nil {
		t.Errorf("the request lacks the mode: %v", err)
	}
}
