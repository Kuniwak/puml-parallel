package web

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
)

// Source is the source of a diagram as the page shows it beside the
// drawing: the diagram's own file, then each file a promotion in it
// includes, in the order it first includes them.
type Source struct {
	Files []SourceFile `json:"files"`
}

// SourceFile is a file of the source: its path (an included one's as the
// !include writes it), its text, and the lines on which it writes each
// state, the state's line and those of its variables. An included file is
// the local diagram of the family Map; Edges are the lines of its edges, by
// their index (core.Move.Edge).
type SourceFile struct {
	Path   string           `json:"path"`
	Text   string           `json:"text"`
	Map    string           `json:"map,omitempty"`
	States map[string][]int `json:"states"`
	Edges  []int            `json:"edges,omitempty"`
}

// SourceOf is the source of the diagram d read from source, the file path,
// with includes, the text of each file it includes by the path its
// !include writes.
func SourceOf(path string, r io.Reader, includes map[string]string, d *core.Diagram) (Source, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return Source{}, fmt.Errorf("web.SourceOf: %w", err)
	}
	source := string(raw)
	tree, err := csdf.Parse(path, strings.NewReader(source))
	if err != nil {
		return Source{}, fmt.Errorf("web.SourceOf: %w", err)
	}
	main := SourceFile{Path: path, Text: source, States: map[string][]int{}}
	var included []string
	blocks := map[string]string{}
	statesOf(tree.Body, main.States, func(block, file string) {
		if !slices.Contains(included, file) {
			included = append(included, file)
		}
		blocks[block] = file
	})
	out := Source{Files: []SourceFile{main}}
	for _, file := range included {
		text, ok := includes[file]
		if !ok {
			return Source{}, fmt.Errorf("web.SourceOf: no text of the included %s", file)
		}
		local, err := csdf.Parse(file, strings.NewReader(text))
		if err != nil {
			return Source{}, fmt.Errorf("web.SourceOf: %w", err)
		}
		sf := SourceFile{Path: file, Text: text, Map: familyOf(d, blocks, file), States: map[string][]int{}}
		statesOf(local.Body, sf.States, func(string, string) {})
		for _, e := range local.Body {
			if edge, ok := e.(*cst.EdgeSyntax); ok {
				sf.Edges = append(sf.Edges, edge.Line)
			}
		}
		out.Files = append(out.Files, sf)
	}
	return out, nil
}

// statesOf puts into lines the lines of the states body writes and of their
// variables, those in state blocks too, and tells include of every file a
// <<promote>> block includes, with the block's ID.
func statesOf(body []cst.Element, lines map[string][]int, include func(block, file string)) {
	for _, e := range body {
		switch e := e.(type) {
		case *cst.StateSyntax:
			lines[e.ID] = append(lines[e.ID], e.Line)
			if e.Stereotype == "promote" {
				for _, inner := range e.Body {
					if p, ok := inner.(*cst.PragmaSyntax); ok && p.Name == "include" {
						include(e.ID, p.Arg)
					}
				}
				continue
			}
			statesOf(e.Body, lines, include)
		case *cst.StateVarSyntax:
			lines[e.State] = append(lines[e.State], e.Line)
		}
	}
}

// familyOf is the map of the family of d drawn in a block that includes
// file, "" when none is.
func familyOf(d *core.Diagram, blocks map[string]string, file string) string {
	for _, f := range d.Families {
		for _, mode := range slices.Sorted(maps.Keys(f.Blocks)) {
			if blocks[f.Blocks[mode]] == file {
				return f.Map
			}
		}
	}
	return ""
}
