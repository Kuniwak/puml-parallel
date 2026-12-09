// Command genpyunicode writes tables.go of csdf/internal/pyunicode from the
// Lean glue's tables: genpyunicode LEAN OUT, run by go generate.
package main

import (
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyunicode/pyunicodegen"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: genpyunicode LEAN OUT")
		os.Exit(1)
	}
	lean, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text, err := pyunicodegen.Tables(string(lean))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], []byte(text), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
