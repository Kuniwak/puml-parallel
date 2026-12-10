package web

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Lift reads the markers of a diagram as the page explores it, in the
// browser, which holds only the Go glue's table: a diagram recording
// another language is refused.
var Lift = gomarkers.LiftRecorded(func(_ clause.And, _ core.Role, l *core.Language) (core.Lifted, error) {
	return core.Lifted{}, fmt.Errorf("the diagram records the language %s %s, but the page explores it in the browser, which reads only the Go glue's markers", l.Name, l.Version)
})

// ReadDiagram reads the diagram file is, a .puml text or a .png, as the
// session explores it: its source, the source of every file a promotion in
// it includes, by the path its !include writes, read relative to file, and
// the diagram, its markers read by Lift.
func ReadDiagram(file string) (string, map[string]string, *core.Diagram, error) {
	return ReadDiagramLifted(file, Lift)
}

// ReadDiagramLifted reads the diagram file is as ReadDiagram does, its
// markers read by lift.
func ReadDiagramLifted(file string, lift coreio.Lift) (string, map[string]string, *core.Diagram, error) {
	return ReadDiagramAs(file, file, lift)
}

// ReadDiagramAs reads the diagram file is as ReadDiagramLifted does, the
// positions its edges were drawn at naming it name, as a page names it
// (Page.Path).
func ReadDiagramAs(file, name string, lift coreio.Lift) (string, map[string]string, *core.Diagram, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", nil, nil, fmt.Errorf("cannot read the diagram: %w", err)
	}
	source, err := pngsrc.Extract(bytes.NewReader(raw))
	if err != nil {
		return "", nil, nil, fmt.Errorf("%q: %w", file, err)
	}
	includes := map[string]string{}
	d, _, err := animation.ReadDiagram(name, strings.NewReader(source), coreio.RecordingIncluder(coreio.FileIncluder(filepath.Dir(file)), includes), lift)
	if err != nil {
		return "", nil, nil, fmt.Errorf("%q: %w", file, err)
	}
	return source, includes, d, nil
}

// ReadPage reads the page of the diagram file as ReadDiagram reads it: all
// of it but its drawing, which Drawn gives it, its markers read by lift,
// the clauses lifted carried by Lifted, and the conjuncts the tools made
// written back for display by spell carried by Spelled
// (core.ShowingLifted). It answers the diagram too.
func ReadPage(file string, lift coreio.Lift, spell core.Spell) (Page, *core.Diagram, error) {
	recording, recorded := proto.RecordingLift(lift)
	spelling, spelled := proto.RecordingSpell(spell)
	recording, showing := core.ShowingLifted(recording, spelling)
	spelling = core.Written(showing)
	source, includes, d, err := ReadDiagramAs(file, filepath.Base(file), recording)
	if err != nil {
		return Page{}, nil, err
	}
	lifted, err := recorded()
	if err != nil {
		return Page{}, nil, err
	}
	if _, err := animation.DisplayOf(d, spelling); err != nil {
		return Page{}, nil, fmt.Errorf("%q: %w", file, err)
	}
	written, err := spelled()
	if err != nil {
		return Page{}, nil, err
	}
	name := filepath.Base(file)
	title := d.Name
	if title == "" {
		title = strings.TrimSuffix(name, filepath.Ext(name))
	}
	src, err := SourceOf(name, strings.NewReader(source), includes, d)
	if err != nil {
		return Page{}, nil, err
	}
	return Page{
		Title: title, Path: name, Diagram: []byte(source), Includes: includes, Lifted: lifted, Spelled: written,
		Index: IndexOf(name, d), Table: TableOf(d), Source: src,
	}, d, nil
}

// Drawn is p drawn as svg, the SVG PlantUML renders of the source of d,
// read as p names it (Path).
func (p Page) Drawn(source io.Reader, d *core.Diagram) (Page, error) {
	svg, err := io.ReadAll(source)
	if err != nil {
		return Page{}, fmt.Errorf("web.Page.Drawn: %w", err)
	}
	highlights, err := MapSVG(p.Path, bytes.NewReader(svg), d)
	if err != nil {
		return Page{}, err
	}
	p.SVG, p.Highlights = svg, highlights
	return p, nil
}
