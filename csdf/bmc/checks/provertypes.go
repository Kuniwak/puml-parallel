package checks

import (
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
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
	doc, err := jsonstrict.Object(jsonstrict.TrimBOM(raw), "the checks data", proverDataKeys)
	if err != nil {
		return nil, err
	}
	if err := jsonstrict.Version(doc, "the checks data", "csdf-checks", ProverDataVersion); err != nil {
		var v *jsonstrict.VersionError
		if errors.As(err, &v) {
			return nil, fmt.Errorf("the checks data is of csdf-checks %s, and the obligation tools read %d until the proof glues give the types (docs/GLUE_COMMANDS.md, The obligation tools)", v.Got, v.Want)
		}
		return nil, err
	}
	types, err := ReadDomains(doc["types"])
	if err != nil {
		return nil, fmt.Errorf("reading the checks data's types: %w", err)
	}
	return types, nil
}
