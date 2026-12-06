package tools

import (
	"fmt"
	"io"
)

// WriteWarnings writes each of warnings to w on a line of its own, in the
// order given, as "Warning: " and the warning, as a cli.Warner writes one.
func WriteWarnings[W fmt.Stringer](w io.Writer, warnings []W) {
	for _, warning := range warnings {
		fmt.Fprintf(w, "Warning: %s\n", warning)
	}
}
