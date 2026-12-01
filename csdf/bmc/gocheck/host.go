package gocheck

import (
	"bytes"
	"fmt"
	"io/fs"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/inprocess"
)

// Global is the name of the global a page reads the Host of the
// WebAssembly of the Go glue by (Serve).
const Global = "csdfbmcGo"

// Result is what a command run in a Host exits with and prints.
type Result struct {
	Code   int    `json:"code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// Host is the executable of the Go glue where there are no files and no
// processes, as in a web page: it keeps the files it is given in memory
// and answers csdfbmc next on them, with its atoms and module, in its own
// process.
type Host struct {
	files  map[string][]byte
	atoms  inprocess.Atoms
	module checks.Module
}

// NewHost is the Host of atoms and module, keeping no file.
func NewHost(atoms inprocess.Atoms, module checks.Module) *Host {
	return &Host{files: map[string][]byte{}, atoms: atoms, module: module}
}

// WriteFile keeps data at path.
func (h *Host) WriteFile(path string, data []byte) { h.files[path] = data }

// Remove forgets the file at path.
func (h *Host) Remove(path string) { delete(h.files, path) }

// Run is csdfbmc next on args after next, as the executable answers it,
// reading the files kept; it refuses any other command.
func (h *Host) Run(args []string) Result {
	var stdout, stderr bytes.Buffer
	if len(args) == 0 || args[0] != "next" {
		return Result{Code: 2, Stderr: "csdfbmc: the checker answers next alone\n"}
	}
	code := mainNext(args[1:], &stdout, &stderr, h.atoms, h.module, h.readFile)
	return Result{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
}

func (h *Host) readFile(path string) ([]byte, error) {
	data, ok := h.files[path]
	if !ok {
		return nil, fmt.Errorf("open %s: %w", path, fs.ErrNotExist)
	}
	return data, nil
}
