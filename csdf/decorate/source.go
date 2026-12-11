package decorate

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
)

// Write writes data at path.
type Write func(path string, data []byte) error

// WriteFile writes data at path in the file system, making the
// directories it is in first.
func WriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Source is source, read from file as given, "-" for standard input,
// decorated in w, its !include lines read by include: a plain diagram's
// every edge, a promoted one's edges it writes itself (Tree).
func Source(file string, r io.Reader, include coreio.Include, lift coreio.Lift, w Words, spell core.Spell) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("decorate.Source: %w", err)
	}
	source := string(raw)
	tree, err := csdf.Parse(file, strings.NewReader(source))
	if err != nil {
		return "", err
	}
	return Tree(file, source, tree, include, lift, w, spell)
}

// Tree is source, of the syntax tree tree, read from file, decorated in w, its !include
// lines read by include and its clauses lifted by lift, as the diagram
// coreio.ReadTreeDiagram reads (Decorate), its posts predicates or
// next-state functions as it records (core.AllPostModes), each conjunct
// lifted written as its glue wrote it, the rest by spell
// (core.ShowingLifted).
func Tree(file, source string, tree *cst.SyntaxTree, include coreio.Include, lift coreio.Lift, w Words, spell core.Spell) (string, error) {
	lift, show := core.ShowingLifted(lift, spell)
	spell = core.Written(show)
	d, err := coreio.ReadTreeDiagram(file, tree, include, lift, core.AllPostModes)
	if err != nil {
		return "", err
	}
	return Decorate(file, source, tree, d, w, spell)
}

// File is source, read from file, its !include lines read relative to dir,
// decorated in w
// as csdfdecorate decorates it: by Source, or with includes, by
// WithIncludes, its local diagrams written by write under includes.
func File(file string, r io.Reader, dir, includes string, lift coreio.Lift, w Words, spell core.Spell, write Write) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("decorate.File: %w", err)
	}
	source := string(raw)
	include := coreio.FileIncluder(dir)
	if includes == "" {
		return Source(file, strings.NewReader(source), include, lift, w, spell)
	}
	return WithIncludes(file, strings.NewReader(source), include, coreio.FileIncluder, includes, lift, w, spell, write)
}

// WithIncludes is Source of source, read from file, with each local diagram an !include of source
// names, read by include and decorated with its own !include lines read
// by includer of the directory it was read from, written by write under
// dir at the path the !include writes, and each such !include reading it
// there.
func WithIncludes(file string, r io.Reader, include coreio.Include, includer func(dir string) coreio.Include, dir string, lift coreio.Lift, w Words, spell core.Spell, write Write) (string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("decorate.WithIncludes: %w", err)
	}
	source := string(raw)
	tree, err := csdf.Parse(file, strings.NewReader(source))
	if err != nil {
		return "", err
	}
	out, err := Tree(file, source, tree, include, lift, w, spell)
	if err != nil {
		return "", err
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	lines := strings.Split(out, "\n")
	for _, p := range csdf.Includes(tree.Body) {
		path := pumlline.Unquote(p.Arg)
		src, read, err := include(path)
		if err != nil {
			return "", fmt.Errorf("line %d: %w", p.Line, err)
		}
		local, err := Source(path, strings.NewReader(src), includer(filepath.Dir(read)), lift, w, spell)
		if err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
		target := filepath.Join(dir, path)
		if err := write(target, []byte(local)); err != nil {
			return "", err
		}
		if err := (csdf.Span{At: p.Pos, EndLine: p.Line}).Rewrite(lines, "!include "+target); err != nil {
			return "", fmt.Errorf("line %d: %w", p.Line, err)
		}
	}
	return strings.Join(lines, "\n"), nil
}
