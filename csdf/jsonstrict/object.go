package jsonstrict

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
)

// utf8BOM is the byte order mark an editor may write before UTF-8 text.
var utf8BOM = []byte("\xef\xbb\xbf")

// TrimBOM is raw without the byte order mark an editor may write before
// UTF-8 text, for a reader whose format allows one.
func TrimBOM(raw []byte) []byte {
	return bytes.TrimPrefix(raw, utf8BOM)
}

// Object reads raw as one JSON object of no
// key but keys, each once, which what names in errors; its values are left
// unread.
func Object(raw []byte, what string, keys []string) (map[string]json.RawMessage, error) {
	if err := RefuseDuplicateKeys(raw); err != nil {
		return nil, fmt.Errorf("%s is JSON: %w", what, err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return nil, fmt.Errorf("%s is a JSON object, not %s", what, bytes.TrimSpace(raw))
		}
		return nil, fmt.Errorf("%s is JSON: %w", what, err)
	}
	for _, k := range slices.Sorted(maps.Keys(doc)) {
		if !slices.Contains(keys, k) {
			return nil, fmt.Errorf("%s has the unknown key %q; it has %s", what, k, quoted.List(keys))
		}
	}
	return doc, nil
}

// VersionError is a version of a document other than the one read.
type VersionError struct {
	// What and Key name the document and the key of its version.
	What, Key string
	// Got is the version given, as written.
	Got string
	// Want is the version read.
	Want int
}

func (e *VersionError) Error() string {
	return fmt.Sprintf("%s is of %s %s, and this tool reads %d", e.What, e.Key, e.Got, e.Want)
}

// Version says why doc, which what names, does not say by key that it is
// of the version want: a *VersionError when it says another.
func Version(doc map[string]json.RawMessage, what, key string, want int) error {
	got, ok := doc[key]
	if !ok {
		return fmt.Errorf("%s says its version by %q", what, key)
	}
	if s := string(bytes.TrimSpace(got)); s != fmt.Sprint(want) {
		return &VersionError{What: what, Key: key, Got: s, Want: want}
	}
	return nil
}
