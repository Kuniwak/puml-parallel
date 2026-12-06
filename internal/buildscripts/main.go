// Command buildscripts compiles the scripts of the web pages from their
// TypeScript by the tsc -tsc-cmd names, and writes into the directory -o
// names, emptied first but for its .gitignore, those of each page, a page
// of csdfreplweb (web.ScriptSources) and a tutorial
// (tutorial.ScriptSources), under the digest of their sources
// (scriptload.SourcesDigest). A release runs it before building csdfreplweb
// and csdftutor with the embedscripts tag, which embeds what it writes into
// csdf/animation/web/scriptload/embedded.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/scriptload"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web/tutorial"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

func main() {
	out, tscCmd, err := options(os.Args[1:])
	if err == nil {
		err = run(out, tscCmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "buildscripts:", err)
		os.Exit(1)
	}
}

// options are the directory -o names and the tsc -tsc-cmd names
// (tools.DeclareTscOption), the work tree's by default, of args.
func options(args []string) (string, []string, error) {
	flags := flag.NewFlagSet("buildscripts", flag.ContinueOnError)
	out := flags.String("o", filepath.Join("csdf", "animation", "web", "scriptload", "embedded"), "directory to write the scripts into")
	tsc := tools.DeclareTscOption(flags, filepath.Join("node_modules", ".bin", "tsc"))
	if err := flags.Parse(args); err != nil {
		return "", nil, err
	}
	tscCmd, err := tsc()
	return *out, tscCmd, err
}

func run(out string, tscCmd []string) error {
	if err := empty(out); err != nil {
		return err
	}
	for _, sources := range [][]fs.FS{{web.ScriptSources()}, tutorial.ScriptSources()} {
		scripts, err := scriptload.Tsc{Cmd: tscCmd, Sources: sources}.Source()()
		if err != nil {
			return err
		}
		digest, err := scriptload.SourcesDigest(sources...)
		if err != nil {
			return err
		}
		if err := scriptload.Write(scripts, filepath.Join(out, digest)); err != nil {
			return err
		}
	}
	return nil
}

// empty removes what dir holds but its .gitignore, so that no script
// written before is embedded.
func empty(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, e := range entries {
		if e.Name() == ".gitignore" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}
