// Package lift lifts a diagram's csdfir and its checks data to csdfbmcir,
// the one place the checks data enters bounded model checking: it checks
// the checks data against the diagram's signature and shrinks the diagram
// by the reductions chosen.
package lift

import (
	"bytes"
	"errors"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/bmcir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/shrink"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
)

// Lift is the csdfbmcir of the diagram's JSON raw, as csdfpromote -format
// json prints it, and the checks data data: the diagram shrunk by r,
// each reduction decided by p (shrink.Shrink), as it is when r chooses
// none. Checks data that does not fit the diagram (bmcir.Fit) is refused.
func Lift(raw []byte, data *checks.Data, r shrink.Reductions, p shrink.Properties) ([]byte, error) {
	d, err := core.ReadDiagramLenient(raw)
	if err != nil {
		return nil, err
	}
	return lift(raw, d, data, r, p)
}

// Glued is Lift of raw and data, each reduction decided by the glue of the
// diagram's language as given (gluelaunch.NewLazy), started only when a
// reduction asks it and ended before Glued returns; env and stderr are
// the glue's environment and standard error.
func Glued(raw []byte, data *checks.Data, r shrink.Reductions, given gluelaunch.GivenGlues, env func(string) string, stderr io.Writer) (out []byte, err error) {
	d, err := core.ReadDiagramLenient(raw)
	if err != nil {
		return nil, err
	}
	if err := d.RequireLanguage(); err != nil {
		return nil, err
	}
	g := gluelaunch.NewLazy(given, d.Language, data.Raw, data.NamesProperties(), env, stderr)
	defer func() { err = errors.Join(err, g.Close()) }()
	return lift(raw, d, data, r, shrink.PropertiesOf(data, g))
}

func lift(raw []byte, d *core.Diagram, data *checks.Data, r shrink.Reductions, p shrink.Properties) ([]byte, error) {
	if err := bmcir.Fit(d, data); err != nil {
		return nil, err
	}
	if !r.None() {
		var err error
		if raw, err = shrink.Shrink(raw, r, p); err != nil {
			return nil, err
		}
	}
	return bmcir.Marshal(bytes.TrimSpace(raw), data.Raw)
}
