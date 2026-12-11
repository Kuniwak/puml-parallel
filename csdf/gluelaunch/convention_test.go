package gluelaunch_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

var goLanguage = &core.Language{Name: "go"}

const (
	answersGo    = `echo csdf-defs.go; exit 0`
	refusedNote  = "DEFS: none (csdfglue-go does not answer --convention; no file of the convention was included)"
	conventionGo = "csdf-defs.go"
)

func TestAskConvention(t *testing.T) {
	tests := map[string]struct {
		answer  string
		want    string
		wantErr func(error) bool
	}{
		"a name":             {answer: answersGo, want: "csdf-defs.go", wantErr: func(err error) bool { return err == nil }},
		"none":               {answer: `exit 0`, wantErr: func(err error) bool { return err == nil }},
		"refused, as Go":     {answer: `echo "flag provided but not defined: -convention" >&2; exit 2`, wantErr: func(err error) bool { return errors.Is(err, gluelaunch.ErrConventionRefused) }},
		"refused, as Python": {answer: `echo "error: unrecognized arguments: --convention" >&2; exit 2`, wantErr: func(err error) bool { return errors.Is(err, gluelaunch.ErrConventionRefused) }},
		"any other failure":  {answer: `echo broken >&2; exit 1`, wantErr: func(err error) bool { return err != nil && strings.Contains(err.Error(), "broken") }},
		"exit 2 for another": {answer: `echo broken >&2; exit 2`, wantErr: func(err error) bool { return err != nil && !errors.Is(err, gluelaunch.ErrConventionRefused) }},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := gluetest.ConventionGlue(t, t.TempDir(), "csdfglue-go", tc.answer, "")

			// Execute
			got, err := gluelaunch.AskConvention(path)

			// Assert
			if got != tc.want || !tc.wantErr(err) {
				t.Errorf("got %q, %v; want %q", got, err, tc.want)
			}

			// Teardown: t.TempDir removes what Setup made.
		})
	}
}

func TestWithConventionNamesTheFileOfTheConventionAsDEFS(t *testing.T) {
	tests := map[string]struct {
		given bool
	}{
		"a glue given as a command alone": {given: true},
		"the default glue, on the PATH":   {given: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			gluetest.InWorkDir(t, conventionGo)
			bin := t.TempDir()
			path := gluetest.ConventionGlue(t, bin, "csdfglue-go", answersGo, "")
			var given gluelaunch.GivenGlues
			if tc.given {
				given.Evaluators = protocol.Lines{"go": path}
			}
			env := func(k string) string { return map[string]string{"PATH": bin}[k] }

			// Execute
			got, note, err := gluelaunch.WithConvention(given, goLanguage, env)

			// Assert
			words, splitErr := protocol.SplitCommand(got.Evaluators["go"])
			if err != nil || splitErr != nil || len(words) != 2 || words[0] != path || words[1] != "./csdf-defs.go" {
				t.Errorf("evaluator %q (%v), err %v; want %s ./csdf-defs.go", got.Evaluators["go"], splitErr, err, path)
			}
			if want := "DEFS: ./csdf-defs.go (the file of csdfglue-go's convention)"; note != want {
				t.Errorf("note %q, want %q", note, want)
			}

			// Teardown: t.TempDir and t.Chdir undo what Setup made.
		})
	}
}

func TestWithConventionLeavesTheGlueGiven(t *testing.T) {
	tests := map[string]struct {
		files     []string
		answer    string
		args      string
		recorded  *core.Language
		wantAsked bool
		wantNote  string
	}{
		"no file of the convention":       {answer: answersGo, recorded: goLanguage, wantAsked: true},
		"a glue of no convention":         {files: []string{conventionGo}, answer: `exit 0`, recorded: goLanguage, wantAsked: true},
		"a command line with DEFS":        {files: []string{conventionGo}, answer: answersGo, args: " defs.go", recorded: goLanguage},
		"a glue refusing it":              {files: []string{conventionGo}, answer: `echo "flag provided but not defined: -convention" >&2; exit 2`, recorded: goLanguage, wantAsked: true, wantNote: refusedNote},
		"a diagram recording no language": {answer: `exit 0`, wantAsked: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			gluetest.InWorkDir(t, tc.files...)
			bin := t.TempDir()
			path := gluetest.ConventionGlue(t, bin, "csdfglue-go", tc.answer, "")
			given := gluelaunch.GivenGlues{Evaluators: protocol.Lines{"go": path + tc.args}}

			// Execute
			got, note, err := gluelaunch.WithConvention(given, tc.recorded, func(string) string { return "" })

			// Assert
			if err != nil || got.Evaluators["go"] != path+tc.args || note != tc.wantNote || gluetest.Asked(bin, "csdfglue-go") != tc.wantAsked {
				t.Errorf("evaluator %q, note %q, err %v, asked %v; want %q, %q, asked %v", got.Evaluators["go"], note, err, gluetest.Asked(bin, "csdfglue-go"), path+tc.args, tc.wantNote, tc.wantAsked)
			}

			// Teardown: t.TempDir and t.Chdir undo what Setup made.
		})
	}
}

func TestWithConventionRefuses(t *testing.T) {
	tests := map[string]struct {
		arrange func(t *testing.T)
		answer  string
		args    string
		wantErr string
	}{
		"any other failure of --convention": {answer: `echo broken >&2; exit 1`, wantErr: "broken"},
		"a name not of a regular file": {answer: answersGo, wantErr: "not a regular file", arrange: func(t *testing.T) {
			if err := os.Mkdir(conventionGo, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		"a command line that does not read": {answer: answersGo, args: " 'unclosed", wantErr: "-evaluator go="},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			gluetest.InWorkDir(t)
			if tc.arrange != nil {
				tc.arrange(t)
			}
			path := gluetest.ConventionGlue(t, t.TempDir(), "csdfglue-go", tc.answer, "")
			given := gluelaunch.GivenGlues{Evaluators: protocol.Lines{"go": path + tc.args}}

			// Execute
			_, _, err := gluelaunch.WithConvention(given, goLanguage, func(string) string { return "" })

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("err %v, want one saying %q", err, tc.wantErr)
			}

			// Teardown: t.TempDir and t.Chdir undo what Setup made.
		})
	}
}

func TestLanguageOf(t *testing.T) {
	tests := map[string]struct {
		given    gluelaunch.GivenGlues
		recorded *core.Language
		want     string
		wantErr  bool
	}{
		"the language recorded":             {given: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "p"}}, recorded: goLanguage, want: "go"},
		"none recorded, one glue given":     {given: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "p"}}, want: "python"},
		"none recorded, -evaluator-module":  {given: gluelaunch.GivenGlues{EvaluatorModule: "m"}},
		"none recorded, no glue given":      {wantErr: true},
		"none recorded, more than one glue": {given: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"python": "p", "go": "g"}}, wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := tc.given.LanguageOf(tc.recorded)

			// Assert
			if got != tc.want || (err != nil) != tc.wantErr {
				t.Errorf("got %q, %v; want %q, an error %v", got, err, tc.want, tc.wantErr)
			}

			// Teardown: nothing to undo.
		})
	}
}
