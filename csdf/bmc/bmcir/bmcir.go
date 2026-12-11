// Package bmcir reads csdfbmcir, the IR bounded model checking reads: a
// diagram's csdfir with the checks data checked of it.
package bmcir

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
)

// Version is the version of csdfbmcir Read reads, its "csdf-bmcir".
const Version = 1

var keys = []string{"csdf-bmcir", "diagram", "checks"}

// IR is a csdfbmcir: a diagram and the checks data of it.
type IR struct {
	Diagram *core.Diagram
	Checks  *checks.Data
}

// Read reads source as csdfbmcir, strictly: an unknown key, a key twice in
// one object, a version other than Version, and what core.ReadDiagram or
// checks.ReadData refuse of its parts are refused.
func Read(source io.Reader) (*IR, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("reading the csdfbmcir: %w", err)
	}
	doc, err := jsonstrict.Object(raw, "the csdfbmcir", keys)
	if err != nil {
		return nil, err
	}
	if err := jsonstrict.Version(doc, "the csdfbmcir", "csdf-bmcir", Version); err != nil {
		return nil, err
	}
	for _, k := range keys[1:] {
		if _, ok := doc[k]; !ok {
			return nil, fmt.Errorf("the csdfbmcir has no %q", k)
		}
	}
	d, err := core.ReadDiagram(bytes.NewReader(doc["diagram"]))
	if err != nil {
		return nil, fmt.Errorf("the csdfbmcir's diagram: %w", err)
	}
	c, err := checks.ReadData(bytes.NewReader(doc["checks"]))
	if err != nil {
		return nil, fmt.Errorf("the csdfbmcir's checks: %w", err)
	}
	return &IR{Diagram: d, Checks: c}, nil
}

// Marshal is the csdfbmcir of the csdfir diagram and the checks data
// checks, each written as given; a part that is not JSON is an error.
func Marshal(diagram, checks []byte) ([]byte, error) {
	return json.Marshal(struct {
		Version int             `json:"csdf-bmcir"`
		Diagram json.RawMessage `json:"diagram"`
		Checks  json.RawMessage `json:"checks"`
	}{Version, diagram, checks})
}
