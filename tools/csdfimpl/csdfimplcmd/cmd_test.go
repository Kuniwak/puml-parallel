package csdfimplcmd

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
)

// shared is the directory of the diagrams the tests of the Go generator
// read too, in that package's testdata; examples is that of the programs
// the README shows.
const (
	shared   = "../../../csdf/impl/golang/testdata/"
	examples = "../../../examples/csdfimpl/"
)

func TestMainPrintsTheProgram(t *testing.T) {
	cases := map[string]struct {
		args   []string
		goGlue bool
		want   []string
	}{
		"of the diagram in the package given": {
			args: []string{"-lang", "go", "-package", "clock", shared + "clock.puml"},
			want: []string{"package clock\n", "func StartClock() *Party {"},
		},
		"taking the atoms of the formal twin in the language of the program": {
			args: []string{"-lang", "go", "-formal", "go=" + shared + "counter_go.puml", shared + "counter.puml"},
			want: []string{"return count < 2"},
		},
		"of a composition tree -tree gives, named after its file": {
			args: []string{"-lang", "go", "-tree", "-formal", "go=" + shared + "clocks_go.json", shared + "clocks.json"},
			want: []string{"func StartClocks() *Party {", "go runClock(p0)", "go runCounter(p1)", "return count < 2"},
		},
		"with a main playing the environment on the console, -output its outputs": {
			args:   []string{"-lang", "go", "-tree", "-main", "-output", "out", "-formal", "go=" + examples + "sort/sort.json", examples + "sort/sort.json"},
			goGlue: true,
			want:   []string{"func main() {", "RunConsole(StartSort(), os.Stdin, os.Stdout, os.Stderr", "Decoder[Nat]()", `[]string{"out"}`},
		},
		"of a promoted diagram named after its file": {
			args:   []string{"-lang", "go", shared + "library.puml"},
			goGlue: true,
			want:   []string{"func StartLibrary() *Party {", "type Member = map[string]any"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = gluetest.EnvIfGoGlue(c.goGlue, goGlueEnv)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Fatalf("want 0, got %d: %s", exitStatus, spy.Stderr.String())
			}
			for _, want := range c.want {
				if !strings.Contains(spy.Stdout.String(), want) {
					t.Errorf("want %q in\n%s", want, spy.Stdout.String())
				}
			}
		})
	}
}

func TestMainRefuses(t *testing.T) {
	cases := map[string]struct {
		args   []string
		goGlue bool
		want   string
	}{
		"a language it does not generate": {
			args: []string{"-lang", "occam", shared + "clock.puml"},
			want: "occam",
		},
		"two formal twins in one language": {
			args: []string{"-lang", "go", "-formal", "go=" + shared + "counter_go.puml", "-formal", "go=" + shared + "counter.puml", shared + "counter.puml"},
			want: shared + "counter_go.puml is already the formal twin in go",
		},
		"a clause it translates no program of, saying its line": {
			args:   []string{"-lang", "go", "testdata/member.puml"},
			goGlue: true,
			want:   "testdata/member.puml:L6: the conjunct @in(id, members') is not translated yet",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = gluetest.EnvIfGoGlue(c.goGlue, goGlueEnv)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus == 0 {
				t.Fatalf("want a failure, got 0")
			}
			if !strings.Contains(spy.Stderr.String(), c.want) {
				t.Errorf("want %q in %q", c.want, spy.Stderr.String())
			}
		})
	}
}
