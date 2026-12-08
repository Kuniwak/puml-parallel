package pumllayoutsynccmd

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutsync"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

const source = "@startuml\n[*] --> a\na --> b : go\n' CSDF-POST-MODE predicate\n@enduml\n"

func run(t *testing.T, args []string, stdin string) (int, string, string) {
	t.Helper()
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	status := cmdFunc(args, spy.New())
	return status, spy.Stdout.String(), spy.Stderr.String()
}

// drawn is the drawing of drawn, carrying src as its source.
func drawn(t *testing.T, drawn, src string) layout.Doc {
	t.Helper()
	doc, _, err := layout.LayoutSource("", drawn, state.NoIncluder, layout.Options{})
	if err != nil {
		t.Fatal(err)
	}
	doc.Source.Text = src
	return doc
}

// asJSON is doc as pumllayout writes it.
func asJSON(t *testing.T, doc layout.Doc) string {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// drawing is the drawing of drawn, carrying src as its source, as JSON.
func drawing(t *testing.T, d, src string) string {
	t.Helper()
	return asJSON(t, drawn(t, d, src))
}

// findings are the rows of the table out, each told by its lines, rule and
// severity.
func findings(t *testing.T, out string) []string {
	t.Helper()
	rows, err := lintreport.ReadTSV(strings.NewReader(out))
	if err != nil {
		t.Fatalf("the output is no table of findings: %v\n%s", err, out)
	}
	var got []string
	for _, r := range rows {
		got = append(got, fmt.Sprintf("%d %d %s %s", r.StartLine, r.EndLine, r.RuleID, r.Severity))
	}
	return got
}

// noFinding is the table of no finding.
func noFinding(t *testing.T) string {
	t.Helper()
	var buf strings.Builder
	if err := lintreport.WriteTSV(&buf, nil); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestNewMainFuncTellsHowTheDrawingDiffersFromItsSource(t *testing.T) {
	tests := map[string]struct {
		src    string
		status int
		want   []string
	}{
		"nothing, the source drawn": {src: source, status: 0},
		"each mismatch as an error, at its line in the source": {
			src:    "@startuml\n[*] --> a\na --> b : went\nb --> c\n' CSDF-POST-MODE predicate\n@enduml\n",
			status: 1,
			want:   []string{"4 4 state-not-drawn ERROR", "4 4 edge-not-drawn ERROR", "3 3 edge-label-outdated ERROR"},
		},
		"what the source lacks at the line the drawing says": {
			src:    "@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			status: 1,
			want:   []string{"3 3 state-not-in-source ERROR", "3 3 edge-not-in-source ERROR"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			stdin := drawing(t, source, tt.src)

			// Execute
			status, out, stderr := run(t, nil, stdin)

			// Assert
			if status != tt.status {
				t.Errorf("want %d, got %d: %s", tt.status, status, stderr)
			}
			if diff := cmp.Diff(tt.want, findings(t, out)); diff != "" {
				t.Errorf("findings mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	// Setup
	noSource := drawn(t, source, source)
	noSource.Source = nil
	astray := drawn(t, source, source)
	astray.Groups[slices.IndexFunc(astray.Groups, func(g layout.Group) bool { return g.Class == svgclass.Link })].To = "ent0099"
	broken := drawn(t, source, edited)
	link := &broken.Groups[slices.IndexFunc(broken.Groups, func(g layout.Group) bool { return g.Class == svgclass.Link && g.Label != nil })]
	link.Shapes[slices.IndexFunc(link.Shapes, func(s layout.Shape) bool { return s.Kind == "path" })].D = []layout.Seg{{Op: "M", Pts: []layout.Point{{}}}, {Op: "C", Pts: []layout.Point{{X: 1, Y: 1}}}}
	inputs := map[string]struct{ stdin, want string }{
		"no JSON":                             {stdin: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n", want: "JSON"},
		"another version":                     {stdin: `{"kind": "puml-layout", "version": 1}`, want: "reads version 2"},
		"a drawing without its source":        {stdin: asJSON(t, noSource), want: "lay it out again with pumllayout"},
		"a link to a state not drawn":         {stdin: asJSON(t, astray), want: `"ent0099"`},
		"a line of a segment short of points": {stdin: asJSON(t, broken), want: `the segment "C" has 1 point(s), not 3`},
	}
	modes := map[string][]string{"checking": nil, "rewriting": {"-rewrite"}}
	for mode, args := range modes {
		for name, tt := range inputs {
			t.Run(name+", "+mode, func(t *testing.T) {
				// Execute
				status, _, stderr := run(t, args, tt.stdin)

				// Assert
				if status != 2 || !strings.Contains(stderr, tt.want) {
					t.Errorf("want 2 telling %q, got %d %q", tt.want, status, stderr)
				}
			})
		}
	}
}

const edited = "@startuml\n[*] --> a\na --> b : went\nb --> c\n' CSDF-POST-MODE predicate\n@enduml\n"

// rewritten is the drawing of source rewritten to agree with edited.
func rewritten(t *testing.T) string {
	t.Helper()
	status, out, stderr := run(t, []string{"-rewrite"}, drawing(t, source, edited))
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	return out
}

func TestNewMainFuncOfADrawingRewrittenFindsNothingToDo(t *testing.T) {
	tests := map[string]struct {
		args []string
		want func(rewritten string) string
	}{
		"checking it finds it agrees with its source": {args: nil, want: func(string) string { return noFinding(t) }},
		"rewriting it again changes nothing":          {args: []string{"-rewrite"}, want: func(rewritten string) string { return rewritten }},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			out := rewritten(t)

			// Execute
			status, got, stderr := run(t, tt.args, out)

			// Assert
			if status != 0 {
				t.Errorf("want 0, got %d: %s", status, stderr)
			}
			if diff := cmp.Diff(tt.want(out), got); diff != "" {
				t.Errorf("stdout mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNewMainFuncWarnsOfTheLinesOfTheSourceNotDrawnAsPumllayoutDoes(t *testing.T) {
	withSkin := strings.Replace(source, "@startuml\n", "@startuml\nskinparam backgroundColor red\n", 1)
	tests := map[string][]string{
		"checking":  nil,
		"rewriting": {"-rewrite"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			stdin := drawing(t, withSkin, withSkin)

			// Execute
			_, _, stderr := run(t, args, stdin)

			// Assert
			if want := "Warning: line 2: not drawn: skinparam backgroundColor red\n"; stderr != want {
				t.Errorf("want the warning pumllayout writes, %q, got %q", want, stderr)
			}
		})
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
			// Execute
			status, stdout, stderr := run(t, tt.args, "")

			// Assert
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

func TestAdviceTellsWhatToDoAboutARowOfEveryRule(t *testing.T) {
	for _, rule := range layoutsync.Catalog() {
		t.Run(rule.ID, func(t *testing.T) {
			// Execute
			got := advised([]lintreport.Row{{RuleID: rule.ID, Message: "m"}})[0].Message

			// Assert
			if want := "m: " + advice[rule.ID]; advice[rule.ID] == "" || got != want {
				t.Errorf("message = %q, want %q with advice", got, want)
			}
		})
	}
}
