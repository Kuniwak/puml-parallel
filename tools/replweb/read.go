package replweb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// ReadDiagram reads the diagram file is, a .puml text or a .png, as the
// session explores it: its source, the source of every file a promotion in
// it includes, by the path its !include writes, read relative to file, and
// the diagram.
func ReadDiagram(file string) (string, map[string]string, *core.Diagram, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", nil, nil, fmt.Errorf("cannot read the diagram: %w", err)
	}
	source, err := pngsrc.Extract(raw)
	if err != nil {
		return "", nil, nil, fmt.Errorf("%q: %w", file, err)
	}
	includes := map[string]string{}
	d, _, err := animation.ReadDiagram([]byte(source), coreio.RecordingIncluder(coreio.FileIncluder(filepath.Dir(file)), includes), coreio.NoLift)
	if err != nil {
		return "", nil, nil, fmt.Errorf("%q: %w", file, err)
	}
	return source, includes, d, nil
}

// ReadPage reads the page of the diagram file as ReadDiagram reads it: all
// of it but its drawing, which Drawn gives it. It answers the diagram too.
func ReadPage(file string) (Page, *core.Diagram, error) {
	source, includes, d, err := ReadDiagram(file)
	if err != nil {
		return Page{}, nil, err
	}
	name := filepath.Base(file)
	title := d.Name
	if title == "" {
		title = strings.TrimSuffix(name, filepath.Ext(name))
	}
	src, err := SourceOf(name, source, includes, d)
	if err != nil {
		return Page{}, nil, err
	}
	return Page{
		Title: title, Path: name, Diagram: []byte(source), Includes: includes,
		Index: IndexOf(d), Table: TableOf(d), Source: src,
	}, d, nil
}

// Drawn is p drawn as svg, the SVG PlantUML renders of the source of d.
func (p Page) Drawn(svg []byte, d *core.Diagram) (Page, error) {
	highlights, err := MapSVG(svg, d)
	if err != nil {
		return Page{}, err
	}
	p.SVG, p.Highlights = svg, highlights
	return p, nil
}
