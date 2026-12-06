package pumllayoutsynccmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutsync"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

const source = "@startuml\n[*] --> a\na --> b : go\n@enduml\n"

func run(t *testing.T, args []string, stdin string) (int, string, string) {
	t.Helper()
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	status := cmdFunc(args, spy.New())
	return status, spy.Stdout.String(), spy.Stderr.String()
}

// drawing is the drawing of drawn, carrying src as its source, as JSON.
func drawing(t *testing.T, drawn, src string) string {
	t.Helper()
	d, err := state.Parse("", []byte(drawn), nil)
	if err != nil {
		t.Fatal(err)
	}
	doc := layout.Layout(d, layout.Options{})
	doc.Source = &layout.Source{Text: src}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

const header = "file\tstart_line\tend_line\trule\tseverity\tmessage\n"

func TestNewMainFuncFindsNothingInADrawingOfItsSource(t *testing.T) {
	status, out, stderr := run(t, nil, drawing(t, source, source))
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	if out != header {
		t.Errorf("want the header alone, got %q", out)
	}
}

func TestNewMainFuncTellsEachMismatchAsAnError(t *testing.T) {
	edited := "@startuml\n[*] --> a\na --> b : went\nb --> c\n@enduml\n"
	status, out, _ := run(t, nil, drawing(t, source, edited))
	if status != 1 {
		t.Errorf("want 1, got %d", status)
	}
	var got []string
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		got = append(got, strings.Join(cols[1:5], " "))
	}
	want := []string{
		"4 4 state-not-drawn ERROR",
		"4 4 edge-not-drawn ERROR",
		"3 3 edge-label-outdated ERROR",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("findings mismatch (-want +got):\n%s", diff)
	}
}

func TestNewMainFuncTellsWhatTheSourceLacksAtTheLineTheDrawingSays(t *testing.T) {
	status, out, _ := run(t, nil, drawing(t, source, "@startuml\n[*] --> a\n@enduml\n"))
	if status != 1 {
		t.Errorf("want 1, got %d", status)
	}
	for _, rule := range []string{"\t3\t3\tstate-not-in-source\tERROR\t", "\t3\t3\tedge-not-in-source\tERROR\t"} {
		if !strings.Contains(out, rule) {
			t.Errorf("want %q in\n%s", rule, out)
		}
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	noSource := strings.Replace(drawing(t, source, source), `,"source":`, `,"x":`, 1)
	tests := map[string]struct{ stdin, want string }{
		"no JSON":                      {stdin: "@startuml\n@enduml\n", want: "JSON"},
		"another version":              {stdin: `{"kind": "puml-layout", "version": 1}`, want: "reads version 2"},
		"a drawing without its source": {stdin: noSource, want: "lay it out again with pumllayout"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, _, stderr := run(t, nil, tt.stdin)

			if status != 2 || !strings.Contains(stderr, tt.want) {
				t.Errorf("want 2 telling %q, got %d %q", tt.want, status, stderr)
			}
		})
	}
}

func TestNewMainFuncRewritesTheDrawingToAgreeWithItsSource(t *testing.T) {
	edited := "@startuml\n[*] --> a\na --> b : went\nb --> c\n@enduml\n"
	status, out, stderr := run(t, []string{"-rewrite"}, drawing(t, source, edited))
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	status, lint, _ := run(t, nil, out)
	if status != 0 || lint != header {
		t.Errorf("the drawing rewritten does not agree with its source: %d %q", status, lint)
	}
	status, again, _ := run(t, []string{"-rewrite"}, out)
	if status != 0 || again != out {
		t.Errorf("rewriting again changed the drawing: %d\n%s\n%s", status, out, again)
	}
}

func TestNewMainFuncWarnsOfTheLinesOfTheSourceNotDrawnAsPumllayoutDoes(t *testing.T) {
	withSkin := strings.Replace(source, "@startuml\n", "@startuml\nskinparam backgroundColor red\n", 1)
	for _, args := range [][]string{nil, {"-rewrite"}} {
		_, _, stderr := run(t, args, drawing(t, withSkin, withSkin))

		if !strings.Contains(stderr, "Warning: line 2: not drawn: skinparam backgroundColor red") {
			t.Errorf("%v: want the warning pumllayout writes, got %q", args, stderr)
		}
	}
}

func TestNewMainFuncListsEveryRuleOfTheCatalog(t *testing.T) {
	tests := map[string]struct {
		args   []string
		indent string
		output func(stdout, stderr string) string
	}{
		"-list-rules, reading no input": {args: []string{"-list-rules"}, output: func(stdout, _ string) string { return stdout }},
		"the usage":                     {args: []string{"-h"}, indent: "  ", output: func(_, stderr string) string { return stderr }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, stdout, stderr := run(t, tt.args, "")

			if status != 0 {
				t.Errorf("want 0, got %d: %s", status, stderr)
			}
			for _, rule := range layoutsync.Catalog() {
				want := "\n" + tt.indent + rule.ID + ": " + rule.Description + "\n"
				if got := "\n" + tt.output(stdout, stderr); !strings.Contains(got, want) {
					t.Errorf("want %q, got %q", want, got)
				}
			}
		})
	}
}
