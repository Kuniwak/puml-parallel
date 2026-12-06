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
// drawing pumllayout and pumllayoutsvg make, which needs no PlantUML (beta).
const (
	RendererPlantUML   = "plantuml"
	RendererPumlLayout = "pumllayoutsvg"
)

// Renderers are the names -renderer takes, the default first.
var Renderers = []string{RendererPlantUML, RendererPumlLayout}

// ValidateRenderer refuses a name -renderer does not take.
func ValidateRenderer(name string) error {
	if !slices.Contains(Renderers, name) {
		return fmt.Errorf("-renderer %q: want %s", name, strings.Join(Renderers, " or "))
	}
	return nil
}

// RendererUsage is the usage of -renderer.
const RendererUsage = "what draws the diagram: plantuml, the command -puml-exec gives, or pumllayoutsvg, as pumllayout and pumllayoutsvg draw it without PlantUML (beta)"

// Choose is the RenderSVG the renderer name stands for, plantuml being the
// one that runs PlantUML.
func Choose(name string, plantuml RenderSVG) RenderSVG {
	if name == RendererPumlLayout {
		return DrawPumlLayout
	}
	return plantuml
}

// DrawPumlLayout is the RenderSVG that draws source as pumllayout and pumllayoutsvg
// do, each !include read relative to dir; it runs no command, so argv is
// not read.
func DrawPumlLayout(_ []string, dir string, source []byte) ([]byte, error) {
	d, err := state.Parse("", source, state.FileIncluder(dir))
	if err != nil {
		return nil, fmt.Errorf("csdfreplwebcmd.DrawPumlLayout: %w", err)
	}
	return []byte(svg.Render(layout.Layout(d, layout.Options{}))), nil
}
