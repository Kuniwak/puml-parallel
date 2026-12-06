package pumllayoutcmd

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func run(t *testing.T, args []string, stdin string) (int, string, string) {
	t.Helper()
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = cli.StubStdin(strings.NewReader(stdin))
	status := cmdFunc(args, spy.New())
	return status, spy.Stdout.String(), spy.Stderr.String()
}

func names(t *testing.T, out string) map[string]layout.Group {
	t.Helper()
	var doc layout.Doc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("not a layout: %v\n%s", err, out)
	}
	if doc.Kind != layout.DocKind || doc.Version != layout.DocVersion {
		t.Fatalf("kind %q version %d", doc.Kind, doc.Version)
	}
	got := map[string]layout.Group{}
	for _, g := range doc.Groups {
		got[g.Name] = g
	}
	return got
}

func TestNewMainFuncLaysOutTheDiagramOnStandardInput(t *testing.T) {
	status, out, stderr := run(t, nil, "@startuml\n[*] --> a\na --> b : go\n@enduml\n")
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	got := names(t, out)
	if got["a"].Class != "entity" || got["b"].Class != "entity" {
		t.Errorf("want the states a and b, got %v", got)
	}
	if got["b"].Box.Y <= got["a"].Box.Y {
		t.Errorf("want b below a, got %v %v", got["a"].Box, got["b"].Box)
	}
}

func TestNewMainFuncGoesTheWayTold(t *testing.T) {
	status, out, stderr := run(t, []string{"-direction", "LR"}, "@startuml\n[*] --> a\na --> b : go\n@enduml\n")
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	got := names(t, out)
	if got["b"].Box.X <= got["a"].Box.X+got["a"].Box.W {
		t.Errorf("want b right of a, got %v %v", got["a"].Box, got["b"].Box)
	}
}

func TestNewMainFuncReadsAnIncludeRelativeToTheFile(t *testing.T) {
	status, out, stderr := run(t, []string{"testdata/global.puml"}, "")
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	if got := names(t, out)["running.runningUsers.none"]; got.Class != "entity" || got.File == "" {
		t.Errorf("want the included state none, told by its file, got %+v", got)
	}
}

func TestNewMainFuncReadsAnIncludeRelativeToBase(t *testing.T) {
	src := "@startuml\nstate \"u\" as u {\n  !include local/USER.puml\n}\n@enduml\n"
	status, out, stderr := run(t, []string{"-base", "testdata"}, src)
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	if got := names(t, out)["u.none"]; got.Class != "entity" {
		t.Errorf("want the included state none, got %+v", got)
	}
}

func TestNewMainFuncWarnsOfWhatItDoesNotDraw(t *testing.T) {
	status, _, stderr := run(t, nil, "@startuml\nskinparam backgroundColor red\n[*] --> a\n@enduml\n")
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	if !strings.Contains(stderr, "Warning: line 2: not drawn: skinparam backgroundColor red") {
		t.Errorf("want a warning, got %q", stderr)
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"a line it cannot read": {stdin: "@startuml\nwhat\n@enduml\n", want: "line 2"},
		"an unknown direction":  {args: []string{"-direction", "UP"}, stdin: "@startuml\n@enduml\n", want: "-direction"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, _, stderr := run(t, tt.args, tt.stdin)
			if status == 0 || !strings.Contains(stderr, tt.want) {
				t.Errorf("want a refusal telling %q, got %d %q", tt.want, status, stderr)
			}
		})
	}
}

func TestNewMainFuncEmbedsThePlantUMLItLaidOutWithWhatItIncluded(t *testing.T) {
	src := "@startuml\nstate \"u\" as u {\n  !include local/USER.puml\n}\n@enduml\n"
	user, err := os.ReadFile("testdata/local/USER.puml")
	if err != nil {
		t.Fatal(err)
	}
	status, out, stderr := run(t, []string{"-base", "testdata"}, src)
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	var doc layout.Doc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	want := &layout.Source{Text: src, Includes: []layout.Included{{From: "", Path: "local/USER.puml", Name: "testdata/local/USER.puml", Text: string(user)}}}
	if diff := cmp.Diff(want, doc.Source); diff != "" {
		t.Errorf("source mismatch (-want +got):\n%s", diff)
	}
}

func TestNewMainFuncEmbedsASourceThatLaysOutAgainAsItDid(t *testing.T) {
	status, out, stderr := run(t, []string{"testdata/nested.puml"}, "")
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	var doc layout.Doc
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Source == nil {
		t.Fatal("the drawing carries no source")
	}
	d, err := state.Parse(doc.Source.Name, []byte(doc.Source.Text), doc.Source.Includer())
	if err != nil {
		t.Fatalf("the embedded source does not read again: %v", err)
	}
	again := layout.Layout(d, layout.Options{})
	if diff := cmp.Diff(doc.Groups, again.Groups); diff != "" {
		t.Errorf("laid out again from the embedded source (-was +again):\n%s", diff)
	}
}
