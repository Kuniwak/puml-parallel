package proofglue

import (
	"errors"
	"os"
	"strings"
	"unicode/utf8"
)

// Prover is a proof glue's prover: Name its language, Title how it is
// named in prose, Text what its DEFS is and File a name of one.
type Prover struct {
	Name, Title, Text, File string
}

// The provers of the proof glues.
var (
	Isabelle = Prover{Name: "isabelle", Title: "Isabelle", Text: "theory text with no header", File: "defs.thy"}
	Lean     = Prover{Name: "lean", Title: "Lean", Text: "Lean text with no import", File: "defs.lean"}
)

// Provers are the provers of the proof glues, in the order csdfhelp lists
// them.
var Provers = []Prover{Isabelle, Lean}

// Definitions says what the DEFS of p's proof glue are.
func (p Prover) Definitions() string {
	return `DEFS is at most one file, ` + p.Text + `, such as ` + p.File + `,
written by the user. The glue answers prelude with it verbatim, the empty
text without it, which the tool puts after the skeleton's value type and
builtins; it does not parse it, the prover does. A name of the skeleton
begins csdf_, and val, Val and the other names of the value type and the
builtins are reserved: DEFS defines none of them. define answers an atom by
its text and a function by its call, the function of DEFS of that name
applied to the parameters; a type stays declared. DEFS that cannot be read
is refused with exit 2 before hello is answered.`
}

// ReadDEFS is the text of the DEFS at path, UTF-8, each line ending in \n
// whatever it ended in; an error is of reading it or of text that is no
// UTF-8.
func ReadDEFS(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			return "", pe.Err
		}
		return "", err
	}
	if !utf8.Valid(data) {
		return "", errors.New("it is not UTF-8")
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n"), nil
}
