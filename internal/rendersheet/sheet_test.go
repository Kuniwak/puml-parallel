package rendersheet

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
)

func TestWriteSheetShowsEachDiagramWithWhatWasFound(t *testing.T) {
	var sb strings.Builder
	rows := []Row{
		{Name: "a.puml (as written)", Views: []View{{Direction: "TB", Parity: ParityOK, SVG: "<svg id=\"a\"></svg>"}}},
		{Name: "b<.puml", Views: []View{{Direction: "LR", Problems: []string{"overlap: x, y"}}}},
		{Name: "c.puml", Refused: "no"},
	}
	if err := WriteSheet(&sb, "Sheet", rows); err != nil {
		t.Fatal(err)
	}
	out := sb.String()
	for _, want := range []string{
		"3 diagrams", "2 with a fault found", `<svg id="a"></svg>`, "b&lt;.puml", "overlap: x, y",
		"render.ts writes the same SVG", "render.ts not compared", "not drawn: no", `<section class="faulty" data-name="b&lt;.puml">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("want %q in the sheet", want)
		}
	}
}

// TestWriteTheSheet writes the sheet of every diagram to the file
// CSDF_RENDER_SHEET names, comparing render.ts with the Go renderer when
// node is on the PATH:
//
//	CSDF_RENDER_SHEET=/tmp/sheet.html go test ./internal/rendersheet -run TestWriteTheSheet
func TestWriteTheSheet(t *testing.T) {
	out := os.Getenv("CSDF_RENDER_SHEET")
	if out == "" {
		t.Skip("set CSDF_RENDER_SHEET to the file to write the sheet to")
	}
	entries := collect(t)
	dirs := []state.Direction{state.TopToBottom, state.LeftToRight}
	tmp := t.TempDir()
	var rows []Row
	var jobs []string
	for i, e := range entries {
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
			v := View{Direction: string(dir), SVG: svg.Render(doc)}
			for _, p := range layout.Check(doc) {
				v.Problems = append(v.Problems, p.String())
			}
			raw, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			job := filepath.Join(tmp, fmt.Sprintf("%03d-%s", i, dir))
			if err := os.WriteFile(job+".json", raw, 0o644); err != nil {
				t.Fatal(err)
			}
			jobs = append(jobs, job)
			row.Views = append(row.Views, v)
		}
		rows = append(rows, row)
	}
	if renderAll(t, tmp, jobs) {
		k := 0
		for i := range rows {
			for j := range rows[i].Views {
				got, err := os.ReadFile(jobs[k] + ".svg")
				k++
				switch {
				case err != nil:
					rows[i].Views[j].Parity = err.Error()
				case string(got) == rows[i].Views[j].SVG:
					rows[i].Views[j].Parity = ParityOK
				default:
					rows[i].Views[j].Parity = "writes another SVG"
				}
			}
		}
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

// renderAll renders each job's .json to its .svg by render.ts, and tells
// whether node was there to.
func renderAll(t *testing.T, tmp string, jobs []string) bool {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Log("node is not on the PATH: render.ts is not compared")
		return false
	}
	renderer, err := filepath.Abs("../../puml/svg/render.ts")
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(tmp, "render.mjs")
	src := `import fs from "node:fs";
import { render } from ` + fmt.Sprintf("%q", "file://"+filepath.ToSlash(renderer)) + `;
for (const job of process.argv.slice(2)) {
  fs.writeFileSync(job + ".svg", render(JSON.parse(fs.readFileSync(job + ".json", "utf8"))));
}
`
	if err := os.WriteFile(script, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, append([]string{script}, jobs...)...).CombinedOutput(); err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	return true
}
