package glue

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// DefineRequest asks a proof glue for the definition of a constant of an
// obligation skeleton (docs/GLUE_CAPABILITIES.md, Proving with atoms):
// exactly one of Atom, Function and Type is the entity defined, Name the
// constant the skeleton declares, and Params the names of its parameters.
// Target, when set, is the prover the definition is for.
type DefineRequest struct {
	Target   string           `json:"target,omitempty"`
	Atom     *clause.AtomWire `json:"atom,omitempty"`
	Function string           `json:"function,omitempty"`
	Type     string           `json:"type,omitempty"`
	Name     string           `json:"name"`
	Params   []string         `json:"params"`
}

// Define returns the text the glue defines the constant r names by, or nil
// when the glue leaves it uninterpreted; an error is a glue that answered
// with one, or did not answer.
func (c *Client) Define(r DefineRequest) (*string, error) {
	request := struct {
		Op string `json:"op"`
		DefineRequest
	}{Op: "define", DefineRequest: r}
	var answer struct {
		Definition json.RawMessage `json:"definition"`
		Error      *string         `json:"error"`
	}
	if err := c.request(request, &answer); err != nil {
		return nil, fmt.Errorf("glue.Client.Define: %s: %w", r.Name, err)
	}
	switch {
	case answer.Error != nil:
		return nil, fmt.Errorf("glue.Client.Define: %s: an error: %s", r.Name, *answer.Error)
	case answer.Definition == nil:
		return nil, fmt.Errorf("glue.Client.Define: %s: the answer to define says neither a definition nor an error", r.Name)
	case string(answer.Definition) == "null":
		return nil, nil
	}
	var text string
	if err := json.Unmarshal(answer.Definition, &text); err != nil {
		return nil, fmt.Errorf("glue.Client.Define: %s: the definition is no text: %w", r.Name, err)
	}
	return &text, nil
}

// Prelude returns the text a proof glue gives to be put before the
// skeleton's declarations, after its value type and builtins
// (docs/GLUE_COMMANDS.md, Proof definitions): its DEFS verbatim, or the
// empty text. An error is a glue that answered with one, or did not answer.
func (c *Client) Prelude() (string, error) {
	var answer struct {
		Text  *string `json:"text"`
		Error *string `json:"error"`
	}
	if err := c.request(struct {
		Op string `json:"op"`
	}{Op: "prelude"}, &answer); err != nil {
		return "", fmt.Errorf("glue.Client.Prelude: %w", err)
	}
	switch {
	case answer.Error != nil:
		return "", fmt.Errorf("glue.Client.Prelude: an error: %s", *answer.Error)
	case answer.Text == nil:
		return "", fmt.Errorf("glue.Client.Prelude: the answer to prelude says neither a text nor an error")
	}
	return *answer.Text, nil
}
