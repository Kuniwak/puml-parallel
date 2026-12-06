package pumllayoutsvgcmd

import (
	"encoding/json"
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

func TestNewMainFuncWritesTheLayoutAsSVG(t *testing.T) {
	doc := layout.Doc{Kind: layout.DocKind, Version: layout.DocVersion, Width: 10, Height: 10, Font: layout.Font{Family: "f", Size: 13},
		Groups: []layout.Group{{Class: "entity", ID: "ent0001", Name: "a", Shapes: []layout.Shape{{Kind: "rect", W: 5, H: 5, Fill: "#fff"}}}}}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	status, out, stderr := run(t, nil, string(raw))
	if status != 0 {
		t.Fatalf("want 0, got %d: %s", status, stderr)
	}
	if diff := cmp.Diff(svg.Render(doc), out); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	tests := map[string]struct {
		stdin string
		want  string
	}{
		"no JSON":           {stdin: "@startuml\n@enduml\n", want: "JSON"},
		"another kind":      {stdin: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `"puml-layout"`},
		"a version to come": {stdin: `{"kind": "puml-layout", "version": 2}`, want: "version 2"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			status, _, stderr := run(t, nil, tt.stdin)
			if status == 0 || !strings.Contains(stderr, tt.want) {
				t.Errorf("want a refusal telling %q, got %d %q", tt.want, status, stderr)
			}
		})
	}
}
