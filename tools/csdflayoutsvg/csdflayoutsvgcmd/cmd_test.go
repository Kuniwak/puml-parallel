package csdflayoutsvgcmd

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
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

// needNode skips a test where node, the JavaScript runtime -js-cmd names
// by default, is not on the PATH.
func needNode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not on the PATH")
	}
}

func TestNewMainFuncWritesTheLayoutAsSVG(t *testing.T) {
	needNode(t)
	doc := layout.Doc{Kind: layout.DocKind, Version: layout.DocVersion, Width: 10, Height: 10, Font: layout.Font{Family: "f", Size: 13},
		Groups: []layout.Group{{Class: "entity", ID: "ent0001", Name: "a", Shapes: []layout.Shape{{Kind: "rect", W: 5, H: 5, Fill: "#fff"}}}}}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string][]string{
		"by the default runtime":                           nil,
		"by the runtime -js-cmd names, with its arguments": {"-js-cmd", "node --no-warnings"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			status, out, stderr := run(t, args, string(raw))
			if status != 0 {
				t.Fatalf("want 0, got %d: %s", status, stderr)
			}
			if diff := cmp.Diff(svg.Render(doc), out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	drawing := `{"kind": "csdf-layout", "version": 1, "groups": []}`
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"no JSON":                    {stdin: "@startuml\n@enduml\n", want: "JSON"},
		"another kind":               {stdin: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `"csdf-layout"`},
		"a version to come":          {stdin: `{"kind": "csdf-layout", "version": 2}`, want: "version 2"},
		"a runtime that fails":       {args: []string{"-js-cmd", "false"}, stdin: drawing, want: "-js-cmd"},
		"a command line of no words": {args: []string{"-js-cmd", "node '"}, stdin: drawing, want: "-js-cmd"},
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
