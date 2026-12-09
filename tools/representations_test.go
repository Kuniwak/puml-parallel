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
	"github.com/Kuniwak/puml-parallel/v14/tools/csdffailurechk/csdffailurechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfhide/csdfhidecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfimpl/csdfimplcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflivelockfree/csdflivelockfreecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfparallel/csdfparallelcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfpromote/csdfpromotecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrefinement/csdfrefinementcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfrepl/csdfreplcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfreplweb/csdfreplwebcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfslice/csdfslicecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfsort/csdfsortcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracechk/csdftracechkcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftracesamp/csdftracesampcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftranstable/csdftranstablecmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/pumllayout/pumllayoutcmd"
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
	tests := map[string]struct {
		command cli.CommandFunc
		args    func(diagram, trace, tree, out string) []string
	}{
		"csdfcompplantuml": {tools.NewCommandFunc(csdfcompplantumlcmd.NewParseOptionsFunc(), csdfcompplantumlcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-evaluator-go", tree} }},
		"csdfdecorate":     {tools.NewCommandFunc(csdfdecoratecmd.NewParseOptionsFunc(), csdfdecoratecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdfevents":       {tools.NewCommandFunc(csdfeventscmd.NewParseOptionsFunc(), csdfeventscmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdffailurechk":   {tools.NewCommandFunc(csdffailurechkcmd.NewParseOptionsFunc(), csdffailurechkcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d, tr} }},
		"csdfhide":         {tools.NewCommandFunc(csdfhidecmd.NewParseOptionsFunc(), csdfhidecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-evaluator-go", "-channels", "e", d} }},
		"csdfimpl":         {tools.NewCommandFunc(csdfimplcmd.NewParseOptionsFunc(), csdfimplcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-lang", "go", d} }},
		"csdflivelockfree": {tools.NewCommandFunc(csdflivelockfreecmd.NewParseOptionsFunc(), csdflivelockfreecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdfparallel":     {tools.NewCommandFunc(csdfparallelcmd.NewParseOptionsFunc(), csdfparallelcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-evaluator-go", d, d} }},
		"csdfpromote":      {tools.NewCommandFunc(csdfpromotecmd.NewParseOptionsFunc(), csdfpromotecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-evaluator-go", d} }},
		"csdfrefinement":   {tools.NewCommandFunc(csdfrefinementcmd.NewParseOptionsFunc(), csdfrefinementcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-m", "t", d, d} }},
		"csdfrepl":         {tools.NewCommandFunc(csdfreplcmd.NewParseOptionsFunc(), csdfreplcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdfreplweb":      {tools.NewCommandFunc(csdfreplwebcmd.NewParseOptionsFunc(), csdfreplwebcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdfslice":        {tools.NewCommandFunc(csdfslicecmd.NewParseOptionsFunc(), csdfslicecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{"-states", "s", d} }},
		"csdfsort":         {tools.NewCommandFunc(csdfsortcmd.NewParseOptionsFunc(), csdfsortcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"csdftracechk":     {tools.NewCommandFunc(csdftracechkcmd.NewParseOptionsFunc(), csdftracechkcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d, tr} }},
		"csdftracesamp":    {tools.NewCommandFunc(csdftracesampcmd.NewParseOptionsFunc(), csdftracesampcmd.NewMainFunc(func() int64 { return 1 })), func(d, tr, tree, o string) []string { return []string{"-o", o, d} }},
		"csdftranstable":   {tools.NewCommandFunc(csdftranstablecmd.NewParseOptionsFunc(), csdftranstablecmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
		"pumllayout":       {tools.NewCommandFunc(pumllayoutcmd.NewParseOptionsFunc(), pumllayoutcmd.NewMainFunc()), func(d, tr, tree, o string) []string { return []string{d} }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			dir := t.TempDir()
			diagram, trace, tree := filepath.Join(dir, "A.puml"), filepath.Join(dir, "trace.tsv"), filepath.Join(dir, "tree.json")
			for path, content := range map[string]string{diagram: twoRepresentations, trace: "e\n", tree: `{"op": "REFER", "path": "A.puml"}`} {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			// Execute
			exit, spy := cli.RunSpied(t.Context(), tt.command, nil, "", tt.args(diagram, trace, tree, filepath.Join(dir, "out"))...)

			// Assert
			if exit == 0 || !strings.Contains(spy.Stderr.String(), "csdfswitch -representation") {
				t.Errorf("want a refusal naming csdfswitch -representation, got %d: %s", exit, spy.Stderr.String())
			}

			// Teardown: t.TempDir removes what Setup made.
		})
	}
}
