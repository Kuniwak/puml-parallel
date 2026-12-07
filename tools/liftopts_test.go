package tools_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func TestWithLiftEndsTheToolWithExit2SayingWhereADiagramNoGlueReadsIsRefused(t *testing.T) {
	// Setup
	f, err := clause.Parse("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = tools.WithLift(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
		_, err := lift(f, core.RolePost, &core.Language{Name: "python", Version: "2"})
		return fmt.Errorf("line 28, the post: %w", err)
	})

	// Assert
	var exit *tools.ExitStatusError
	if !errors.As(err, &exit) || exit.Status != 2 {
		t.Fatalf("want exit 2, got %v", err)
	}
	if want := "line 28, the post: the diagram records the language python 2, whose markers only its glue reads: give -evaluator or -evaluator-module"; exit.Message != want {
		t.Errorf("exit message = %q, want %q, where the diagram refuses it and the options", exit.Message, want)
	}
}
