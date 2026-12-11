package gluelaunch_test

import (
	"errors"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

func TestStartDefaultGlueStartsCsdfglueLangOnThePath(t *testing.T) {
	tests := map[string]struct {
		// reports is the language the glue on the PATH reports, "" for no
		// glue there.
		reports      string
		wantClient   bool
		wantNotFound bool
		wantErr      bool
	}{
		"the glue of the language":          {reports: "ja", wantClient: true},
		"a glue reporting another language": {reports: "en", wantClient: true, wantErr: true},
		"no glue on the PATH":               {reports: "", wantNotFound: true, wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			if tt.reports != "" {
				gluetest.FakeGlue(t, dir, "csdfglue-ja", tt.reports)
			}
			env := func(name string) string { return map[string]string{"PATH": dir}[name] }

			// Execute
			c, err := gluelaunch.StartDefaultGlue("ja", env, io.Discard)
			if c != nil {
				defer c.Close()
			}

			// Assert
			if (c != nil) != tt.wantClient {
				t.Errorf("want a client %v, got %v", tt.wantClient, c)
			}
			if (err != nil) != tt.wantErr {
				t.Errorf("want an error %v, got %v", tt.wantErr, err)
			}
			var notFound *gluelaunch.GlueNotFoundError
			if errors.As(err, &notFound) != tt.wantNotFound {
				t.Errorf("want a *GlueNotFoundError %v, got %v", tt.wantNotFound, err)
			}
		})
	}
}
