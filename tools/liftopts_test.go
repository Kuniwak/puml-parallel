package tools_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

// lifted is f, a post, as the lift WithLift gives with no glue named reads
// it in a diagram recording recorded.
func lifted(t *testing.T, f clause.And, recorded *core.Language) (clause.And, error) {
	t.Helper()
	var got clause.And
	err := tools.WithLift(csdfbmc.GlueCommand{}, cli.SpyProcInout().New(), func(lift coreio.Lift) error {
		var err error
		got, err = lift(f, core.RolePost, recorded)
		return err
	})
	return got, err
}

func TestWithLiftReadsTheGoGluesMarkersInProcess(t *testing.T) {
	// Setup
	marker, err := clause.Parse("csdfbuiltin.Eq($n', csdfbuiltin.Int(0))")
	if err != nil {
		t.Fatal(err)
	}
	want, err := clause.ParseStep2("@eq(n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := lifted(t, marker, &core.Language{Name: "go", Version: "1"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestWithLiftReadsADiagramRecordingNoLanguageAsWritten(t *testing.T) {
	// Setup
	f, err := clause.Parse("$n' == 0")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := lifted(t, f, nil)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(f, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestWithLiftRefusesAnotherLanguageWithoutItsGlue(t *testing.T) {
	// Setup
	f, err := clause.Parse("csdfbuiltin.eq($n', 0)")
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = lifted(t, f, &core.Language{Name: "python", Version: "1"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "python 1") || !strings.Contains(err.Error(), "-evaluator-module") {
		t.Errorf("want an error naming python 1 and the options, got %v", err)
	}
}
