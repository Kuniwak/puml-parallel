// Package pipetest runs the tools as the stages of a shell pipeline, in
// process, for the tests that compare what pipelines print.
package pipetest

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/cli"
	"github.com/Kuniwak/puml-parallel/v13/tools"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfinclude/csdfincludecmd"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfparallel/csdfparallelcmd"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfparse/csdfparsecmd"
	"github.com/Kuniwak/puml-parallel/v13/tools/csdfpromote/csdfpromotecmd"
)

// The tools a pipeline runs.
var (
	Parse    = tools.NewCommandFunc(csdfparsecmd.NewParseOptionsFunc(), csdfparsecmd.NewMainFunc())
	Include  = tools.NewCommandFunc(csdfincludecmd.NewParseOptionsFunc(), csdfincludecmd.NewMainFunc())
	Promote  = tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc())
	Parallel = tools.NewCommandFunc(csdfparallelcmd.NewParseOptionsFunc(), csdfparallelcmd.NewMainFunc())
	Hide     = tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc())
)

// Pipe is what run prints with args and stdin, as a stage of a shell
// pipeline; a nonzero exit fails the test.
func Pipe(t testing.TB, run cli.CommandFunc, args []string, stdin string) string {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	if exit := run(args, spy.New()); exit != 0 {
		t.Fatalf("%v: want 0, got %d: %s", args, exit, spy.Stderr.String())
	}
	return spy.Stdout.String()
}

// ExpandedJSON is what csdfparse | csdfinclude | csdfpromote -format json
// print of the diagram at path, or of source when path is "-", csdfpromote
// given promoteArgs besides.
func ExpandedJSON(t testing.TB, path, source string, promoteArgs ...string) string {
	t.Helper()
	tree := Pipe(t, Parse, []string{path}, source)
	resolved := Pipe(t, Include, nil, tree)
	return Pipe(t, Promote, append([]string{"-format", "json"}, promoteArgs...), resolved)
}
