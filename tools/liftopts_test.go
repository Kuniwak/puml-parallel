package tools_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func TestWithLiftEndsTheToolWithExit2OnADiagramItsGlueCannotRead(t *testing.T) {
	// Setup
	f, err := clause.Parse("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = tools.WithLift(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
		_, err := lift(f, core.RolePost, &core.Language{Name: "python", Version: "2"})
		return err
	})

	// Assert
	var exit *tools.ExitStatusError
	if !errors.As(err, &exit) || exit.Status != 2 || !strings.Contains(exit.Message, "-evaluator-module") {
		t.Errorf("want exit 2 naming the options, got %v", err)
	}
}
