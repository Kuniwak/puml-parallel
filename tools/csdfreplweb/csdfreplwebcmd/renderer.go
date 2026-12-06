package csdfreplwebcmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/puml/layout"
	"github.com/Kuniwak/puml-parallel/v14/puml/state"
	"github.com/Kuniwak/puml-parallel/v14/puml/svg"
)

// The renderers -renderer names: PlantUML, which -puml-exec runs, and the
// drawing csdflayout and csdflayoutsvg make, which needs no PlantUML (beta).
const (
	RendererPlantUML = "plantuml"
	RendererCSDF     = "csdflayoutsvg"
)

// Renderers are the names -renderer takes, the default first.
var Renderers = []string{RendererPlantUML, RendererCSDF}

// ValidateRenderer refuses a name -renderer does not take.
func ValidateRenderer(name string) error {
	if !slices.Contains(Renderers, name) {
		return fmt.Errorf("-renderer %q: want %s", name, strings.Join(Renderers, " or "))
	}
	return nil
}

// RendererUsage is the usage of -renderer.
const RendererUsage = "what draws the diagram: plantuml, the command -puml-exec gives, or csdflayoutsvg, as csdflayout and csdflayoutsvg draw it without PlantUML (beta)"

// Choose is the RenderSVG the renderer name stands for, plantuml being the
// one that runs PlantUML and jsCmd the JavaScript runtime that runs the
// renderer of csdflayoutsvg.
func Choose(name string, plantuml RenderSVG, jsCmd []string) RenderSVG {
	if name == RendererCSDF {
		return DrawCSDF(jsCmd)
	}
	return plantuml
}

// DrawCSDF is the RenderSVG that draws source as csdflayout and csdflayoutsvg
// do, each !include read relative to dir, the drawing written by the
// JavaScript runtime jsCmd names; argv, PlantUML's command, is not read.
func DrawCSDF(jsCmd []string) RenderSVG {
	return func(_ []string, dir string, source []byte) ([]byte, error) {
		d, err := state.Parse("", source, state.FileIncluder(dir))
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.DrawCSDF: %w", err)
		}
		raw, err := json.Marshal(layout.Layout(d, layout.Options{}))
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd.DrawCSDF: %w", err)
		}
		var stderr bytes.Buffer
		drawn, err := svg.RenderBy(jsCmd, raw, &stderr)
		if err != nil {
			return nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
		}
		return drawn, nil
	}
}
