package svg

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// script is the renderer a JavaScript runtime runs: main.mts, which reads
// a laid-out drawing on standard input and writes it as SVG on standard
// output by render.ts.
//
//go:embed main.mts render.ts
var script embed.FS

// ScriptEntry is the file of the script a runtime is given to run.
const ScriptEntry = "main.mts"

// WriteScript writes the script into dir and gives the path of its entry.
func WriteScript(dir string) (string, error) {
	for _, name := range []string{ScriptEntry, "render.ts"} {
		bs, err := script.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("svg.WriteScript: %w", err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), bs, 0o644); err != nil {
			return "", fmt.Errorf("svg.WriteScript: %w", err)
		}
	}
	return filepath.Join(dir, ScriptEntry), nil
}

// Render writes a laid-out drawing as SVG.
type Render func(drawing []byte) ([]byte, error)

// RenderBy is the Render of the script whose entry is entry (WriteScript
// gives it), run by the JavaScript runtime whose command line, split into
// words, is jsCmd: entry is added as its last word, the drawing is given on
// its standard input, and what it writes on its standard error goes to
// stderr.
func RenderBy(jsCmd []string, entry string, stderr io.Writer) Render {
	return func(drawing []byte) ([]byte, error) {
		var out bytes.Buffer
		cmd := exec.Command(jsCmd[0], append(jsCmd[1:], entry)...)
		cmd.Stdin = bytes.NewReader(drawing)
		cmd.Stdout = &out
		cmd.Stderr = stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("the JavaScript runtime -js-cmd names, %q, failed: %v", jsCmd[0], err)
		}
		return out.Bytes(), nil
	}
}

// WithScript writes the script into a temporary directory, calls f with
// the path of its entry, and removes the directory.
func WithScript(f func(entry string) error) error {
	dir, err := os.MkdirTemp("", "pumllayoutsvg-")
	if err != nil {
		return fmt.Errorf("svg.WithScript: %w", err)
	}
	defer os.RemoveAll(dir)
	entry, err := WriteScript(dir)
	if err != nil {
		return fmt.Errorf("svg.WithScript: %w", err)
	}
	return f(entry)
}
