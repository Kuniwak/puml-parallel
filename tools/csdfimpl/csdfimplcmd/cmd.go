package csdfimplcmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/cli"
	"github.com/Kuniwak/puml-parallel/v9/csdf"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v9/csdf/impl/golang"
	"github.com/Kuniwak/puml-parallel/v9/version"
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

		if isTree(opts.Bytes) {
			src, err := generateTree(opts)
			if err != nil {
				return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
			}
			_, err = inout.Stdout.Write(src)
			return err
		}
		diagram, err := readDiagram(opts.Bytes, opts.Base, inout.Stderr)
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		formal := map[string]*core.Diagram{}
		for lang, file := range opts.Formal {
			bs, err := os.ReadFile(file)
			if err == nil {
				formal[lang], err = readDiagram(bs, csdf.BaseDirOf(file), inout.Stderr)
			}
			if err != nil {
				return fmt.Errorf("csdfimplcmd.NewMainFunc: -formal %s: %w", lang, err)
			}
		}
		src, err := golang.Generate(diagram, golang.Options{Package: opts.Package, Name: treeName(opts.Path), Formal: formal})
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		_, err = inout.Stdout.Write(src)
		return err
	}
}

// readDiagram reads the diagram raw holds, the expansion of a promoted
// one, whose !include lines name files under base, writing the warnings of
// the promotion on stderr.
func readDiagram(raw []byte, base string, stderr io.Writer) (*core.Diagram, error) {
	d, warnings, err := coreio.ReadExpandedBytes(raw, coreio.FileIncluder(base))
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, w)
	}
	return d, nil
}

// isTree says whether the input is a composition tree, JSON, rather than
// a diagram.
func isTree(bs []byte) bool {
	trimmed := bytes.TrimSpace(bs)
	return len(trimmed) > 0 && trimmed[0] == '{'
}

// generateTree is the program of the composition tree opts gives.
func generateTree(opts *Options) ([]byte, error) {
	expr, err := csdf.ParseExpr(opts.Bytes)
	if err != nil {
		return nil, err
	}
	formal := map[string]golang.FormalTree{}
	for lang, file := range opts.Formal {
		bs, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("-formal %s: %w", lang, err)
		}
		tw, err := csdf.ParseExpr(bs)
		if err != nil {
			return nil, fmt.Errorf("-formal %s: %w", lang, err)
		}
		formal[lang] = golang.FormalTree{Expr: tw, Load: coreio.FileLoader(csdf.BaseDirOf(file))}
	}
	return golang.GenerateTree(expr, coreio.FileLoader(opts.Base), golang.TreeOptions{Package: opts.Package, Name: treeName(opts.Path), Formal: formal})
}

// treeName is the name of the tree read from path: its file name without
// its extension, System for standard input.
func treeName(path string) string {
	if path == "" || path == "-" {
		return "System"
	}
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
