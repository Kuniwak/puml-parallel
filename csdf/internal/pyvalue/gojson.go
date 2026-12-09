package pyvalue

import (
	"encoding/json"
	"strings"
)

// FromGo is the value Loads reads of v as encoding/json writes it, so that
// a value of Go types is answered as Python answers it.
func FromGo(v any) (any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return Loads(string(b))
}

// ToGo decodes v, as Dumps writes it, into dst by encoding/json, each
// number a json.Number as written where dst leaves its type open.
func ToGo(v any, dst any) error {
	dec := json.NewDecoder(strings.NewReader(Dumps(v)))
	dec.UseNumber()
	return dec.Decode(dst)
}
