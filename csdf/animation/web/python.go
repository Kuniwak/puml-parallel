package web

import (
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// DefaultPyodide is where a page suggesting values loads Pyodide from
// unless -pyodide says otherwise: a pinned release on its CDN.
const DefaultPyodide = "https://cdn.jsdelivr.net/pyodide/v0.29.5/full/"

// PythonOf is what the page's Python, Pyodide from pyodide, reads to
// suggest values with checker, or nil when checker asks nothing: the
// checks module, and every word after the module of -evaluator-module that
// names a file, such as the definitions csdfbmc.python_glue reads.
func PythonOf(checker bmc.Checker, pyodide string) (*Python, error) {
	if !checker.Asks() {
		return nil, nil
	}
	checks, err := os.ReadFile(checker.Checks)
	if err != nil {
		return nil, fmt.Errorf("web.PythonOf: cannot read the checks module: %w", err)
	}
	files := map[string][]byte{checker.Checks: checks}
	words, err := protocol.SplitCommand(checker.EvaluatorModule)
	if err != nil {
		return nil, fmt.Errorf("web.PythonOf: -evaluator-module: %w", err)
	}
	for _, word := range words[min(1, len(words)):] {
		if info, err := os.Stat(word); err != nil || !info.Mode().IsRegular() {
			continue
		}
		bs, err := os.ReadFile(word)
		if err != nil {
			return nil, fmt.Errorf("web.PythonOf: cannot read %q of -evaluator-module: %w", word, err)
		}
		files[word] = bs
	}
	return &Python{URL: pyodide, Checker: checker, Files: files}, nil
}
