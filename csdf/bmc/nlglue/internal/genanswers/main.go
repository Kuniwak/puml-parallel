// Command genanswers writes testdata/conformance/LANGUAGE.answers, for
// each language of the natural-language glues, from what csdfbmc.nl_glue
// answers the requests of testdata/conformance/LANGUAGE.jsonl. Run it by
// go generate in csdf/bmc/nlglue.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/nlglue/internal/pyglue"
)

// usage: genanswers CONFORMANCE_DIR REPOSITORY_ROOT
func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: genanswers CONFORMANCE_DIR REPOSITORY_ROOT")
		os.Exit(2)
	}
	for _, language := range nlglue.Languages() {
		if err := generate(os.Args[1], os.Args[2], language); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}

func generate(conformance, root, language string) error {
	requests, err := os.ReadFile(filepath.Join(conformance, language+".jsonl"))
	if err != nil {
		return err
	}
	cmd := pyglue.PythonGlueCommand(root, language)
	cmd.Stdin = bytes.NewReader(requests)
	cmd.Stderr = os.Stderr
	answers, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("csdfbmc.nl_glue %s: %w", language, err)
	}
	return os.WriteFile(filepath.Join(conformance, language+".answers"), answers, 0o644)
}
