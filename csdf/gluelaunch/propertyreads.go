package gluelaunch

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// PropertyReads are what the updates of the ghosts and the invariants of
// the checks data data read, as the glue of the language recorded, nil
// for none, among given says (SoleClientOf): what a pass over CSDF-IR
// keeps for the properties (csdfircone, csdfirpor). Checks data of no
// ghost and no invariant asks no glue and reads nothing.
func PropertyReads(given GivenGlues, recorded *core.Language, source io.Reader, env func(string) string, stderr io.Writer) (glue.Checks, error) {
	data, err := io.ReadAll(source)
	if err != nil {
		return glue.Checks{}, fmt.Errorf("the checks data: %w", err)
	}
	parsed, err := checks.ReadData(bytes.NewReader(data))
	if err != nil {
		return glue.Checks{}, err
	}
	if len(parsed.Ghosts) == 0 && len(parsed.Invariants) == 0 {
		return glue.Checks{}, nil
	}
	c, closeGlue, err := SoleClientOf(given, recorded, env, stderr)
	if err != nil {
		return glue.Checks{}, fmt.Errorf("the checks data names updates of ghosts or invariants, whose reads only their glue tells: %w", err)
	}
	code, err := c.ChecksCode(data)
	if err != nil {
		return glue.Checks{}, errors.Join(err, closeGlue())
	}
	return code, closeGlue()
}
