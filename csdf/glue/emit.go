package glue

import (
	"encoding/json"
	"errors"
	"fmt"
)

// Emit asks the glue for the files of the model of diagram, as csdfpromote
// -format json prints it, with the checks data checks (docs/GLUE_COMMANDS.md,
// Emitted models): each by its slash-separated path. A glue not providing
// emit is refused before it is asked; an error is a glue that answered with
// one, or did not answer.
func (c *Client) Emit(diagram, checks []byte) (map[string][]byte, error) {
	if !c.Provides("emit") {
		return nil, fmt.Errorf("glue.Client.Emit: %s", c.notProviding("emit"))
	}
	var answer struct {
		Files *map[string]string `json:"files"`
		Error *string            `json:"error"`
	}
	request := map[string]any{"op": "emit", "diagram": json.RawMessage(diagram), "checks": json.RawMessage(checks)}
	if err := c.request(request, &answer); err != nil {
		return nil, fmt.Errorf("glue.Client.Emit: %w", err)
	}
	switch {
	case answer.Error != nil:
		return nil, fmt.Errorf("glue.Client.Emit: an error: %s", *answer.Error)
	case answer.Files == nil:
		return nil, errors.New("glue.Client.Emit: the glue answered no files")
	}
	out := make(map[string][]byte, len(*answer.Files))
	for p, text := range *answer.Files {
		out[p] = []byte(text)
	}
	return out, nil
}

// notProviding says the glue does not provide service.
func (c *Client) notProviding(service string) string {
	return fmt.Sprintf("the %s glue does not provide %s", c.language, service)
}
