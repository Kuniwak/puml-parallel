package shrink

import (
	"errors"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// ErrUnasked is Unasked's answer.
var ErrUnasked = errors.New("asked what no chosen reduction needs")

// Unasked answers ErrUnasked: what Properties gives of a question no
// reduction chosen may ask.
func Unasked() (glue.Checks, error) { return glue.Checks{}, ErrUnasked }

// NoProperty answers checks of no property, which read nothing.
func NoProperty() (glue.Checks, error) { return glue.Checks{}, nil }
