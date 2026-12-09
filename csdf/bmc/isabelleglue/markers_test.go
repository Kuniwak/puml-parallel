package isabelleglue_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue/isabellegluetest"
)

// readConstructsML reads the table TABLE with Csdf_Markers.read_constructs
// and writes what it does: accepted, or refused and why.
const readConstructsML = `List.app (fn file => use (OS.Path.concat (the (OS.Process.getEnv "CSDF_GLUE_HOME"), file)))
  ["Json.ML", "Markers.ML"];
val table = File.read (Path.explode (OS.Path.concat (the (OS.Process.getEnv "CSDF_GLUE_HOME"), "table.json")));
val _ = (Csdf_Markers.read_constructs (Csdf_Json.loads table); writeln "accepted")
  handle Csdf_Markers.Refused m => writeln ("refused: " ^ m);
`

func TestReadConstructsRefusesAnOptionalRowWithoutAnOmittedTemplateInALanguage(t *testing.T) {
	isabelle := isabellegluetest.Require(t)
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
			home := t.TempDir()
			if err := isabelleglue.Unpack(home); err != nil {
				t.Fatal(err)
			}
			for file, text := range map[string]string{"table.json": tt.table, "Test.ML": readConstructsML} {
				if err := os.WriteFile(filepath.Join(home, file), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			release, err := isabelleglue.Identify(isabelle, os.Environ())
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(isabelle, release.Tool, "-l", "HOL", "-f", filepath.Join(home, "Test.ML"))
			cmd.Env = append(os.Environ(), "CSDF_GLUE_HOME="+home)

			// Execute
			out, err := cmd.CombinedOutput()

			// Assert
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			if !strings.Contains(string(out), tt.want) {
				t.Errorf("got %s; want %q", out, tt.want)
			}
		})
	}
}
