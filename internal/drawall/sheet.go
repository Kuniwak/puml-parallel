package drawall

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/layoutcheck"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
)

// Row is a diagram on the sheet: its name, why it is not drawn if it is
// not, and its drawings.
type Row struct {
	Name    string
	Refused string
	Views   []View
}

// View is a drawing of a diagram, one way: the faults layoutcheck.Check finds,
// and the SVG.
type View struct {
	Direction string
	Problems  []string
	SVG       string
}

// drawn tells whether r is drawn, not refused.
func (r Row) drawn() bool { return r.Refused == "" }

// Faulty tells whether the automatic checks find a fault in r.
func (r Row) Faulty() bool {
	if !r.drawn() {
		return true
	}
	for _, v := range r.Views {
		if len(v.Problems) > 0 {
			return true
		}
	}
	return false
}

// RowOf is the row of e: the reason it is not drawn if csdfdecorate or the
// parser refuses it, or else a view each way of dirs, laid out, drawn by
// render and checked by layoutcheck.Check.
func RowOf(e Entry, dirs []state.Direction, render svg.Render) (Row, error) {
	row := Row{Name: e.Name()}
	if e.Refused != nil {
		row.Refused = e.Refused.Error()
		return row, nil
	}
	d, err := state.Parse(e.Path, bytes.NewReader(e.Source), e.Include)
	if err != nil {
		row.Refused = err.Error()
		return row, nil
	}
	for _, dir := range dirs {
		doc := layout.Layout(d, layout.Options{Direction: dir})
		raw, err := json.Marshal(doc)
		if err != nil {
			return Row{}, fmt.Errorf("drawall.RowOf: %s: %w", e.Name(), err)
		}
		drawing, err := render(raw)
		if err != nil {
			return Row{}, fmt.Errorf("drawall.RowOf: %s: %w", e.Name(), err)
		}
		v := View{Direction: string(dir), SVG: string(drawing)}
		for _, p := range layoutcheck.Check(doc) {
			v.Problems = append(v.Problems, p.String())
		}
		row.Views = append(row.Views, v)
	}
	return row, nil
}

// WriteSheet writes the sheet of rows as an HTML page: a row per diagram
// with what the checks found, its drawings, and a verdict a person gives it
// by looking, kept in the browser and exported as JSON.
func WriteSheet(w io.Writer, title string, rows []Row) error {
	faulty := 0
	for _, r := range rows {
		if r.Faulty() {
			faulty++
		}
	}
	var sb strings.Builder
	sb.WriteString(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>
body { font: 14px/1.5 system-ui, sans-serif; margin: 0; color: #1a1a1a; background: #fafafa; }
header { position: sticky; top: 0; background: #fff; border-bottom: 1px solid #ddd; padding: 12px 20px; z-index: 1; display: flex; gap: 16px; align-items: center; flex-wrap: wrap; }
h1 { font-size: 18px; margin: 0; }
.summary span { margin-right: 12px; }
main { padding: 12px 20px; }
section { background: #fff; border: 1px solid #ddd; border-radius: 6px; margin: 0 0 16px; padding: 12px 16px; }
section.faulty { border-color: #d9480f; }
h2 { font-size: 15px; margin: 0 0 6px; font-family: ui-monospace, Menlo, monospace; }
.checks { margin: 4px 0 8px; }
.ok { color: #2b8a3e; } .ng { color: #d9480f; font-weight: 600; }
.views { display: flex; flex-wrap: wrap; gap: 16px; }
figure { margin: 0; overflow: auto; max-width: 100%; border: 1px dashed #ccc; background: #fff; }
figcaption { font-size: 12px; color: #555; padding: 2px 6px; background: #f3f3f3; }
.verdict { margin-top: 8px; display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
.verdict input[type=text] { flex: 1; min-width: 240px; }
button { font: inherit; }
</style></head><body>
<header><h1>` + html.EscapeString(title) + `</h1>
<div class="summary"><span>` + fmt.Sprintf("%d diagrams", len(rows)) + `</span><span class="` + map[bool]string{true: "ng", false: "ok"}[faulty > 0] + `">` + fmt.Sprintf("%d with a fault found", faulty) + `</span><span id="judged"></span></div>
<label><input type="checkbox" id="only-faulty"> only those with a fault</label>
<button id="export">Export verdicts</button>
</header><main>
`)
	for i, r := range rows {
		cls := ""
		if r.Faulty() {
			cls = ` class="faulty"`
		}
		fmt.Fprintf(&sb, `<section%s data-name="%s"><h2>%d. %s</h2>`+"\n", cls, html.EscapeString(r.Name), i+1, html.EscapeString(r.Name))
		if !r.drawn() {
			fmt.Fprintf(&sb, `<div class="checks ng">not drawn: %s</div>`+"\n", html.EscapeString(r.Refused))
		}
		sb.WriteString(`<div class="checks">`)
		for _, v := range r.Views {
			fmt.Fprintf(&sb, "<div>%s: ", v.Direction)
			if len(v.Problems) == 0 {
				sb.WriteString(`<span class="ok">no overlap, no line through a label or a state</span>`)
			} else {
				fmt.Fprintf(&sb, `<span class="ng">%s</span>`, html.EscapeString(strings.Join(v.Problems, "; ")))
			}
			sb.WriteString("</div>")
		}
		sb.WriteString("</div>\n<div class=\"views\">")
		for _, v := range r.Views {
			fmt.Fprintf(&sb, "<figure><figcaption>%s</figcaption>%s</figure>", v.Direction, v.SVG)
		}
		sb.WriteString(`</div>
<div class="verdict"><label><input type="radio" name="v` + fmt.Sprint(i) + `" value="ok"> OK</label><label><input type="radio" name="v` + fmt.Sprint(i) + `" value="ng"> NG</label><input type="text" placeholder="what is wrong"></div>
</section>
`)
	}
	sb.WriteString(`</main>
<script>
"use strict";
const KEY = "csdf-render-sheet";
const store = JSON.parse(localStorage.getItem(KEY) || "{}");
const sections = [...document.querySelectorAll("section")];
function count() {
  const n = sections.filter((s) => store[s.dataset.name] && store[s.dataset.name].verdict).length;
  document.getElementById("judged").textContent = n + " judged";
}
for (const s of sections) {
  const name = s.dataset.name;
  const saved = store[name] || {};
  const note = s.querySelector(".verdict input[type=text]");
  note.value = saved.note || "";
  for (const r of s.querySelectorAll(".verdict input[type=radio]")) {
    r.checked = r.value === saved.verdict;
    r.addEventListener("change", () => { store[name] = { ...store[name], verdict: r.value }; save(); });
  }
  note.addEventListener("input", () => { store[name] = { ...store[name], note: note.value }; save(); });
}
function save() { localStorage.setItem(KEY, JSON.stringify(store)); count(); }
document.getElementById("only-faulty").addEventListener("change", (e) => {
  for (const s of sections) s.hidden = e.target.checked && !s.classList.contains("faulty");
});
document.getElementById("export").addEventListener("click", () => {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([JSON.stringify(store, null, 2)], { type: "application/json" }));
  a.download = "render-verdicts.json";
  a.click();
});
count();
</script>
</body></html>
`)
	_, err := io.WriteString(w, sb.String())
	return err
}
