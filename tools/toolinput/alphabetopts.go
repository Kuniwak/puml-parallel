package toolinput

import (
	"bytes"
	"flag"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
)

// AlphabetRaw is -alphabet and -alphabet-tsv as given, which ReadAlphabet
// reads.
type AlphabetRaw struct {
	// List is -alphabet: semicolon-separated elements.
	List string
	// TSV is -alphabet-tsv: the path of a TSV of elements, "-" for standard
	// input, "" for none.
	TSV string
}

// TSVFromStdin says whether -alphabet-tsv is read from standard input.
func (raw *AlphabetRaw) TSVFromStdin() bool { return raw.TSV == "-" }

// DeclareAlphabetOptions declares -alphabet and -alphabet-tsv into raw, of
// the alphabet the usage calls "the alphabet" followed by of (e.g. " of
// -complement").
func DeclareAlphabetOptions(flags *flag.FlagSet, raw *AlphabetRaw, of string) {
	flags.StringVar(&raw.List, "alphabet", "", fmt.Sprintf("semicolon-separated elements of the alphabet%s, each a channel or an event with fields", of))
	flags.StringVar(&raw.TSV, "alphabet-tsv", "", fmt.Sprintf("a TSV of the elements of the alphabet%s under the header \"event\"; \"-\" for standard input", of))
}

// ReadAlphabet is the alphabet -alphabet and -alphabet-tsv give, as
// tracesamp.ParseAlphabet reads them, or tracesamp.FromDiagram when flags has
// neither given.
func ReadAlphabet(flags *flag.FlagSet, raw *AlphabetRaw, inout *cli.ProcInout) (tracesamp.AlphabetSource, error) {
	if !tools.FlagGiven(flags, "alphabet") && !tools.FlagGiven(flags, "alphabet-tsv") {
		return tracesamp.FromDiagram(), nil
	}
	var r io.Reader
	if raw.TSV != "" {
		bs, err := ReadFileOrStdin(raw.TSV, inout)
		if err != nil {
			return tracesamp.AlphabetSource{}, fmt.Errorf("read -alphabet-tsv failed: %w", err)
		}
		r = bytes.NewReader(bs)
	}
	entries, err := tracesamp.ParseAlphabet(raw.List, r)
	if err != nil {
		return tracesamp.AlphabetSource{}, err
	}
	return tracesamp.Given(entries), nil
}
