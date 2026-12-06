package svg

import (
	"embed"
	"fmt"
	"os"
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
