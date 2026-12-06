package golang

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// Source is a diagram or a composition tree as read from a file: Path, the
// file, "" or "-" for standard input; Base, the directory its !include
// lines or REFER paths name files under; Bytes, its content; and Formal,
// the files of its formal twins by their languages.
type Source struct {
	Path   string
	Base   string
	Bytes  []byte
	Formal map[string]string
}

// GenerateSource is the program of the diagram src holds (Generate), the
// expansion of a promoted one, named after it, else after its file
// (NameOfFile), with the formal twins of its files; opts gives the rest.
// The warnings of the promotions are written on warn, and each clause's
// markers are read by lift.
func GenerateSource(src Source, opts Options, lift coreio.Lift, warn io.Writer) ([]byte, error) {
	read := func(raw []byte, base string) (*core.Diagram, error) { return ReadDiagram(raw, base, lift, warn) }
	diagram, err := read(src.Bytes, src.Base)
	if err != nil {
		return nil, err
	}
	if opts.Formal, err = readFormal(src.Formal, read); err != nil {
		return nil, err
	}
	opts.Name = diagram.Name
	if opts.Name == "" {
		opts.Name = NameOfFile(src.Path)
	}
	return Generate(diagram, opts)
}

// GenerateTreeSource is the program of the composition tree src holds
// (GenerateTree), named after its file (NameOfFile), with the formal twin
// trees of its files; opts gives the rest. Each clause's markers are read
// by lift.
func GenerateTreeSource(src Source, opts TreeOptions, lift coreio.Lift) ([]byte, error) {
	expr, err := csdf.ParseExpr(src.Bytes)
	if err != nil {
		return nil, err
	}
	opts.Formal, err = readFormal(src.Formal, func(raw []byte, base string) (FormalTree, error) {
		tw, err := csdf.ParseExpr(raw)
		return FormalTree{Expr: tw, Load: coreio.FileLoader(base, lift)}, err
	})
	if err != nil {
		return nil, err
	}
	opts.Name = NameOfFile(src.Path)
	return GenerateTree(expr, coreio.FileLoader(src.Base, lift), opts)
}

// ReadDiagram reads the diagram raw holds, the expansion of a promoted
// one, whose !include lines name files under base, writing the warnings of
// the promotion on warn, each clause's markers read by lift.
func ReadDiagram(raw []byte, base string, lift coreio.Lift, warn io.Writer) (*core.Diagram, error) {
	d, warnings, err := coreio.ReadExpandedBytes(raw, coreio.FileIncluder(base), lift)
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		fmt.Fprintln(warn, w)
	}
	return d, nil
}

// NameOfFile is the name of an input read from path that has none: its
// file name without its extension, System for standard input.
func NameOfFile(path string) string {
	if path == "" || path == "-" {
		return "System"
	}
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// readFormal is the formal twins in the files files, by their languages,
// each read by read from its bytes and its directory.
func readFormal[T any](files map[string]string, read func(raw []byte, base string) (T, error)) (map[string]T, error) {
	out := map[string]T{}
	for lang, file := range files {
		raw, err := os.ReadFile(file)
		if err == nil {
			out[lang], err = read(raw, csdf.BaseDirOf(file))
		}
		if err != nil {
			return nil, fmt.Errorf("the formal twin in %s, %s: %w", lang, file, err)
		}
	}
	return out, nil
}
