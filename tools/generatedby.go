package tools

import (
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// GeneratedBy renders the command line that produced a generated diagram, so
// that the diagram name records how to reproduce it. Arguments are quoted the
// way a POSIX shell needs them, so the rendered line can be pasted back.
func GeneratedBy(command string, args []string) string {
	var sb strings.Builder
	sb.WriteString("auto-generated-by: ")
	sb.WriteString(command)
	for _, arg := range args {
		sb.WriteString(" ")
		sb.WriteString(protocol.ShellQuote(arg))
	}
	return sb.String()
}
