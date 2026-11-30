package csdfimplcmd

import (
	"bytes"
	"fmt"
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
		diagram, err := coreio.ReadBytes(opts.Bytes)
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		formal := map[string]*core.Diagram{}
		for lang, file := range opts.Formal {
			if formal[lang], err = coreio.Load(file); err != nil {
				return fmt.Errorf("csdfimplcmd.NewMainFunc: -formal %s: %w", lang, err)
			}
		}
		src, err := golang.Generate(diagram, golang.Options{Package: opts.Package, Formal: formal})
		if err != nil {
			return fmt.Errorf("csdfimplcmd.NewMainFunc: %w", err)
		}
		_, err = inout.Stdout.Write(src)
		return err
	}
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
