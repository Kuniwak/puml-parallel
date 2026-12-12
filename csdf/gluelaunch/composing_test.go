package gluelaunch_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
)

// pythonGlue is the command line of the reference glue of Python, run
// from the sources of this package.
func pythonGlue(t *testing.T) string {
	t.Helper()
	return protocol.ShellWords(append([]string{pythontest.Require(t)}, csdfbmc.ModuleArgs("../..", "csdfbmc.python_glue")...))
}

func TestComposingWritesTheLanguageTheOperandsRecordThroughItsGlue(t *testing.T) {
	tests := map[string]struct {
		evaluators map[string]string
		recorded   *core.Language
		want       string
		wantErr    string
	}{
		"the language recorded, its glue given":        {evaluators: map[string]string{"python": pythonGlue(t)}, recorded: &core.Language{Name: "python", Version: "2"}, want: "python"},
		"no language recorded, the one glue given":     {evaluators: map[string]string{"python": pythonGlue(t)}, recorded: nil, want: "python"},
		"no language recorded, two glues given":        {evaluators: map[string]string{"python": pythonGlue(t), "ja": pythonGlue(t)}, recorded: nil, wantErr: "records no language"},
		"a language no glue is given for, its default": {evaluators: map[string]string{"python": pythonGlue(t)}, recorded: &core.Language{Name: "ja", Version: "2"}, wantErr: "csdfglue-ja"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			composing, closeGlue, err := gluelaunch.Composing(gluelaunch.GivenGlues{Evaluators: tt.evaluators}, noEnv, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer closeGlue()

			// Execute
			l, err := composing.Language([]*core.Diagram{{Language: tt.recorded}})

			// Assert
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("want an error saying %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if l.Name != tt.want {
				t.Errorf("want %s written, got %s", tt.want, l.Name)
			}
		})
	}
}

func TestComposingRefusesAClauseOfADiagramRecordingNoLanguage(t *testing.T) {
	tests := map[string]struct {
		source string
		want   error
	}{
		"a clause, refused":        {source: "$n' == 0", want: rendering.ErrNoLanguage},
		"no clause, read as it is": {source: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tt.source)
			if err != nil {
				t.Fatal(err)
			}
			composing, closeGlue, err := gluelaunch.Composing(gluelaunch.GivenGlues{}, noEnv, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer closeGlue()

			// Execute
			_, err = composing.Lift(f, core.RolePost, nil)

			// Assert
			if !errors.Is(err, tt.want) || (tt.want == nil) != (err == nil) {
				t.Errorf("want %v, got %v", tt.want, err)
			}
		})
	}
}
