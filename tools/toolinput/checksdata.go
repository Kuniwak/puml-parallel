package toolinput

import (
	"bytes"
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// ReadChecksData reads the checks data of the file at path
// (docs/GLUE_COMMANDS.md, Checks data and checks code), told from a checks
// module by its content as a diagram's JSON is from its text
// (coreio.LooksLikeJSON); a checks module, which only csdfirbmc reads, is
// refused.
func ReadChecksData(path string) (*checks.Data, error) {
	raw, err := readChecksFile(path)
	if err != nil {
		return nil, err
	}
	d, err := checks.ReadData(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// ReadProverTypes reads the types of the checks data of the file at path
// that the obligation tools read (checks.ReadProverTypes), a checks
// module refused as ReadChecksData refuses it.
func ReadProverTypes(path string) (map[string]checks.Domain, error) {
	raw, err := readChecksFile(path)
	if err != nil {
		return nil, err
	}
	types, err := checks.ReadProverTypes(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return types, nil
}

// readChecksFile is the content of the file at path, refused when it is a
// checks module, not checks data, a JSON object.
func readChecksFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !coreio.LooksLikeJSON(raw) {
		return nil, fmt.Errorf("%s is a checks module, not checks data, a JSON object; this tool reads only checks data", path)
	}
	return raw, nil
}
