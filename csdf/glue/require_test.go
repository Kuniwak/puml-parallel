package glue_test

import (
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

func TestRequireRefusesAGlueOfAnotherLanguageOrLackingAService(t *testing.T) {
	tests := map[string]struct {
		language string
		services []string
		want     string
	}{
		"the language and the services": {language: "fake", services: []string{"proof", "rendering"}, want: ""},
		"any language":                  {language: "", services: []string{"proof"}, want: ""},
		"a service lacking":             {language: "fake", services: []string{"proof", "emit"}, want: "the fake glue does not provide emit"},
		"another language":              {language: "lean", services: []string{"proof"}, want: "the glue reads fake, not lean"},
		"both, the service said first":  {language: "lean", services: []string{"emit"}, want: "the fake glue does not provide emit"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			hello := `{"language": "fake", "protocol": 3, "provides": ["proof", "rendering"]}`
			c, err := glue.Start(exec.Command("sh", "-c", `read line; echo '`+hello+`'; read line`))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			err = c.Require(tc.language, tc.services...)

			// Verify
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.want {
				t.Errorf("err = %q, want %q", got, tc.want)
			}
		})
	}
}
