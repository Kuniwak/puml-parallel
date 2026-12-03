package csdfimplcmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/impl/golang"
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

		generate := generateDiagram
		if opts.Tree {
			generate = generateTree
		}
		var src []byte
		err := tools.WithLift(opts.Glue, inout, func(lift coreio.Lift) error {
			var err error
			src, err = generate(opts, lift, inout.Stderr)
			return err
		})
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		_, err = inout.Stdout.Write(src)
		return err
	}
}

// generateDiagram is the program of the diagram opts gives, named after
// it, else after its file, writing the warnings of its promotion and its
// twins' on stderr, each clause's markers read by lift.
func generateDiagram(opts *Options, lift coreio.Lift, stderr io.Writer) ([]byte, error) {
	read := func(raw []byte, base string) (*core.Diagram, error) { return readDiagram(raw, base, lift, stderr) }
	diagram, err := read(opts.Bytes, opts.Base)
	if err != nil {
		return nil, err
	}
	formal, err := readFormal(opts.Formal, read)
	if err != nil {
		return nil, err
	}
	name := diagram.Name
	if name == "" {
		name = fileName(opts.Path)
	}
	return golang.Generate(diagram, golang.Options{Package: opts.Package, Name: name, Formal: formal, Main: mainOf(opts)})
}

// readDiagram reads the diagram raw holds, the expansion of a promoted
// one, whose !include lines name files under base, writing the warnings of
// the promotion on stderr, each clause's markers read by lift.
func readDiagram(raw []byte, base string, lift coreio.Lift, stderr io.Writer) (*core.Diagram, error) {
	d, warnings, err := coreio.ReadExpandedBytes(raw, coreio.FileIncluder(base), lift)
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, w)
	}
	return d, nil
}

// generateTree is the program of the composition tree opts gives, named
// after its file, each clause's markers read by lift.
func generateTree(opts *Options, lift coreio.Lift, _ io.Writer) ([]byte, error) {
	expr, err := csdf.ParseExpr(opts.Bytes)
	if err != nil {
		return nil, err
	}
	formal, err := readFormal(opts.Formal, func(raw []byte, base string) (golang.FormalTree, error) {
		tw, err := csdf.ParseExpr(raw)
		return golang.FormalTree{Expr: tw, Load: coreio.FileLoader(base, lift)}, err
	})
	if err != nil {
		return nil, err
	}
	return golang.GenerateTree(expr, coreio.FileLoader(opts.Base, lift), golang.TreeOptions{Package: opts.Package, Name: fileName(opts.Path), Formal: formal, Main: mainOf(opts)})
}

// mainOf is the function main opts asks for, nil when none.
func mainOf(opts *Options) *golang.Main {
	if !opts.Main {
		return nil
	}
	return &golang.Main{Outputs: opts.Outputs}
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
			return nil, fmt.Errorf("-formal %s: %w", lang, err)
		}
	}
	return out, nil
}

// fileName is the name of the input read from path, a tree or a diagram
// that has none: its file name without its extension, System for standard
// input.
func fileName(path string) string {
	if path == "" || path == "-" {
		return "System"
	}
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
