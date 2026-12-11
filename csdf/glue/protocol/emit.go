package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
)

// Emit asks the glue for the files of the model of diagram, as csdfpromote
// -format json prints it, with the checks data checks (docs/GLUE_COMMANDS.md,
// Emitted models): each by its slash-separated path inside the model's
// directory, another path refused. A glue not providing
// emit is refused before it is asked; an error is a glue that answered with
// one, or did not answer.
func (c *Client) Emit(diagram, checks []byte) (map[string][]byte, error) {
	if err := c.RequireServices("emit"); err != nil {
		return nil, fmt.Errorf("protocol.Client.Emit: %w", err)
	}
	var answer struct {
		Files *map[string]string `json:"files"`
		Error *string            `json:"error"`
	}
	request := map[string]any{"op": OpEmit, "diagram": json.RawMessage(diagram), "checks": json.RawMessage(checks)}
	if err := c.request(request, &answer); err != nil {
		return nil, fmt.Errorf("protocol.Client.Emit: %w", err)
	}
	switch {
	case answer.Error != nil:
		return nil, fmt.Errorf("protocol.Client.Emit: an error: %s", *answer.Error)
	case answer.Files == nil:
		return nil, errors.New("protocol.Client.Emit: the glue answered no files")
	}
	out := make(map[string][]byte, len(*answer.Files))
	for p, text := range *answer.Files {
		if !fs.ValidPath(p) || p == "." {
			return nil, fmt.Errorf("protocol.Client.Emit: the glue answered the file %q, not a slash-separated path inside the model's directory", p)
		}
		out[p] = []byte(text)
	}
	return out, nil
}
