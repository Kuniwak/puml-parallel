// Package bmcir reads csdfbmcir, the IR bounded model checking reads: a
// diagram's csdfir with the checks data checked of it.
package bmcir

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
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
	if err := jsonstrict.RefuseDuplicateKeys(raw); err != nil {
		return nil, fmt.Errorf("the csdfbmcir is JSON: %w", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return nil, fmt.Errorf("the csdfbmcir is a JSON object, not %s", bytes.TrimSpace(raw))
		}
		return nil, fmt.Errorf("the csdfbmcir is JSON: %w", err)
	}
	names := make([]string, 0, len(doc))
	for k := range doc {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if !slices.Contains(keys, k) {
			return nil, fmt.Errorf("the csdfbmcir has the unknown key %q; it has %s", k, quoted.List(keys))
		}
	}
	version, ok := doc["csdf-bmcir"]
	if !ok {
		return nil, errors.New(`the csdfbmcir says its version by "csdf-bmcir"`)
	}
	if string(bytes.TrimSpace(version)) != fmt.Sprint(Version) {
		return nil, fmt.Errorf("the csdfbmcir is of csdf-bmcir %s, and this tool reads %d", bytes.TrimSpace(version), Version)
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
