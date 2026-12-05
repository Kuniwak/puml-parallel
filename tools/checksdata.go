package tools

import (
	"fmt"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/checks"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// ReadChecksData reads the checks data of the file at path
// (docs/GLUE_COMMANDS.md, Checks data and checks code), told from a checks
// module by its content as a diagram's JSON is from its text
// (coreio.LooksLikeJSON); a checks module, which only csdfirbmc reads, is
// refused.
func ReadChecksData(path string) (*checks.Data, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !coreio.LooksLikeJSON(raw) {
		return nil, fmt.Errorf("%s is a checks module, not checks data, a JSON object; this tool reads only checks data", path)
	}
	d, err := checks.ReadData(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// LiteralTypes are the types of d whose every value it lists and a literal
// writes, each by the canonical texts of its values: those a skeleton
// defines by their values. A type of a sample, of an on_demand_record or
// of values no literal writes is left out.
func LiteralTypes(d *checks.Data) map[string][]string {
	out := map[string][]string{}
	for name, domain := range d.Types {
		values, ok := domain.Every()
		if !ok {
			continue
		}
		if texts, ok := literals(values); ok {
			out[name] = texts
		}
	}
	return out
}

func literals(values []*value.Value) ([]string, bool) {
	texts := make([]string, len(values))
	for i, v := range values {
		text, err := value.ToLiteral(v)
		if err != nil {
			return nil, false
		}
		texts[i] = text
	}
	return texts, true
}
