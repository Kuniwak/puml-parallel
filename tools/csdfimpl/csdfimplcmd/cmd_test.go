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

func TestMainTakesTheAtomsOfTheFormalTwinInTheLanguageOfTheProgram(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "-formal", "go=testdata/counter_go.puml", "testdata/counter.puml"}, spy.New())

	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	if want := "return count < 2"; !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("want %q in\n%s", want, spy.Stdout.String())
	}
}

func TestMainRefusesTwoFormalTwinsInOneLanguage(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "-formal", "go=testdata/counter_go.puml", "-formal", "go=testdata/counter.puml", "testdata/counter.puml"}, spy.New())

	if exitStatus == 0 {
		t.Fatalf("want a failure, got 0")
	}
	if want := "testdata/counter_go.puml is already the formal twin in go"; !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("want %q in %q", want, spy.Stderr.String())
	}
}

func TestMainSaysTheLineOfAClauseItTranslatesNoProgramOf(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "testdata/member.puml"}, spy.New())

	if exitStatus == 0 {
		t.Fatalf("want a failure, got 0")
	}
	if want := "line 5: the conjunct @in(id, members') is not translated yet"; !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("want %q in %q", want, spy.Stderr.String())
	}
}

func TestMainPrintsTheProgramOfACompositionTreeNamedAfterItsFile(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "-formal", "go=testdata/clocks_go.json", "testdata/clocks.json"}, spy.New())

	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	for _, want := range []string{"func StartClocks() *Party {", "go runClock(p0)", "go runCounter(p1)", "return count < 2"} {
		if !strings.Contains(spy.Stdout.String(), want) {
			t.Errorf("want %q in\n%s", want, spy.Stdout.String())
		}
	}
}

func TestMainPrintsTheProgramOfAPromotedDiagramNamedAfterItsFile(t *testing.T) {
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()

	exitStatus := cmdFunc([]string{"-lang", "go", "testdata/library.puml"}, spy.New())

	if exitStatus != 0 {
		t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
	}
	for _, want := range []string{"func StartLibrary() *Party {", "type Member = map[string]any"} {
		if !strings.Contains(spy.Stdout.String(), want) {
			t.Errorf("want %q in\n%s", want, spy.Stdout.String())
		}
	}
}
