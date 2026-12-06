package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfcompplantuml/csdfcompplantumlcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdecorate/csdfdecoratecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfevents/csdfeventscmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfimpl/csdfimplcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflayout/csdflayoutcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflivelockfree/csdflivelockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparallel/csdfparallelcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefinement/csdfrefinementcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrepl/csdfreplcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfslice/csdfslicecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfsort/csdfsortcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftranstable/csdftranstablecmd"
)

const twoRepresentations = `@startuml
' CSDF-REPRESENTATIONS a b
' CSDF-LANGUAGE a go 2
' CSDF-LANGUAGE b go 2
state "S" as s
[*] --> s
s --> s : e
@enduml
`

// A tool acting on one representation refuses a diagram declaring several,
// naming csdfswitch -representation, which prints one.
func TestToolsOfOneRepresentationRefuseADiagramDeclaringRepresentations(t *testing.T) {
	dir := t.TempDir()
	path, trace, tree := filepath.Join(dir, "A.puml"), filepath.Join(dir, "trace.tsv"), filepath.Join(dir, "tree.json")
	if err := os.WriteFile(path, []byte(twoRepresentations), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(trace, []byte("e\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tree, []byte(`{"op": "REFER", "path": "A.puml"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := map[string]struct {
		command func([]string, *cli.ProcInout) int
		args    []string
	}{
		"csdfcompplantuml": {tools.NewCommandFunc(csdfcompplantumlcmd.NewParseOptionsFunc(), csdfcompplantumlcmd.NewMainFunc()), []string{"-evaluator-go", tree}},
		"csdfdecorate":     {tools.NewCommandFunc(csdfdecoratecmd.NewParseOptionsFunc(), csdfdecoratecmd.NewMainFunc()), []string{path}},
		"csdfevents":       {tools.NewCommandFunc(csdfeventscmd.NewParseOptionsFunc(), csdfeventscmd.NewMainFunc()), []string{path}},
		"csdfhide":         {tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc()), []string{"-evaluator-go", "-channels", "e", path}},
		"csdfimpl":         {tools.NewCommandFunc(csdfimplcmd.NewParseOptionsFunc(), csdfimplcmd.NewMainFunc()), []string{"-lang", "go", path}},
		"csdflayout":       {tools.NewCommandFunc(csdflayoutcmd.NewParseOptionsFunc(), csdflayoutcmd.NewMainFunc()), []string{path}},
		"csdflivelockfree": {tools.NewCommandFunc(csdflivelockfreecmd.NewParseOptionsFunc(), csdflivelockfreecmd.NewMainFunc()), []string{path}},
		"csdfparallel":     {tools.NewCommandFunc(csdfparallelcmd.NewParseOptionsFunc(), csdfparallelcmd.NewMainFunc()), []string{"-evaluator-go", path, path}},
		"csdfpromote":      {tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), []string{"-evaluator-go", path}},
		"csdfrefinement":   {tools.NewCommandFunc(csdfrefinementcmd.NewParseOptionsFunc(), csdfrefinementcmd.NewMainFunc()), []string{"-m", "t", path, path}},
		"csdfrepl":         {tools.NewCommandFunc(csdfreplcmd.NewParseOptionsFunc(), csdfreplcmd.NewMainFunc()), []string{path}},
		"csdfreplweb":      {tools.NewCommandFunc(csdfreplwebcmd.NewParseOptionsFunc(), csdfreplwebcmd.NewMainFunc()), []string{path}},
		"csdfslice":        {tools.NewCommandFunc(csdfslicecmd.NewParseOptionsFunc(), csdfslicecmd.NewMainFunc()), []string{"-states", "s", path}},
		"csdfsort":         {tools.NewCommandFunc(csdfsortcmd.NewParseOptionsFunc(), csdfsortcmd.NewMainFunc()), []string{path}},
		"csdftracechk":     {tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc()), []string{path, trace}},
		"csdftranstable":   {tools.NewCommandFunc(csdftranstablecmd.NewParseOptionsFunc(), csdftranstablecmd.NewMainFunc()), []string{path}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader("")

			// Execute
			exit := tt.command(tt.args, spy.New())

			// Assert
			if exit == 0 || !strings.Contains(spy.Stderr.String(), "csdfswitch -representation") {
				t.Errorf("want a refusal naming csdfswitch -representation, got %d: %s", exit, spy.Stderr.String())
			}
		})
	}
}
