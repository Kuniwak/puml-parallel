// Command glue runs the Isabelle glue (isabelleglue.Run) by the isabelle on
// the PATH, for the tests of isabellegluetest.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/isabelleglue"
)

func main() {
	status, err := isabelleglue.Run("isabelle", os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if errors.Is(err, isabelleglue.ErrTooManyDEFS) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	os.Exit(status)
}
