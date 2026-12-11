package pageopts

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// DeclareTscOption declares -tsc-cmd on flags, the tsc that compiles the
// scripts of a page, def by default, and answers it once flags are
// parsed: its command line split into words as csdfirbmc splits
// --evaluator (protocol.SplitCommand), which must name a command.
func DeclareTscOption(flags *flag.FlagSet, def string) func() ([]string, error) {
	line := flags.String("tsc-cmd", def, "command line of the tsc that compiles the scripts of the page from their TypeScript, given -p and --outDir; a release binary embeds them compiled and runs none")
	return func() ([]string, error) {
		words, err := protocol.SplitCommand(*line)
		if err != nil {
			return nil, fmt.Errorf("-tsc-cmd: %w", err)
		}
		if len(words) == 0 {
			return nil, errors.New("-tsc-cmd: names no command")
		}
		return words, nil
	}
}
