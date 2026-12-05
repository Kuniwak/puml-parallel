package csdfdecoratecmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/lifttest"
)

func TestNewMainFuncReadsTheKeptVariablesFromTheMarkersAndPrintsTheClausesAsWritten(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exit := cmdFunc([]string{lifttest.Written(t, lifttest.GoMarkers)}, spy.New())

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, spy.Stderr.String())
	}
	var stop string
	for _, line := range strings.Split(spy.Stdout.String(), "\n") {
		if strings.HasPrefix(line, "busy --> idle") {
			stop = line
		}
	}
	if !strings.Contains(stop, "Kept:") || strings.Contains(stop, "csdfbuiltin.Eq") {
		t.Errorf("want n kept, read from its marker, got %q", stop)
	}
	if !strings.Contains(spy.Stdout.String(), "csdfbuiltin.Ne(") {
		t.Errorf("want the guard as written, got\n%s", spy.Stdout.String())
	}
}

func TestNewMainFuncRefusesALanguageOtherThanGoWithoutItsGlue(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	// Execute
	exit := cmdFunc([]string{lifttest.Written(t, lifttest.PythonMarkers)}, spy.New())

	// Assert
	if exit != 2 || !strings.Contains(spy.Stderr.String(), "python 2") {
		t.Errorf("want 2 naming python 1, got %d: %s", exit, spy.Stderr.String())
	}
}
