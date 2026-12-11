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

func TestWithLiftRefusesAClauseOfADiagramRecordingNoLanguageWithExit2(t *testing.T) {
	tests := map[string]struct {
		clause   string
		wantExit bool
	}{
		"a clause, refused":        {clause: "$n' is 0", wantExit: true},
		"no clause, read as it is": {clause: ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			f, err := clause.Parse(tc.clause)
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
			if got := errors.As(err, &exit) && exit.Status == 2; got != tc.wantExit {
				t.Fatalf("want exit 2 %v, got %v", tc.wantExit, err)
			}
			if !tc.wantExit {
				return
			}
			if want := "the diagram holds a clause but records no language: record it by csdflint -rewrite -evaluator LANG=CMD, which writes the line ' CSDF-LANGUAGE NAME VERSION of the glue (docs/NO_BUILTIN_SYNTAX.md)"; exit.Message != want {
				t.Errorf("want %q, got %q", want, exit.Message)
			}
		})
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
