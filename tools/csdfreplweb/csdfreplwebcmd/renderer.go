package csdfreplwebcmd

import (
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
// one that runs PlantUML.
func Choose(name string, plantuml RenderSVG) RenderSVG {
	if name == RendererCSDF {
		return DrawCSDF
	}
	return plantuml
}

// DrawCSDF is the RenderSVG that draws source as csdflayout and csdflayoutsvg
// do, each !include read relative to dir; it runs no command, so argv is
// not read.
func DrawCSDF(_ []string, dir string, source []byte) ([]byte, error) {
	d, err := state.Parse("", source, state.FileIncluder(dir))
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd.DrawCSDF: %w", err)
	}
	return []byte(svg.Render(layout.Layout(d, layout.Options{}))), nil
}
