package svg

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdfdecorate/csdfdecoratecmd"
	"github.com/google/go-cmp/cmp"
)

var update = flag.Bool("update", false, "write the golden files of testdata anew")

// goldens are the drawings render.ts writes, as run by node here and as
// render.test.ts runs it: between them every shape, every mark of text,
// composite states, notes, self-loops and both directions.
var goldens = []struct {
	name, path, lang string
	direction        state.Direction
}{
	{name: "markup", path: "testdata/markup.puml"},
	{name: "vending_machine_en", path: "../../examples/csdfparallel/vending_machine.puml", lang: "en"},
	{name: "counter_ja_lr", path: "../../docs/tutorial/ja/diagrams/2_counter.puml", lang: "ja", direction: state.LeftToRight},
	{name: "counter_unfolded", path: "../../docs/tutorial/ja/diagrams/2_counter_unfolded.puml"},
	{name: "receipts", path: "../../examples/csdfpromote/RECEIPTS.puml"},
	{name: "modes_expanded", path: "../../csdf/testdata/promote/MODES.expanded.puml"},
	{name: "user", path: "../../examples/csdfpromote/local/USER.puml"},
}

// decorated is the diagram at path decorated in lang by csdfdecorate.
func decorated(t *testing.T, path, lang string) []byte {
	t.Helper()
	spy := cli.SpyProcInout()
	spy.Env = glueEnv
	status := tools.NewCommandFunc(csdfdecoratecmd.NewParseOptionsFunc(), csdfdecoratecmd.NewMainFunc())([]string{"-lang", lang, path}, spy.New(t.Context()))
	if status != 0 {
		t.Fatalf("csdfdecorate %s: %s", path, spy.Stderr.String())
	}
	return []byte(spy.Stdout.String())
}

func TestRenderWritesTheGoldenFiles(t *testing.T) {
	for _, g := range goldens {
		t.Run(g.name, func(t *testing.T) {
			src, err := os.ReadFile(g.path)
			if err != nil {
				t.Fatal(err)
			}
			if g.lang != "" {
				src = decorated(t, g.path, g.lang)
			}
			d, err := state.Parse("", bytes.NewReader(src), state.FileIncluder(filepath.Dir(g.path)))
			if err != nil {
				t.Fatal(err)
			}
			doc := layout.Layout(d, layout.Options{Direction: g.direction})
			raw, err := json.MarshalIndent(doc, "", " ")
			if err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				filepath.Join("testdata", g.name+".layout.json"): string(raw) + "\n",
				filepath.Join("testdata", g.name+".svg"):         renderByNode(t, doc),
			}
			for file, want := range files {
				if *update {
					if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				got, err := os.ReadFile(file)
				if err != nil {
					t.Fatalf("%v; run go test ./puml/svg -update", err)
				}
				if diff := cmp.Diff(string(got), want); diff != "" {
					t.Errorf("%s is not what the layout and render.ts write now; run go test ./puml/svg -update if that is meant:\n%s", file, firstLines(diff, 40))
				}
			}
		})
	}
}

// renderByNode is the SVG render.ts writes of doc, run by node.
func renderByNode(t *testing.T, doc layout.Doc) string {
	t.Helper()
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := WriteScript(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	out, err := RenderBy([]string{"node"}, entry, &stderr)(raw)
	if err != nil {
		t.Fatalf("%v: %s", err, stderr.String())
	}
	return string(out)
}

func firstLines(s string, n int) string {
	lines := strings.SplitN(s, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}
	return strings.Join(lines, "\n")
}
