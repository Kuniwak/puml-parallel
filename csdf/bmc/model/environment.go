package model

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
)

// UndecidedError is functions of the environment nothing gives.
type UndecidedError struct{ Functions []string }

func (e *UndecidedError) Error() string {
	return fmt.Sprintf("nothing decides the environment's functions %s", quoted.List(e.Functions))
}
