package isabelleglue_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

// readConstructsML reads table.json with Csdf_Markers.read_constructs and
// writes what it does: accepted, or refused and why.
const readConstructsML = `val table = File.read (Path.explode (OS.Path.concat (the (OS.Process.getEnv "CSDF_GLUE_HOME"), "table.json")));
val _ = (Csdf_Markers.read_constructs (Csdf_Json.loads table); writeln "accepted")
  handle Csdf_Markers.Refused m => writeln ("refused: " ^ m);
`

func TestReadConstructsRefusesAnOptionalRowWithoutAnOmittedTemplateInALanguage(t *testing.T) {
	row := `{"name": "p", "shapes": ["term", "form"], "spellings": {"isabelle": "csdf_p"}, "templates": {"en": "x", "ja": "x"}`
	tests := map[string]struct {
		table string
		want  string
	}{
		"no optional shape":                    {"[" + row + "}]", "accepted"},
		"an omitted template in each language": {"[" + row + `, "optional": 1, "omitted_templates": {"en": "y", "ja": "y"}}]`, "accepted"},
		"a language without one": {"[" + row + `, "optional": 1, "omitted_templates": {"en": "y"}}]`,
			"refused: the construct p may leave out arguments but has no omitted template in ja"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			files := map[string]string{"table.json": tt.table}

			// Execute
			got := isabellegluetest.RunML(t, files, readConstructsML)

			// Assert
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %s; want %q", got, tt.want)
			}
		})
	}
}
