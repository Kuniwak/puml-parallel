package tools

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// WriteWarnings warns of each of warnings by w, in the order given, each
// once: a warning the same as one before it is not written again.
func WriteWarnings[W fmt.Stringer](w *cli.Warner, warnings []W) {
	for _, warning := range warnings {
		w.Warn(warning.String(), warning.String())
	}
}
