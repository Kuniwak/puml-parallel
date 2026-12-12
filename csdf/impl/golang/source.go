package golang

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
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

// SourceOptions are what the caller of GenerateSource or
// GenerateTreeSource chooses of the program: the name of its package, and
// Main, when not nil, a function main (Options.Main).
type SourceOptions struct {
	Package string
	Main    *Main
	// Spell writes a clause as its glue spells it (Options.Spell); required.
	Spell core.Spell
}

// GenerateSource is the program of the diagram src holds (Generate), the
// expansion of a promoted one, named after it, else after its file
// (NameOfFile), with the formal twins of its files, and the warnings of
// the promotions of the diagram and of its twins, those read before an
// error too. Each clause's markers
// are read by lift.
func GenerateSource(src Source, opts SourceOptions, lift coreio.Lift) ([]byte, []core.Warning, error) {
	var warnings []core.Warning
	read := func(file string, raw []byte, base string) (*core.Diagram, error) {
		d, ws, err := ReadDiagram(file, bytes.NewReader(raw), base, lift)
		warnings = append(warnings, ws...)
		return d, err
	}
	diagram, err := read(src.Path, src.Bytes, src.Base)
	if err != nil {
		return nil, warnings, err
	}
	formal, err := readFormal(src.Formal, read)
	if err != nil {
		return nil, warnings, err
	}
	name := diagram.Name
	if name == "" {
		name = NameOfFile(src.Path)
	}
	out, err := Generate(diagram, Options{Package: opts.Package, Name: name, Formal: formal, Main: opts.Main, Spell: opts.Spell})
	return out, warnings, err
}

// GenerateTreeSource is the program of the composition tree src holds
// (GenerateTree), named after its file (NameOfFile), with the formal twin
// trees of its files. Each clause's markers are read by lift.
func GenerateTreeSource(src Source, opts SourceOptions, lift coreio.Lift) ([]byte, error) {
	expr, err := compexpr.ParseExpr(bytes.NewReader(src.Bytes))
	if err != nil {
		return nil, err
	}
	formal, err := readFormal(src.Formal, func(_ string, raw []byte, base string) (FormalTree, error) {
		tw, err := compexpr.ParseExpr(bytes.NewReader(raw))
		return FormalTree{Expr: tw, Load: coreio.FileLoader(base, lift)}, err
	})
	if err != nil {
		return nil, err
	}
	return GenerateTree(expr, coreio.FileLoader(src.Base, lift), TreeOptions{Package: opts.Package, Name: NameOfFile(src.Path), Formal: formal, Main: opts.Main, Spell: opts.Spell})
}

// ReadDiagram reads the diagram raw holds, the expansion of a promoted
// one, whose !include lines name files under base, and the warnings of the
// promotion, each clause's markers read by lift. file is the file raw was
// read from, as given, "-" for standard input.
func ReadDiagram(file string, raw io.Reader, base string, lift coreio.Lift) (*core.Diagram, []core.Warning, error) {
	return coreio.ReadExpandedBytes(file, raw, coreio.FileIncluder(base), lift)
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
// each read by read from its file, its bytes and its directory.
func readFormal[T any](files map[string]string, read func(file string, raw []byte, base string) (T, error)) (map[string]T, error) {
	out := map[string]T{}
	for lang, file := range files {
		raw, err := os.ReadFile(file)
		if err == nil {
			out[lang], err = read(file, raw, csdf.BaseDirOf(file))
		}
		if err != nil {
			return nil, fmt.Errorf("the formal twin in %s, %s: %w", lang, file, err)
		}
	}
	return out, nil
}
