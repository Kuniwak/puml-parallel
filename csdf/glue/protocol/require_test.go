package protocol_test

import (
	"testing"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// startFake starts a glue of the language fake providing proof and
// rendering.
func startFake(t *testing.T) *protocol.Client {
	t.Helper()
	c, err := protocol.Start(bmcgluetest.FakeThen(`{"language": "fake", "protocol": 3, "provides": ["proof", "rendering"]}`, "read line"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// said is the message of err, "" for none.
func said(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestRequireServicesRefusesAGlueLackingOne(t *testing.T) {
	tests := map[string]struct {
		services []string
		want     string
	}{
		"every service":     {services: []string{"proof", "rendering"}, want: ""},
		"a service lacking": {services: []string{"proof", "emit", "web"}, want: "the fake glue does not provide emit"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := startFake(t)

			// Execute
			err := c.RequireServices(tc.services...)

			// Verify
			if got := said(err); got != tc.want {
				t.Errorf("err = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRequireLanguageRefusesAGlueOfAnotherLanguage(t *testing.T) {
	tests := map[string]struct {
		language, want string
	}{
		"its language":     {language: "fake", want: ""},
		"another language": {language: "lean", want: "the glue reads fake, not lean"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := startFake(t)

			// Execute
			err := c.RequireLanguage(tc.language)

			// Verify
			if got := said(err); got != tc.want {
				t.Errorf("err = %q, want %q", got, tc.want)
			}
		})
	}
}
