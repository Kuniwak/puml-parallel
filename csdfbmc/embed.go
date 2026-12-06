package csdfbmc

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Sources is the Python package itself, embedded so that the csdfbmc binary
// of a release carries the checker and needs nothing from a checkout.
//
//go:embed __init__.py __main__.py checkpoint.py checks.py checks_data.py checks_requests.py cli.py cone.py construct_table.py counter.py csdfbuiltin.py determine.py environment.py explore.py formal.py formula.py inprocess.py lifting.py meaning.py model.py next.py nl_glue.py parallel.py por.py product.py progress.py protocol.py prover_glue.py prover_markers.py python_boundaries.py python_glue.py python_markers.py randomwalk.py serve.py shapes.py stopping.py symmetry.py values.py constructs/constructs.json constructs/languages.json messages/messages.json
var Sources embed.FS

// Files are the names, in Sources and in lexical order, of every file of
// the package: its Python, the tables of the constructs it reads and the
// texts the glues give alike (messages/messages.json), all
// that Sources embeds.
func Files() ([]string, error) {
	var names []string
	err := fs.WalkDir(Sources, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		names = append(names, name)
		return nil
	})
	return names, err
}

// Materialize writes the Python package under root, in a directory named by
// a hash of its contents, and returns the directory to put on PYTHONPATH.
// Writing happens once per content hash: a second call finds the directory
// and returns it, and two binaries with different sources never share one.
// The write is a rename of a finished temporary directory, so a reader never
// sees a half-written package.
func Materialize(root string) (string, error) {
	names, err := Files()
	if err != nil {
		return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
	}

	h := sha256.New()
	for _, name := range names {
		bs, err := Sources.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
		}
		fmt.Fprintf(h, "%s\x00%d\x00", name, len(bs))
		h.Write(bs)
	}
	dir := filepath.Join(root, "csdfbmc", hex.EncodeToString(h.Sum(nil))[:16])
	if _, err := os.Stat(filepath.Join(dir, "csdfbmc", "__init__.py")); err == nil {
		return dir, nil
	}

	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".tmp-")
	if err != nil {
		return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
	}
	pkg := filepath.Join(tmp, "csdfbmc")
	if err := os.Mkdir(pkg, 0o755); err != nil {
		return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
	}
	for _, name := range names {
		bs, _ := Sources.ReadFile(name)
		if err := os.MkdirAll(filepath.Dir(filepath.Join(pkg, name)), 0o755); err != nil {
			os.RemoveAll(tmp)
			return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
		}
		if err := os.WriteFile(filepath.Join(pkg, name), bs, 0o644); err != nil {
			os.RemoveAll(tmp)
			return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
		}
	}
	if err := os.Rename(tmp, dir); err != nil {
		os.RemoveAll(tmp)
		// Another process may have finished first; its copy is the same.
		if _, statErr := os.Stat(filepath.Join(dir, "csdfbmc", "__init__.py")); statErr == nil {
			return dir, nil
		}
		return "", fmt.Errorf("csdfbmc.Materialize: %w", err)
	}
	return dir, nil
}

// bootstrap puts the materialized directory on sys.path and runs a module of
// the package as "python -m" would. It is a -c program rather than PYTHONPATH
// because the interpreter runs with -E, which ignores PYTHON* variables so
// that the user's environment cannot change what the checker imports.
const bootstrap = `import sys, runpy; sys.path.insert(0, sys.argv.pop(1)); runpy.run_module(sys.argv.pop(1), run_name="__main__", alter_sys=True)`

// The modules the launcher runs: the checker, what a REPL asks at a value
// prompt, the shapes the formal clauses reveal, and a glue module run as a
// command.
const (
	ModuleCheck  = "csdfbmc"
	ModuleNext   = "csdfbmc.next"
	ModuleShapes = "csdfbmc.shapes"
	ModuleServe  = "csdfbmc.serve"
)

// PythonArgs returns the arguments that run the checker in dir with args, to
// be passed to a python3 executable: no environment variables (-E), no user
// site (-s), no bytecode written next to the sources (-B).
func PythonArgs(dir string, args ...string) []string {
	return ModuleArgs(dir, ModuleCheck, args...)
}

// ModuleArgs is PythonArgs for the given module of the package.
func ModuleArgs(dir, module string, args ...string) []string {
	return append([]string{"-E", "-s", "-B", "-c", bootstrap, dir, module}, args...)
}
