package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
)

// Emit asks the glue for the files of the model of diagram, as csdfpromote
// -format json prints it, with the checks data checks (docs/GLUE_COMMANDS.md,
// Emitted models), in the theory theory a proof glue writes it in, the
// glue's own for "": each by its slash-separated path inside the model's
// directory, another path refused. A glue not providing
// emit is refused before it is asked; an error is a glue that answered with
// one, or did not answer.
func (c *Client) Emit(diagram, checks []byte, theory string) (map[string][]byte, error) {
	if err := c.RequireServices("emit"); err != nil {
		return nil, fmt.Errorf("protocol.Client.Emit: %w", err)
	}
	request := map[string]any{"op": OpEmit, "diagram": json.RawMessage(diagram), "checks": json.RawMessage(checks)}
	if theory != "" {
		request["theory"] = theory
	}
	files, err := c.files(request)
	if err != nil {
		return nil, fmt.Errorf("protocol.Client.Emit: %w", err)
	}
	return files, nil
}

// ObligationRequest is an obligation a proof glue is asked to state
// (docs/PROOF_MODEL.md, Obligations): its kind, its mode for a refinement,
// "" for none, the diagrams, as csdfpromote -format json prints them, and
// the checks data.
type ObligationRequest struct {
	Kind     string
	Mode     string
	Diagrams [][]byte
	Checks   []byte
}

// Obligation asks a proof glue for the files of the theorem r states over
// the models emit writes of its diagrams, each by its slash-separated path
// inside the obligation's directory, another path refused. A glue not
// providing proof is refused before it is asked; an error is a glue that
// answered with one, or did not answer.
func (c *Client) Obligation(r ObligationRequest) (map[string][]byte, error) {
	if err := c.RequireServices("proof"); err != nil {
		return nil, fmt.Errorf("protocol.Client.Obligation: %w", err)
	}
	diagrams := make([]json.RawMessage, len(r.Diagrams))
	for i, d := range r.Diagrams {
		diagrams[i] = d
	}
	request := map[string]any{"op": OpObligation, "kind": r.Kind, "diagrams": diagrams, "checks": json.RawMessage(r.Checks)}
	if r.Mode != "" {
		request["mode"] = r.Mode
	}
	files, err := c.files(request)
	if err != nil {
		return nil, fmt.Errorf("protocol.Client.Obligation: %w", err)
	}
	return files, nil
}

// files are the files a glue answers request with, by path.
func (c *Client) files(request map[string]any) (map[string][]byte, error) {
	var answer struct {
		Files *map[string]string `json:"files"`
		Error *string            `json:"error"`
	}
	if err := c.request(request, &answer); err != nil {
		return nil, err
	}
	switch {
	case answer.Error != nil:
		return nil, fmt.Errorf("an error: %s", *answer.Error)
	case answer.Files == nil:
		return nil, errors.New("the glue answered no files")
	}
	out := make(map[string][]byte, len(*answer.Files))
	for p, text := range *answer.Files {
		if !fs.ValidPath(p) || p == "." {
			return nil, fmt.Errorf("the glue answered the file %q, not a slash-separated path inside the model's directory", p)
		}
		out[p] = []byte(text)
	}
	return out, nil
}
