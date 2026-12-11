package toolinput

import (
	"bytes"
	"errors"
	"flag"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// DeclareTraceListOption declares -traces, the TSV listing trace JSON paths
// that ReadTraceInputs reads.
func DeclareTraceListOption(flags *flag.FlagSet, list *string) {
	flags.StringVar(list, "traces", "", "a TSV listing trace JSON paths under the header \"path\", read in addition to the trace arguments; \"-\" for standard input")
}

// ReadTraceInputs reads the trace JSONs paths names and those the TSV list
// names (-traces; "" for none). Traces themselves never come from standard
// input, for two traces could not be told apart in one stream; only the
// list may, unless the diagram, diagramArg, does. A list of no path with no
// trace path gives no trace, noted on stderr; no list and no path is refused.
func ReadTraceInputs(diagramArg string, paths []string, list string, inout *cli.ProcInout) ([]FileInput, error) {
	if diagramArg == "-" && list == "-" {
		return nil, errors.New("the diagram and -traces cannot both be \"-\"")
	}
	if list != "" {
		bs, err := ReadFileOrStdin(list, inout)
		if err != nil {
			return nil, fmt.Errorf("read -traces failed: %w", err)
		}
		listed, err := tracechk.ReadTraceListTSV(bytes.NewReader(bs))
		if err != nil {
			return nil, fmt.Errorf("read -traces failed: %w", err)
		}
		paths = append(paths, listed...)
	}
	if len(paths) == 0 {
		if list != "" {
			fmt.Fprintln(inout.Stderr, "Note: no trace was given, so nothing was checked")
			return []FileInput{}, nil
		}
		return nil, errors.New("want at least one trace JSON")
	}
	traces, err := ReadFileInputs(paths)
	if err != nil {
		return nil, fmt.Errorf("validate trace arguments failed: %w", err)
	}
	return traces, nil
}
