package toolglue_test

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/google/go-cmp/cmp"
)

func TestWithLiftEndsTheToolWithExit2SayingWhereADiagramNoGlueReadsIsRefused(t *testing.T) {
	// Setup
	f, err := clause.Parse("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = toolglue.WithLift(gluelaunch.GivenGlues{}, cli.SpyProcInout().New(t.Context()), func(lift coreio.Lift) error {
		_, err := lift(f, core.RolePost, &core.Language{Name: "python", Version: "2"})
		return fmt.Errorf("line 28, the post: %w", err)
	})

	// Assert
	var exit *tools.ExitStatusError
	if !errors.As(err, &exit) || exit.Status != 2 {
		t.Fatalf("want exit 2, got %v", err)
	}
	if want := "line 28, the post: the diagram records the language python 2, whose markers only its glue reads: no glue given reports the language python, and csdfglue-python is not on the PATH: give -evaluator, or install csdfglue-python"; exit.Message != want {
		t.Errorf("exit message = %q, want %q, where the diagram refuses it and the options", exit.Message, want)
	}
}

func TestRequiringLanguageRefusesAClauseOfADiagramRecordingNoLanguage(t *testing.T) {
	tests := map[string]struct {
		clause   string
		recorded *core.Language
		want     error
	}{
		"a clause recording no language, refused":      {clause: "$n' is 0", want: toolglue.ErrNoLanguage},
		"no clause recording no language, read":        {clause: ""},
		"a clause recording a language, as lift reads": {clause: "$n' is 0", recorded: &core.Language{Name: "en", Version: "2"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tc.clause)
			if err != nil {
				t.Fatal(err)
			}
			lift := toolglue.RequiringLanguage(coreio.NoLift)

			// Execute
			_, err = lift(f, core.RolePost, tc.recorded)

			// Assert
			if !errors.Is(err, tc.want) || (tc.want == nil) != (err == nil) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
			var r *rendering.Error
			if tc.want != nil && !errors.As(err, &r) {
				t.Errorf("want a *rendering.Error, got %T", err)
			}
		})
	}
}

func TestWithLiftEndsTheToolWithExit2OnAClauseOfADiagramRecordingNoLanguage(t *testing.T) {
	// Setup
	f, err := clause.Parse("$n' is 0")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = toolglue.WithLift(gluelaunch.GivenGlues{}, cli.SpyProcInout().New(t.Context()), func(lift coreio.Lift) error {
		_, err := lift(f, core.RolePost, nil)
		return err
	})

	// Assert
	var exit *tools.ExitStatusError
	if !errors.As(err, &exit) || exit.Status != 2 {
		t.Fatalf("want exit 2, got %v", err)
	}
	if want := toolglue.ErrNoLanguage.Error(); exit.Message != want {
		t.Errorf("want %q, got %q", want, exit.Message)
	}
}

func TestDeclareLiftOptionsTakesAGlueOfEachLanguageByARepeatedEvaluator(t *testing.T) {
	// Setup
	flags := flag.NewFlagSet("t", flag.ContinueOnError)
	var glues gluelaunch.GivenGlues
	toolglue.DeclareLiftOptions(flags, &glues)

	// Execute
	err := flags.Parse([]string{"-evaluator", "python=csdfglue-python defs.py", "-evaluator", "lean=csdfglue-lean defs.lean"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(protocol.Lines{"python": "csdfglue-python defs.py", "lean": "csdfglue-lean defs.lean"}, glues.Evaluators); diff != "" {
		t.Error(diff)
	}
}

func TestDeclareLiftOptionsRefusesAGlueOfNoLanguageAndOneLanguageTwice(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"no language":        {args: []string{"-evaluator", "csdfglue-python"}, want: "LANG=CMD"},
		"no command":         {args: []string{"-evaluator", "python="}, want: "LANG=CMD"},
		"another grammar":    {args: []string{"-evaluator", "../py=csdfglue-python"}, want: "[a-z0-9][a-z0-9-]*"},
		"one language twice": {args: []string{"-evaluator", "python=a", "-evaluator", "python=b"}, want: "python is given twice"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			flags := flag.NewFlagSet("t", flag.ContinueOnError)
			flags.SetOutput(io.Discard)
			var glues gluelaunch.GivenGlues
			toolglue.DeclareLiftOptions(flags, &glues)

			// Execute
			err := flags.Parse(tt.args)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("want an error saying %q, got %v", tt.want, err)
			}
		})
	}
}

// ProseGlues.Given are the glues named for the prose version in a
// language: none without an entry, the command serving that language, or
// the module.
func TestProseGluesGiven(t *testing.T) {
	g := toolglue.ProseGlues{
		"ja": {Evaluator: "csdfglue-ja"},
		"en": {EvaluatorModule: "csdfbmc.nl_glue en"},
	}
	tests := map[string]struct {
		lang string
		want gluelaunch.GivenGlues
	}{
		"no entry":  {lang: "fr", want: gluelaunch.GivenGlues{}},
		"a command": {lang: "ja", want: gluelaunch.GivenGlues{Evaluators: protocol.Lines{"ja": "csdfglue-ja"}}},
		"a module":  {lang: "en", want: gluelaunch.GivenGlues{EvaluatorModule: "csdfbmc.nl_glue en"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := g.Given(tt.lang)

			// Assert
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}
