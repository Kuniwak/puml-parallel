package pyprotocol

import (
	"bytes"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// Exchange is what serve answers the requests, one line each, each answer
// read back as its value, in order; none when serve writes none.
func Exchange(serve func(in io.Reader, out io.Writer) error, requests ...any) ([]any, error) {
	var in strings.Builder
	for _, r := range requests {
		in.WriteString(pyvalue.Dumps(r) + "\n")
	}
	var out bytes.Buffer
	if err := serve(strings.NewReader(in.String()), &out); err != nil {
		return nil, err
	}
	answers := []any{}
	written := strings.TrimSuffix(out.String(), "\n")
	if written == "" {
		return answers, nil
	}
	for _, line := range strings.Split(written, "\n") {
		a, err := pyvalue.Loads(line)
		if err != nil {
			return nil, err
		}
		answers = append(answers, a)
	}
	return answers, nil
}

// LiftRequest is the request to lift atom in the role
// (docs/NO_BUILTIN_SYNTAX.md, Requests).
func LiftRequest(atom any, role string) *pyvalue.Object {
	return pyvalue.Obj("op", "lift", "atom", atom, "role", role)
}

// RenderRequest is the request to render form in the role with primed
// (docs/NO_BUILTIN_SYNTAX.md, Requests).
func RenderRequest(form any, role string, primed any) *pyvalue.Object {
	return pyvalue.Obj("op", "render", "form", form, "role", role, "primed", primed)
}
