// Package pageprose reads the prose versions of a diagram a page shows,
// lifting each through the glue named for its language.
package pageprose

import (
	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/web"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
)

// Of is web.ProseOfFiles of the files prose names, each lifted
// through the glue glues names for its language, started by inout.
func Of(prose map[string]string, glues toolglue.ProseGlues, d *core.Diagram, inout *cli.ProcInout) (map[string]*web.Prose, error) {
	return web.ProseOfFiles(prose, d, func(lang string, read func(core.Lift) error) error {
		g := glues[lang]
		given := gluelaunch.GivenGlues{EvaluatorModule: g.EvaluatorModule, Python: g.Python}
		if g.Evaluator != "" {
			given.Evaluators = map[string]string{lang: g.Evaluator}
		}
		return toolglue.WithLift(given, inout, read)
	})
}
