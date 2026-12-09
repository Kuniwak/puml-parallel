package coreio

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// ResolveIncludes is tree with each !include resolved: the pragma, its
// path kept as written, holds the syntax tree of the file it names
// (cst.PragmaSyntax.Tree), read by include and parsed, its own !include
// lines resolved in turn. include is given an !include of the outermost
// tree as written, and one in an included file joined to that file's
// directory, as written there. The Path of an included tree is the path of
// the file include read. A cycle of !include is refused. The tree given is
// left as it is.
func ResolveIncludes(tree *cst.SyntaxTree, include Include) (*cst.SyntaxTree, error) {
	return ResolveIncludesWith(tree, include, csdf.Parse)
}

// ResolveIncludesWith is ResolveIncludes, each included file parsed by
// parse, such as csdf.ParseStep2.
func ResolveIncludesWith(tree *cst.SyntaxTree, include Include, parse func(path string, source io.Reader) (*cst.SyntaxTree, error)) (*cst.SyntaxTree, error) {
	r := &includeResolver{include: include, parse: parse}
	body, err := r.body(tree.Body, "")
	if err != nil {
		return nil, fmt.Errorf("coreio.ResolveIncludes: %w", err)
	}
	out := *tree
	out.Body = body
	return &out, nil
}

// includeResolver resolves the !include lines of a tree, keeping the
// files it is within by the path include is given.
type includeResolver struct {
	include Include
	parse   func(path string, source io.Reader) (*cst.SyntaxTree, error)
	within  []string
}

// body is es with each !include resolved; dir is the directory of the
// included file es is in, as include was given it, "" for the outermost
// tree.
func (r *includeResolver) body(es []cst.Element, dir string) ([]cst.Element, error) {
	out := make([]cst.Element, 0, len(es))
	for _, e := range es {
		switch e := e.(type) {
		case *cst.StateSyntax:
			inner, err := r.body(e.Body, dir)
			if err != nil {
				return nil, err
			}
			s := *e
			if e.Body != nil {
				s.Body = inner
			}
			out = append(out, &s)
		case *cst.PragmaSyntax:
			if e.Name != "include" {
				out = append(out, e)
				continue
			}
			p, err := r.pragma(e, dir)
			if err != nil {
				return nil, err
			}
			out = append(out, p)
		default:
			out = append(out, e)
		}
	}
	return out, nil
}

func (r *includeResolver) pragma(p *cst.PragmaSyntax, dir string) (*cst.PragmaSyntax, error) {
	key := pumlline.Unquote(p.Arg)
	if !filepath.IsAbs(key) && dir != "" {
		key = filepath.Join(dir, key)
	}
	if slices.Contains(r.within, key) {
		return nil, unreadInclude(p, fmt.Errorf("a cycle of !include: %s", strings.Join(append(slices.Clone(r.within), key), ", ")))
	}
	src, path, err := r.include(key)
	if err != nil {
		return nil, unreadInclude(p, err)
	}
	tree, err := r.parse(path, strings.NewReader(src))
	if err != nil {
		return nil, refusedInclude(p, path, err)
	}
	r.within = append(r.within, key)
	body, err := r.body(tree.Body, filepath.Dir(key))
	r.within = r.within[:len(r.within)-1]
	if err != nil {
		return nil, refusedInclude(p, path, err)
	}
	tree.Body = body
	out := *p
	out.Tree = tree
	return &out, nil
}

// ResolveFileIncludes is ResolveIncludes reading files (FileIncluder)
// against base, such as csdf.BaseDirOfTree(tree); an empty base is
// refused.
func ResolveFileIncludes(tree *cst.SyntaxTree, base string) (*cst.SyntaxTree, error) {
	if base == "" {
		return nil, errors.New("coreio.ResolveFileIncludes: no base directory")
	}
	return ResolveIncludes(tree, FileIncluder(base))
}

// IncludeError is the refusal of the !include of Arg written on Line: its
// file could not be read, or Err is in In, the file it names. Its message
// is the one shown to a user, the line and the path written kept.
type IncludeError struct {
	Line int
	Arg  string
	In   string // the file Err is in, "" when the file was not read
	Err  error
}

// unreadInclude refuses p, whose file could not be read for err.
func unreadInclude(p *cst.PragmaSyntax, err error) *IncludeError {
	return &IncludeError{Line: p.Line, Arg: p.Arg, Err: err}
}

// refusedInclude refuses p for err in in, the file it names.
func refusedInclude(p *cst.PragmaSyntax, in string, err error) *IncludeError {
	return &IncludeError{Line: p.Line, Arg: p.Arg, In: in, Err: err}
}

func (e *IncludeError) Error() string {
	if e.In == "" {
		return fmt.Sprintf("line %d: !include %s: %s", e.Line, e.Arg, usererr.Message(e.Err))
	}
	return fmt.Sprintf("line %d: !include %s: %s: %s", e.Line, e.Arg, e.In, usererr.Message(e.Err))
}

func (e *IncludeError) Unwrap() error { return e.Err }

// UserFacing marks the message as the one to show.
func (e *IncludeError) UserFacing() {}
