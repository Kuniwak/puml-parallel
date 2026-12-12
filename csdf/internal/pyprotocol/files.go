package pyprotocol

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/internal/pyvalue"
)

// OptionalString is the string field name of r, def when r has none; a
// field not a string is a malformed request.
func OptionalString(r *pyvalue.Object, name, def string) (string, error) {
	v, ok := r.Get(name)
	if !ok {
		return def, nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("malformed request: %s", pyvalue.Dumps(r))
	}
	return s, nil
}

// FilesAnswer is the answer of files by name, {"files": ...}, or, when
// err is not nil, the error answered, {"error": ...}.
func FilesAnswer(files map[string]string, err error) (*pyvalue.Object, error) {
	if err != nil {
		return pyvalue.Obj("error", err.Error()), nil
	}
	answer := &pyvalue.Object{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		answer.Set(name, files[name])
	}
	return pyvalue.Obj("files", answer), nil
}
