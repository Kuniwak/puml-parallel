package checks

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestReadProverTypesReadsTheTypesOfTheChecksDataOfVersionOne(t *testing.T) {
	// Setup
	raw := `{"csdf-checks": 1, "types": {"N": {"values": [0, 1]}}, "invariants": [{"name": "i", "holds": "f"}]}`

	// Execute
	types, err := ReadProverTypes(strings.NewReader(raw))

	// Assert
	if err != nil {
		t.Fatalf("ReadProverTypes: %v", err)
	}
	if want := map[string]Domain{"N": Listed(value.Int(0), value.Int(1))}; !reflect.DeepEqual(types, want) {
		t.Errorf("ReadProverTypes = %#v, want %#v", types, want)
	}
}

func TestReadProverTypesRefusesMalformedData(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"no JSON", `{`, "JSON"},
		{"another version", `{"csdf-checks": 2, "types": {}}`, "csdf-checks 2"},
		{"no version", `{"types": {}}`, "csdf-checks"},
		{"an unknown key", `{"csdf-checks": 1, "types": {}, "TYPES": {}}`, `"TYPES"`},
		{"a domain of another shape", `{"csdf-checks": 1, "types": {"N": [0]}}`, "the type N"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, err := ReadProverTypes(strings.NewReader(c.data))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadProverTypes(%s) = %v, want an error naming %q", c.data, err, c.want)
			}
		})
	}
}
