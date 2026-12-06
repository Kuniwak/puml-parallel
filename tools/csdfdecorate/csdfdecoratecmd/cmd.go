package csdfdecoratecmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/decorate"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}
		source, err := pngsrc.Extract(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: reading PlantUML source: %w", err)
		}
		var out string
		err = tools.WithLift(opts.Glue.Command, inout, func(lift coreio.Lift) error {
			var err error
			out, err = decorated(source, opts.Dir, opts.Includes, opts.Words, lift)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfdecoratecmd.NewMainFunc: %w", err)
		}
		fmt.Fprint(inout.Stdout, out)
		return nil
	}
}

// decorated is source decorated in w, its !include lines read relative to
// dir: a plain diagram's every edge, a promoted one's edges it writes
// itself. With includes, a promoted diagram's local diagrams are written
// there decorated too, each at the path its !include writes, and the
// !include reads it there. The clauses are printed as written, and the
// variables an edge empties or keeps read from them lifted by lift.
func decorated(source, dir, includes string, w decorate.Words, lift coreio.Lift) (string, error) {
	tree, err := csdf.Parse("", source)
	if err != nil {
		return "", err
	}
	if !csdf.HoldsDirectives(tree.Body) {
		d, err := coreio.Lower(tree, coreio.NoLift)
		if err != nil {
			return "", err
		}
		lifted, err := coreio.Lower(tree, lift)
		if err != nil {
			return "", err
		}
		return decorate.Decorate(source, d, lifted, w)
	}
	include := coreio.FileIncluder(dir)
	resolved, err := coreio.ResolveIncludes(tree, include)
	if err != nil {
		return "", err
	}
	writtenOf := func(lift coreio.Lift) (*core.Diagram, error) {
		p, err := coreio.ReadPromotionTree(resolved, lift)
		if err != nil {
			return nil, err
		}
		return &core.Diagram{Init: p.Init, InitPost: p.InitPost, InitLine: startLine(tree.Body), Edges: p.Edges, Vars: p.Vars}, nil
	}
	written, err := writtenOf(coreio.NoLift)
	if err != nil {
		return "", err
	}
	lifted, err := writtenOf(lift)
	if err != nil {
		return "", err
	}
	out, err := decorate.Decorate(source, written, lifted, w)
	if err != nil || includes == "" {
		return out, err
	}
	return decorateIncludes(out, tree.Body, include, includes, w, lift)
}

// startLine is the line of the start edge among body, or 0.
func startLine(body []csdf.Element) int {
	for _, e := range body {
		if s, ok := e.(*csdf.StartEdgeSyntax); ok {
			return s.Line
		}
	}
	return 0
}

// decorateIncludes writes the file each !include of body names, read by
// include and decorated, under dir at the path the !include writes, and is
// out with each such !include reading it there.
func decorateIncludes(out string, body []csdf.Element, include coreio.Include, dir string, w decorate.Words, lift coreio.Lift) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	lines := strings.Split(out, "\n")
	for _, p := range includesOf(body) {
		path := pumlline.Unquote(p.Arg)
		src, read, err := include(path)
		if err != nil {
			return "", fmt.Errorf("line %d: %w", p.Line, err)
		}
		local, err := decorated(src, filepath.Dir(read), "", w, lift)
		if err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
		target := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(target, []byte(local), 0o644); err != nil {
			return "", err
		}
		line := lines[p.Line-1]
		lines[p.Line-1] = line[:strings.Index(line, "!include")] + "!include " + target
	}
	return strings.Join(lines, "\n"), nil
}

// includesOf are the !include lines of body, in the states it holds too.
func includesOf(body []csdf.Element) []*csdf.PragmaSyntax {
	var found []*csdf.PragmaSyntax
	for _, e := range body {
		switch e := e.(type) {
		case *csdf.PragmaSyntax:
			if e.Name == "include" {
				found = append(found, e)
			}
		case *csdf.StateSyntax:
			found = append(found, includesOf(e.Body)...)
		}
	}
	return found
}
