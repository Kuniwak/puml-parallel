package golang

import (
	"errors"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/golang/markers"
)

// goLift reads the Go glue's markers of the examples, which record go.
var goLift = markers.LiftRecorded(core.LiftReading(func(clause.And, core.Role, *core.Language) (clause.And, error) {
	return clause.And{}, errors.New("an example records a language other than go")
}))
