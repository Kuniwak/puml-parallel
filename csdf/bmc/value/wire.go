package value

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// FromWire is the value that data, a value in the evaluator protocol's
// tagged JSON encoding (csdfbmc/protocol.py), encodes. A number with a
// point or an exponent is a float and any other an integer, of any size.
func FromWire(data []byte) (*Value, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var w any
	if err := d.Decode(&w); err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	v, err := fromJSON(w)
	if err != nil {
		return nil, fmt.Errorf("value.FromWire: %w", err)
	}
	return v, nil
}

func fromJSON(w any) (*Value, error) {
	switch w := w.(type) {
	case nil:
		return Null, nil
	case bool:
		return Bool(w), nil
	case string:
		return String(w), nil
	case json.Number:
		return number(string(w))
	}
	return nil, fmt.Errorf("%v is not a value in the tagged encoding", w)
}

// number is the integer or the float the JSON number text spells.
func number(text string) (*Value, error) {
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("%s is not a finite float", text)
		}
		return Float(f), nil
	}
	i, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil, fmt.Errorf("%s is not an integer", text)
	}
	return BigInt(i), nil
}
