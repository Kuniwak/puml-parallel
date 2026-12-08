package pumllayoutsvgcmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/svgclass"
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
	// Setup
	doc := layout.Doc{Kind: layout.DocKind, Version: layout.DocVersion, Width: 10, Height: 10, Font: layout.Font{Family: "f", Size: 13},
		Groups: []layout.Group{{Class: svgclass.Entity, ID: "ent0001", Name: "a", Shapes: []layout.Shape{{Kind: "rect", W: 5, H: 5, Part: layout.PartBody}}}}}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10" font-family="f" font-size="13">
<g class="entity" id="ent0001" data-qualified-name="a">
<rect x="0" y="0" width="5" height="5" fill="#F1F1F1" stroke="#181818" stroke-width="0.5"/>
</g>
</svg>
`
	tests := map[string][]string{
		"by the default runtime":                           nil,
		"by the runtime -js-cmd names, with its arguments": {"-js-cmd", "node --no-warnings"},
	}
	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, out, stderr := run(t, args, string(raw))

			// Assert
			if status != 0 {
				t.Fatalf("want 0, got %d: %s", status, stderr)
			}
			if diff := cmp.Diff(want, out); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewMainFuncRefuses(t *testing.T) {
	drawing := `{"kind": "puml-layout", "version": 2, "groups": []}`
	tests := map[string]struct {
		args  []string
		stdin string
		want  string
	}{
		"no JSON":           {stdin: "@startuml\n' CSDF-POST-MODE predicate\n@enduml\n", want: "JSON"},
		"another kind":      {stdin: `{"kind": "csdf-syntax-tree", "version": 1}`, want: `"puml-layout"`},
		"a version gone":    {stdin: `{"kind": "puml-layout", "version": 1}`, want: "version 1"},
		"a version to come": {stdin: `{"kind": "puml-layout", "version": 3}`, want: "version 3"},
		"a path not starting with M": {
			stdin: `{"kind": "puml-layout", "version": 2, "groups": [{"class": "link", "id": "lnk0001", "shapes": [{"kind": "path", "part": "line", "d": [{"op": "C", "pts": []}]}]}]}`,
			want:  `groups[0] (lnk0001) shapes[0] d[0]: a path starts with the segment "C", not "M"`,
		},
		"a runtime that fails":       {args: []string{"-js-cmd", "false"}, stdin: drawing, want: "-js-cmd"},
		"a command line of no words": {args: []string{"-js-cmd", "node '"}, stdin: drawing, want: "-js-cmd"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, _, stderr := run(t, tt.args, tt.stdin)

			// Assert
			if status == 0 || !strings.Contains(stderr, tt.want) {
				t.Errorf("want a refusal telling %q, got %d %q", tt.want, status, stderr)
			}
		})
	}
}
