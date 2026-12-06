// Command buildscripts compiles the scripts of the web pages from their
// TypeScript by the tsc -tsc-cmd names, and writes them into the directory
// -o names: those of a tutorial (csdftutorcmd.ScriptSources), which hold
// those of a page of csdfreplweb (web.ScriptSources). A release runs it before building
// csdfreplweb and csdftutor with the embedscripts tag, which embeds what it
// writes into csdf/animation/web/scriptload/embedded.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdftutor/csdftutorcmd"
)

func main() {
	out := flag.String("o", filepath.Join("csdf", "animation", "web", "scriptload", "embedded"), "directory to write the scripts into")
	tscCmd := flag.String("tsc-cmd", filepath.Join("node_modules", ".bin", "tsc"), "command line of the tsc that compiles the scripts")
	flag.Parse()
	argv, err := glue.SplitCommand(*tscCmd)
	if err == nil {
		err = run(*out, argv)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "buildscripts:", err)
		os.Exit(1)
	}
}

func run(out string, tscCmd []string) error {
	scripts, err := scriptload.Tsc{Cmd: tscCmd, Sources: csdftutorcmd.ScriptSources()}.Source()()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(scripts, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		bs, err := fs.ReadFile(scripts, path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(out, path), bs, 0o644)
	})
}
