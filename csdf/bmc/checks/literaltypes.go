package checks

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

// LiteralTypes are the types of d whose every value it lists and a literal
// writes, each by the canonical texts of its values: those a skeleton
// defines by their values. A type of a sample, of an on_demand_record or
// of values no literal writes is left out.
func (d *Data) LiteralTypes() map[string][]string {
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
