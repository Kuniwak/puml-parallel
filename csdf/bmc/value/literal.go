package value

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v13/csdf/clause"
)

// FromLiteral is the value the literal l is (docs/CLAUSE_DESIGN.md,
// Literals): a number with a point or an exponent a float and any other an
// integer, an array a tuple, an object a map of strings.
func FromLiteral(l clause.Lit) (*Value, error) {
	doc, err := l.Decode()
	if err != nil {
		return nil, fmt.Errorf("value.FromLiteral: %w", err)
	}
	v, err := fromLiteral(doc)
	if err != nil {
		return nil, fmt.Errorf("value.FromLiteral: %s: %w", l.Text, err)
	}
	return v, nil
}

func fromLiteral(doc any) (*Value, error) {
	switch doc := doc.(type) {
	case bool:
		return Bool(doc), nil
	case string:
		return String(doc), nil
	case json.Number:
		if clause.IsFloatText(string(doc)) {
			f, err := strconv.ParseFloat(string(doc), 64)
			if err != nil {
				return nil, err
			}
			return Float(f)
		}
		i, ok := new(big.Int).SetString(string(doc), 10)
		if !ok {
			return nil, fmt.Errorf("%s is no integer", doc)
		}
		return BigInt(i), nil
	case []any:
		elems := make([]*Value, len(doc))
		for i, x := range doc {
			v, err := fromLiteral(x)
			if err != nil {
				return nil, err
			}
			elems[i] = v
		}
		return Tuple(elems...), nil
	case map[string]any:
		entries := make([]Entry, 0, len(doc))
		for k, x := range doc {
			v, err := fromLiteral(x)
			if err != nil {
				return nil, err
			}
			entries = append(entries, Entry{Key: String(k), Val: v})
		}
		return Map(entries...), nil
	}
	return nil, fmt.Errorf("%v is no value of a literal", doc)
}
