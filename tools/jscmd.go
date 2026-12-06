package tools

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// DefaultJSCmd is the JavaScript runtime -js-cmd names by default.
const DefaultJSCmd = "node"

// JSCmdUsage is the usage of -js-cmd, the runtime that runs the renderer of
// a laid-out drawing, puml/svg/render.ts.
const JSCmdUsage = "command line of the JavaScript runtime that runs the renderer, given the path of its TypeScript entry as its last argument; it must run TypeScript and read node: modules, as Node (23.6 or later), \"deno run\" and \"bun run\" do"

// SplitJSCmd splits the command line -js-cmd gives into words.
func SplitJSCmd(line string) ([]string, error) {
	argv, err := glue.SplitCommand(line)
	if err != nil {
		return nil, fmt.Errorf("-js-cmd %q: %v", line, err)
	}
	return argv, nil
}
