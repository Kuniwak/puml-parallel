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
// (toolglue.WithLift) through the glues gluesOf gives for the language of
// the page it is written in, started by inout.
func Of(prose map[string]string, gluesOf func(lang string) gluelaunch.GivenGlues, d *core.Diagram, inout *cli.ProcInout) (map[string]*web.Prose, error) {
	return web.ProseOfFiles(prose, d, func(lang string, read func(core.Lift) error) error {
		return toolglue.WithLift(gluesOf(lang), inout, read)
	})
}
