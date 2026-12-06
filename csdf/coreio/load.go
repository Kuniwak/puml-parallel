package coreio

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// LoadAuthored reads the diagram an author wrote at path, a .puml file or a
// .png PlantUML rendered with its source embedded.
func LoadAuthored(path string) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("coreio.LoadAuthored: %w", err)
	}
	d, err := ReadAuthored(src)
	if err != nil {
		return nil, fmt.Errorf("coreio.LoadAuthored: %s: %w", path, err)
	}
	return d, nil
}

// Load reads the diagram a tool wrote at path, such as one csdfparallel or
// csdfhide printed, whose clauses may hold ∃; a diagram an author wrote is
// read too, each clause's markers read by lift (Lower).
func Load(path string, lift Lift) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tree, err := csdf.Parse(path, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	d, err := Lower(tree, lift)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// LoadAll loads the diagram at each of paths, as Load does, in the order
// paths gives them, each clause's markers read by lift (Lower).
func LoadAll(paths []string, lift Lift) ([]*core.Diagram, error) {
	diagrams := make([]*core.Diagram, len(paths))
	for i, path := range paths {
		d, err := Load(path, lift)
		if err != nil {
			return nil, fmt.Errorf("coreio.LoadAll: cannot parse diagrams: %w", err)
		}
		diagrams[i] = d
	}
	return diagrams, nil
}

// LoadPromotion reads the global diagram at path, each !include read
// relative to the directory path is in.
func LoadPromotion(path string) (core.Promotion, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.LoadPromotion: %w", err)
	}
	prom, err := ReadPromotion(src, FileIncluder(filepath.Dir(path)))
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.LoadPromotion: %s: %w", path, err)
	}
	return prom, nil
}

// SourcesIncluder includes a file by the path an !include writes from
// sources, which maps each such path to its source; a path it does not hold
// is refused.
func SourcesIncluder(sources map[string]string) Include {
	return func(p string) (string, string, error) {
		src, ok := sources[p]
		if !ok {
			return "", "", fmt.Errorf("coreio.SourcesIncluder: %s is not among the included files given", p)
		}
		return src, p, nil
	}
}

// RecordingIncluder is include, recording in sources what it includes by
// the path written.
func RecordingIncluder(include Include, sources map[string]string) Include {
	return func(p string) (string, string, error) {
		src, read, err := include(p)
		if err != nil {
			return "", "", err
		}
		sources[p] = src
		return src, read, nil
	}
}

// FileIncluder includes a file by the path an !include writes, relative to
// dir unless it is absolute: a .puml file, or a .png with its source
// embedded. The path read is dir joined to the path written.
func FileIncluder(dir string) Include {
	return func(p string) (string, string, error) {
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		src, err := pngsrc.ReadFile(p)
		if err != nil {
			return "", "", err
		}
		return src, p, nil
	}
}

// ReadBytes reads the diagram in raw, a .puml text or a .png PlantUML
// rendered with its source embedded, as Read does, each clause's markers
// read by lift (Lower).
func ReadBytes(raw []byte, lift Lift) (*core.Diagram, error) {
	_, d, err := readBytesTree("coreio.ReadBytes", raw, Lower, lift)
	return d, err
}

// ReadBytesTree is ReadBytes with the syntax tree the diagram was lowered
// from, for a reader that also needs what the tree holds and the diagram
// does not, such as the CSDF-LINT-DISABLE lines, and that declares the
// post modes it accepts (LowerAccepting).
func ReadBytesTree(raw []byte, lift Lift, accept core.PostModes) (*csdf.SyntaxTree, *core.Diagram, error) {
	return readBytesTree("coreio.ReadBytesTree", raw, func(tree *csdf.SyntaxTree, lift Lift) (*core.Diagram, error) {
		return LowerAccepting(tree, lift, accept)
	}, lift)
}

// ParseBytes is the syntax tree of the diagram raw, a .puml text or a .png
// with its source embedded, read from path ("" for standard input) by
// csdf.Parse. Its errors carry no prefix of their own, so that each caller
// names itself: a source that cannot be extracted is "reading PlantUML
// source: ...", and one that does not parse is csdf.Parse's error.
func ParseBytes(path string, raw []byte) (*csdf.SyntaxTree, error) {
	return ParseBytesWith(path, raw, csdf.Parse)
}

// ParseBytesWith is ParseBytes, the source parsed by parse.
func ParseBytesWith(path string, raw []byte, parse func(path, source string) (*csdf.SyntaxTree, error)) (*csdf.SyntaxTree, error) {
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return nil, fmt.Errorf("reading PlantUML source: %w", err)
	}
	return parse(path, src)
}

// readBytesTree is ReadBytesTree, its errors prefixed by who, the tree
// lowered by lower.
func readBytesTree(who string, raw []byte, lower func(*csdf.SyntaxTree, Lift) (*core.Diagram, error), lift Lift) (*csdf.SyntaxTree, *core.Diagram, error) {
	tree, err := ParseBytes("", raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", who, err)
	}
	d, err := lower(tree, lift)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", who, err)
	}
	return tree, d, nil
}

// ReadExpandedBytes reads the diagram in raw, a .puml text or a .png, as
// ReadBytes does, unless it holds promotion directives
// (csdf.HoldsDirectives): then it is the expansion csdfpromote
// prints for it (Expand), each !include resolved by include
// (ResolveIncludes), with the warnings of the promotion. A diagram without
// promotion directives reads as ReadBytes reads it, with no warnings. Each
// clause's markers are read by lift (Lower).
func ReadExpandedBytes(raw []byte, include Include, lift Lift) (*core.Diagram, []core.Warning, error) {
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ReadExpandedBytes: reading PlantUML source: %w", err)
	}
	parsed, err := csdf.Parse("", src)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ReadExpandedBytes: %w", err)
	}
	tree, err := ResolveIncludes(parsed, include)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ReadExpandedBytes: %w", err)
	}
	d, warnings, err := ExpandTree(tree, lift)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ReadExpandedBytes: %w", err)
	}
	return d, warnings, nil
}

// LoadExpanded is the diagram the source at path says, as the tools
// evaluate it: its !include lines resolved against its directory, then
// ExpandTree with no map kept, each clause's markers read by lift.
func LoadExpanded(path string, lift Lift) (*core.Diagram, error) {
	src, err := pngsrc.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("coreio.LoadExpanded: %w", err)
	}
	return ReadExpanded(path, src, lift)
}

// ReadExpanded is LoadExpanded of source, read from path.
func ReadExpanded(path, source string, lift Lift) (*core.Diagram, error) {
	resolved, err := ReadDiagram(path, []byte(source), BaseOfTree())
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadExpanded: %s: %w", path, err)
	}
	d, _, err := ExpandTree(resolved, lift)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadExpanded: %s: %w", path, err)
	}
	return d, nil
}

// Base says the directory the relative paths of the !include lines of a
// syntax tree are resolved against: the directory of the tree
// (BaseOfTree) or a given one (BaseDir). The zero Base says none.
type Base struct {
	Kind BaseKind
	// Dir is the directory given, for BaseKindDir.
	Dir string
}

// BaseKind is the kind of a Base.
type BaseKind int

const (
	// BaseKindTree is the directory of the tree, csdf.BaseDirOfTree.
	BaseKindTree BaseKind = iota + 1
	// BaseKindDir is the directory Base.Dir.
	BaseKindDir
)

// BaseOfTree is the Base of the directory of the tree, csdf.BaseDirOfTree.
func BaseOfTree() Base { return Base{Kind: BaseKindTree} }

// BaseDir is the Base of dir, whatever the tree.
func BaseDir(dir string) Base { return Base{Kind: BaseKindDir, Dir: dir} }

// Of is the directory b says for tree, "" when it says none.
func (b Base) Of(tree *csdf.SyntaxTree) string {
	switch b.Kind {
	case BaseKindTree:
		return csdf.BaseDirOfTree(tree)
	case BaseKindDir:
		return b.Dir
	}
	return ""
}

// ReadDiagram is the syntax tree of the diagram raw, a .puml text or a
// .png, read from path ("" for standard input), its !include lines
// resolved (ResolveFileIncludes) against the directory base says for it.
// JSON, such as the syntax tree csdfparse prints, is refused.
func ReadDiagram(path string, raw []byte, base Base) (*csdf.SyntaxTree, error) {
	if LooksLikeJSON(raw) {
		return nil, errors.New("coreio.ReadDiagram: want the diagram (PlantUML or PNG), not JSON")
	}
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadDiagram: reading PlantUML source: %w", err)
	}
	tree, err := csdf.Parse(path, src)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadDiagram: %w", err)
	}
	resolved, err := ResolveFileIncludes(tree, base.Of(tree))
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadDiagram: %w", err)
	}
	return resolved, nil
}

// ExpandTree is the diagram tree says, as the tools evaluate it: Lower's
// when it holds no promotion directive (csdf.HoldsDirectives), with no
// warnings; otherwise the expansion of the global diagram it is
// (ReadPromotionTree, its !include lines resolved, then Expand), with the
// warnings of the promotion; each clause's markers read by lift.
func ExpandTree(tree *csdf.SyntaxTree, lift Lift) (*core.Diagram, []core.Warning, error) {
	if !csdf.HoldsDirectives(tree.Body) {
		d, err := Lower(tree, lift)
		if err != nil {
			return nil, nil, fmt.Errorf("coreio.ExpandTree: %w", err)
		}
		return d, nil, nil
	}
	prom, err := ReadPromotionTree(tree, lift)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ExpandTree: %w", err)
	}
	expanded, warnings, err := Expand(prom)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.ExpandTree: %w", err)
	}
	return expanded, warnings, nil
}

// Expand is the expansion csdfpromote prints for prom: core.Promote(prom)
// in its canonical order, with the warnings of the promotion.
func Expand(prom core.Promotion) (*core.Diagram, []core.Warning, error) {
	d, warnings, err := core.Promote(prom)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.Expand: %w", err)
	}
	if err := core.TypesDeclared(d); err != nil {
		return nil, nil, fmt.Errorf("coreio.Expand: %w", err)
	}
	canonical, err := Canonical(d)
	if err != nil {
		return nil, nil, fmt.Errorf("coreio.Expand: %w", err)
	}
	return canonical, warnings, nil
}

// ReadTreeJSON reads the syntax tree csdfparse prints (JSON), after a
// UTF-8 byte order mark if any; other input, such as PlantUML, is refused,
// naming csdfparse.
func ReadTreeJSON(raw []byte) (*csdf.SyntaxTree, error) {
	if !LooksLikeJSON(raw) {
		return nil, errors.New("coreio.ReadTreeJSON: want the syntax tree csdfparse prints (JSON), not PlantUML; run csdfparse on the diagram first")
	}
	tree, err := csdf.UnmarshalSyntaxTree(bytes.TrimPrefix(raw, utf8BOM))
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadTreeJSON: %w", err)
	}
	if err := csdf.CheckOneRepresentation(tree); err != nil {
		return nil, fmt.Errorf("coreio.ReadTreeJSON: %w", err)
	}
	return tree, nil
}

// LooksLikeJSON tells whether raw is JSON, such as the syntax tree
// csdfparse prints, rather than a diagram: after a UTF-8 byte order mark
// and whitespace, if any, JSON opens with "{", which no PlantUML source or
// PNG does.
func LooksLikeJSON(raw []byte) bool {
	return bytes.HasPrefix(bytes.TrimSpace(bytes.TrimPrefix(raw, utf8BOM)), []byte("{"))
}

// utf8BOM is the byte order mark an editor may write before UTF-8 text.
var utf8BOM = []byte("\xef\xbb\xbf")

// UnresolvedInclude is the refusal of the !include of path left unresolved
// in a syntax tree given to ReadPromotionTree: every reader of a diagram
// resolves its !include lines first (ResolveIncludes), so only a program
// passing a tree it did not resolve meets it.
func UnresolvedInclude(path string) error {
	return fmt.Errorf("!include %s is unresolved in the syntax tree; resolve it first (coreio.ResolveIncludes)", path)
}
