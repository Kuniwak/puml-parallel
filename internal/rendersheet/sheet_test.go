package rendersheet

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
)

func TestWriteSheetShowsEachDiagramWithWhatWasFound(t *testing.T) {
	var sb strings.Builder
	rows := []Row{
		{Name: "a.puml (as written)", Views: []View{{Direction: "TB", SVG: "<svg id=\"a\"></svg>"}}},
		{Name: "b<.puml", Views: []View{{Direction: "LR", Problems: []string{"overlap: x, y"}}}},
		{Name: "c.puml", Refused: "no"},
	}
	if err := WriteSheet(&sb, "Sheet", rows); err != nil {
		t.Fatal(err)
	}
	out := sb.String()
	for _, want := range []string{
		"3 diagrams", "2 with a fault found", `<svg id="a"></svg>`, "b&lt;.puml", "overlap: x, y",
		"not drawn: no", `<section class="faulty" data-name="b&lt;.puml">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in the sheet", want)
		}
	}
}

// TestWriteTheSheet writes the sheet of every diagram to the file
// CSDF_RENDER_SHEET names, each drawn by render.ts, run by node:
//
//	CSDF_RENDER_SHEET=/tmp/sheet.html go test ./internal/rendersheet -run TestWriteTheSheet
func TestWriteTheSheet(t *testing.T) {
	out := os.Getenv("CSDF_RENDER_SHEET")
	if out == "" {
		t.Skip("set CSDF_RENDER_SHEET to the file to write the sheet to")
	}
	entries := collect(t)
	dirs := []state.Direction{state.TopToBottom, state.LeftToRight}
	entry, err := svg.WriteScript(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var rows []Row
	for _, e := range entries {
		row := Row{Name: e.Name()}
		if e.Refused != nil {
			row.Refused = e.Refused.Error()
			rows = append(rows, row)
			continue
		}
		d, err := state.Parse(e.Path, e.Source, e.Include)
		if err != nil {
			row.Refused = err.Error()
			rows = append(rows, row)
			continue
		}
		for _, dir := range dirs {
			doc := layout.Layout(d, layout.Options{Direction: dir})
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			var stderr strings.Builder
			drawing, err := svg.RenderBy([]string{"node"}, entry, &stderr)(raw)
			if err != nil {
				t.Fatalf("%s: %v: %s", e.Name(), err, stderr.String())
			}
			v := View{Direction: string(dir), SVG: string(drawing)}
			for _, p := range layout.Check(doc) {
				v.Problems = append(v.Problems, p.String())
			}
			row.Views = append(row.Views, v)
		}
		rows = append(rows, row)
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := WriteSheet(f, "pumllayout: every diagram of the repository", rows); err != nil {
		t.Fatal(err)
	}
	faulty := 0
	for _, r := range rows {
		if r.Faulty() {
			faulty++
			t.Errorf("%s has a fault", r.Name)
		}
	}
	t.Logf("wrote %s: %d diagrams, %d with a fault", out, len(rows), faulty)
}
