package csdfimplcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/tools"
)

func TestMainPrintsTheGoProgramOfTheDiagramInThePackageGiven(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "-package", "clock", "testdata/clock.puml"}, spy.New())

	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	out := spy.Stdout.String()
	for _, want := range []string{"package clock\n", "func StartClock() *Party {"} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in\n%s", want, out)
		}
	}
}

func TestMainRefusesALanguageItDoesNotGenerate(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "occam", "testdata/clock.puml"}, spy.New())

	if exitStatus == 0 {
		t.Fatalf("want a failure, got 0")
	}
	if !strings.Contains(spy.Stderr.String(), "occam") {
		t.Errorf("want the language named in %q", spy.Stderr.String())
	}
}
