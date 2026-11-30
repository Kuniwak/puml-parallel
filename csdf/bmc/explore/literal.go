package explore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

// literalValue is the value the literal of canonical JSON text is
// (clause.Lit): a number with a point or an exponent a float and any other
// an integer, an array a tuple, an object a map of strings.
func literalValue(text string) (*value.Value, error) {
	d := json.NewDecoder(bytes.NewReader([]byte(text)))
	d.UseNumber()
	var doc any
	if err := d.Decode(&doc); err != nil {
		return nil, fmt.Errorf("the literal %s: %w", text, err)
	}
	v, err := fromJSON(doc)
	if err != nil {
		return nil, fmt.Errorf("the literal %s: %w", text, err)
	}
	return v, nil
}

func fromJSON(doc any) (*value.Value, error) {
	switch doc := doc.(type) {
	case bool:
		return value.Bool(doc), nil
	case string:
		return value.String(doc), nil
	case json.Number:
		return number(string(doc))
	case []any:
		elems := make([]*value.Value, len(doc))
		for i, x := range doc {
			v, err := fromJSON(x)
			if err != nil {
				return nil, err
			}
			elems[i] = v
		}
		return value.Tuple(elems...), nil
	case map[string]any:
		entries := make([]value.Entry, 0, len(doc))
		for k, x := range doc {
			v, err := fromJSON(x)
			if err != nil {
				return nil, err
			}
			entries = append(entries, value.Entry{Key: value.String(k), Val: v})
		}
		return value.Map(entries...), nil
	}
	return nil, fmt.Errorf("%v is no value of a literal", doc)
}

func number(text string) (*value.Value, error) {
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, err
		}
		return value.Float(f)
	}
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, fmt.Errorf("%s is no integer", text)
	}
	return value.BigInt(i), nil
}
