package value

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// ToLiteral is the canonical text of the literal that is v, as FromLiteral
// reads it back: a tuple an array and a map of strings an object. A value
// no literal writes, such as null, a set or a map keyed by other than
// strings, is refused.
func ToLiteral(v *Value) (string, error) {
	doc, err := toLiteral(v)
	if err != nil {
		return "", fmt.Errorf("value.ToLiteral: %w", err)
	}
	return clause.CanonicalValue(doc)
}

func toLiteral(v *Value) (any, error) {
	switch v.Kind() {
	case KindBool:
		return v.Truth(), nil
	case KindString:
		return v.Str(), nil
	case KindInt:
		return json.Number(v.String()), nil
	case KindFloat:
		return v.Float64(), nil
	case KindTuple:
		items := []any{}
		for e := range v.Elems() {
			x, err := toLiteral(e)
			if err != nil {
				return nil, err
			}
			items = append(items, x)
		}
		return items, nil
	case KindMap:
		fields := map[string]any{}
		for k, x := range v.InOrder() {
			if k.Kind() != KindString {
				return nil, fmt.Errorf("%v is keyed by %v, and a literal's object only by strings", v, k)
			}
			y, err := toLiteral(x)
			if err != nil {
				return nil, err
			}
			fields[k.Str()] = y
		}
		return fields, nil
	}
	return nil, fmt.Errorf("%v is no value of a literal", v)
}
