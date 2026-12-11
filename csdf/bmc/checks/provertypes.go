package checks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
)

// ProverDataVersion is the version of the checks data the obligation
// tools read until docs/PROOF_MODEL.md step 2 (#529): its types give each
// type a DOMAIN (docs/GLUE_COMMANDS.md, The obligation tools).
const ProverDataVersion = 1

var proverDataKeys = []string{"csdf-checks", "types", "symmetric", "ghosts", "invariants", "environment"}

// ReadProverTypes reads the types of the checks data of csdf-checks
// ProverDataVersion source holds, strictly: an unknown key, a key twice
// in one object, another version and what ReadDomains refuses of its types
// are refused; nothing else of the data is read.
func ReadProverTypes(source io.Reader) (map[string]Domain, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("reading the checks data: %w", err)
	}
	raw = bytes.TrimPrefix(raw, utf8BOM)
	if err := jsonstrict.RefuseDuplicateKeys(raw); err != nil {
		return nil, fmt.Errorf("the checks data is JSON: %w", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("the checks data is a JSON object: %w", err)
	}
	for _, k := range sortedKeys(doc) {
		if !slices.Contains(proverDataKeys, k) {
			return nil, fmt.Errorf("the checks data has the unknown key %q; it has %s", k, quoted.List(proverDataKeys))
		}
	}
	version, ok := doc["csdf-checks"]
	if !ok {
		return nil, errors.New(`the checks data says its version by "csdf-checks"`)
	}
	if string(bytes.TrimSpace(version)) != fmt.Sprint(ProverDataVersion) {
		return nil, fmt.Errorf("the checks data is of csdf-checks %s, and the obligation tools read %d until the proof glues give the types (docs/GLUE_COMMANDS.md, The obligation tools)", bytes.TrimSpace(version), ProverDataVersion)
	}
	types, err := ReadDomains(doc["types"])
	if err != nil {
		return nil, fmt.Errorf("reading the checks data's types: %w", err)
	}
	return types, nil
}
