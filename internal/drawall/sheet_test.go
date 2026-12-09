package drawall

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
	"github.com/google/go-cmp/cmp"
)

func TestWriteSheetShowsEachDiagramWithWhatWasFound(t *testing.T) {
	// Setup
	var sb strings.Builder
	rows := []Row{
		{Name: "a.puml (as written)", Views: []View{{Direction: "TB", SVG: "<svg id=\"a\"></svg>"}}},
		{Name: "b<.puml", Views: []View{{Direction: "LR", Problems: []string{"overlap: x, y"}}}},
		{Name: "c.puml", Refused: "no"},
	}

	// Execute
	err := WriteSheet(&sb, "Sheet", rows)

	// Assert
	if err != nil {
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
//	CSDF_RENDER_SHEET=/tmp/sheet.html go test ./internal/drawall -run TestWriteTheSheet
func TestWriteTheSheet(t *testing.T) {
	// Setup
	out := os.Getenv("CSDF_RENDER_SHEET")
	if out == "" {
		t.Skip("set CSDF_RENDER_SHEET to the file to write the sheet to")
	}
	entry, err := svg.WriteScript(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var stderr strings.Builder
	render := svg.RenderBy([]string{"node"}, entry, &stderr)
	dirs := []state.Direction{state.TopToBottom, state.LeftToRight}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	// Teardown
	defer f.Close()

	// Execute
	var rows []Row
	for _, e := range collect(t) {
		row, err := RowOf(e, dirs, render)
		if err != nil {
			t.Fatalf("%v: %s", err, stderr.String())
		}
		rows = append(rows, row)
	}
	err = WriteSheet(f, "pumllayout: every diagram of the repository", rows)

	// Assert
	if err != nil {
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

func TestRowOf(t *testing.T) {
	cases := []struct {
		name  string
		entry Entry
		want  Row
	}{
		{
			name:  "refused by csdfdecorate",
			entry: Entry{Path: "a.puml", Variant: "decorated", Refused: errors.New("no")},
			want:  Row{Name: "a.puml (decorated)", Refused: "no"},
		},
		{
			name:  "drawn each way",
			entry: Entry{Path: "b.puml", Variant: "as written", Source: []byte("@startuml\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n"), Include: state.NoIncluder},
			want: Row{Name: "b.puml (as written)", Views: []View{
				{Direction: "TB", SVG: "<svg/>"},
				{Direction: "LR", SVG: "<svg/>"},
			}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			dirs := []state.Direction{state.TopToBottom, state.LeftToRight}
			render := func([]byte) ([]byte, error) { return []byte("<svg/>"), nil }

			// Execute
			got, err := RowOf(c.entry, dirs, render)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("RowOf (-want +got):\n%s", cmp.Diff(c.want, got))
			}
		})
	}
}
