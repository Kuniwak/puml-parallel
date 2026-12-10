package checks

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

func TestReadDataRefusesMalformedData(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"no JSON", `{`, "JSON"},
		{"no object", `[]`, "object"},
		{"another version", `{"csdf-checks": 2, "types": {}}`, "csdf-checks 2"},
		{"a version true", `{"csdf-checks": true, "types": {}}`, "csdf-checks true"},
		{"a version 1.0", `{"csdf-checks": 1.0, "types": {}}`, "csdf-checks 1.0"},
		{"no version", `{"types": {}}`, "csdf-checks"},
		{"no types", `{"csdf-checks": 1}`, `"types"`},
		{"an unknown key", `{"csdf-checks": 1, "types": {}, "TYPES": {}}`, `"TYPES"`},
		{"a key twice", `{"csdf-checks": 1, "types": {}, "types": {}}`, `"types" twice`},
		{"a key twice deep", `{"csdf-checks": 1, "types": {"N": {"values": [{"tuple": [1], "tuple": [2]}]}}}`, `"tuple" twice`},
		{"a domain of another shape", `{"csdf-checks": 1, "types": {"N": [0, 1]}}`, "the type N"},
		{"a domain of two shapes", `{"csdf-checks": 1, "types": {"N": {"values": [0], "type": "M"}}}`, "the type N"},
		{"a value of no encoding", `{"csdf-checks": 1, "types": {"N": {"values": [{"no": 1}]}}}`, "the type N"},
		{"the type any", `{"csdf-checks": 1, "types": {"any": {"values": [1]}}}`, `"any"`},
		{"a reference to no type", `{"csdf-checks": 1, "types": {"R": {"type": "ID"}}}`, "no type ID"},
		{"a cycle of references", `{"csdf-checks": 1, "types": {"A": {"type": "B"}, "B": {"record": [{"name": "a", "domain": {"type": "A"}}]}}}`, "cycle: A -> B -> A"},
		{"a size true", `{"csdf-checks": 1, "types": {"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1]}, "size": true}}}}`, "size"},
		{"a negative size", `{"csdf-checks": 1, "types": {"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1]}, "size": -1}}}}`, "size"},
		{"a field of another key", `{"csdf-checks": 1, "types": {"R": {"record": [{"name": "a", "domain": {"values": [1]}, "x": 1}]}}}`, "the type R"},
		{"a field twice", `{"csdf-checks": 1, "types": {"R": {"record": [{"name": "a", "domain": {"values": [1]}}, {"name": "a", "domain": {"values": [1]}}]}}}`, "twice"},
		{"symmetric naming a type by other than a string", `{"csdf-checks": 1, "types": {}, "symmetric": [1]}`, "symmetric"},
		{"symmetric naming no type", `{"csdf-checks": 1, "types": {}, "symmetric": ["ID"]}`, "ID"},
		{"a ghost without updates", `{"csdf-checks": 1, "types": {}, "ghosts": [{"name": "g", "initial": 0}]}`, "a ghost"},
		{"a ghost twice", `{"csdf-checks": 1, "types": {}, "ghosts": [{"name": "g", "initial": 0, "updates": {}}, {"name": "g", "initial": 0, "updates": {}}]}`, "ghost g twice"},
		{"an update of no name", `{"csdf-checks": 1, "types": {}, "ghosts": [{"name": "g", "initial": 0, "updates": {"e": 1}}]}`, "ghost g on e"},
		{"an invariant of another key", `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "f", "reads": []}]}`, "an invariant"},
		{"an invariant twice", `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "i", "holds": "f"}, {"name": "i", "holds": "f"}]}`, "invariant i twice"},
		{"an environment of another value", `{"csdf-checks": 1, "types": {}, "environment": {"$_0 is open": 1}}`, "$_0 is open"},
		{"an environment of another function", `{"csdf-checks": 1, "types": {}, "environment": {"$_0 is open": {"call": "f"}}}`, "$_0 is open"},
		{"a function left to --env, which no longer exists", `{"csdf-checks": 1, "types": {}, "environment": {"$_0 is fine": null}}`,
			"the checks data's environment gives $_0 is fine null, which left it to --env; --env is removed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(c.data)

			// Execute
			_, err := ReadData(bytes.NewReader(raw))

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadData(%s) = %v, want an error naming %q", c.data, err, c.want)
			}
		})
	}
}

func TestReadDataReadsEachDomain(t *testing.T) {
	ab := Listed(value.String("a"), value.String("b"))
	cases := []struct {
		name, domain string
		want         Domain
	}{
		{"values as the protocol writes them", `{"values": [0, {"tuple": [1, "a"]}]}`, Listed(value.Int(0), value.Tuple(value.Int(1), value.String("a")))},
		{"a sample", `{"sample": {"values": ["a", "b"], "beyond": {"values": ["c"]}}}`, Sample(ab, Listed(value.String("c")))},
		{"a record, its fields in order", `{"record": [{"name": "y", "domain": {"values": [1]}}, {"name": "x", "domain": {"values": ["a", "b"]}}]}`,
			Record(Field{Name: "y", Domain: Listed(value.Int(1))}, Field{Name: "x", Domain: ab})},
		{"an on_demand_record", `{"on_demand_record": [{"name": "x", "domain": {"values": ["a", "b"]}}]}`, OnDemandRecord(Field{Name: "x", Domain: ab})},
		{"a partial_map of every size", `{"partial_map": {"keys": {"values": ["a", "b"]}, "values": {"values": [1]}, "size": null}}`, PartialMap(ab, Listed(value.Int(1)), -1)},
		{"a partial_map of at most a size", `{"partial_map": {"keys": {"values": ["a", "b"]}, "values": {"values": [1]}, "size": 1}}`, PartialMap(ab, Listed(value.Int(1)), 1)},
		{"a reference to a type", `{"record": [{"name": "id", "domain": {"type": "ID"}}]}`, Record(Field{Name: "id", Domain: ab})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(`{"csdf-checks": 1, "types": {"T": ` + c.domain + `, "ID": {"values": ["a", "b"]}}}`)

			// Execute
			d, err := ReadData(bytes.NewReader(raw))

			// Assert
			if err != nil {
				t.Fatalf("ReadData: %v", err)
			}
			if got := d.Types["T"]; !reflect.DeepEqual(got, c.want) {
				t.Errorf("the type T = %#v, want %#v", got, c.want)
			}
		})
	}
}

// tablesData is checks data of every table, naming functions.
const tablesData = `{"csdf-checks": 1, "types": {"ID": {"values": ["a"]}}, "symmetric": ["ID"],
	  "ghosts": [{"name": "total", "initial": {"tuple": [0]}, "updates": {"add": "added", "drop": "dropped"}}],
	  "invariants": [{"name": "small", "holds": "is_small"}],
	  "environment": {"$_0 is open": true, "$_0 is shut": false, "$_0 fits": {"decide": "fits"}, "f($_0)": {"apply": "f"}}}`

func TestReadDataReadsTheTablesNamingTheirFunctions(t *testing.T) {
	// Setup
	raw := []byte(tablesData)
	yes, no := true, false
	want := &Data{
		Types:      map[string]Domain{"ID": Listed(value.String("a"))},
		Symmetric:  []string{"ID"},
		Ghosts:     []DataGhost{{Name: "total", Initial: value.Tuple(value.Int(0)), Updates: map[string]string{"add": "added", "drop": "dropped"}}},
		Invariants: []DataInvariant{{Name: "small", Holds: "is_small"}},
		Environment: map[string]DataGiven{"$_0 is open": {Truth: &yes}, "$_0 is shut": {Truth: &no},
			"$_0 fits": {Decide: "fits"}, "f($_0)": {Apply: "f"}},
	}

	// Execute
	d, err := ReadData(bytes.NewReader(raw))

	// Assert
	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}
	got := *d
	got.Raw = nil
	if !reflect.DeepEqual(&got, want) {
		t.Errorf("ReadData = %#v, want %#v", &got, want)
	}
}

func TestFunctionsAreTheFunctionsTheDataNamesEachOnce(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(tablesData))
	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}

	// Execute
	fs := d.Functions()

	// Assert
	if !reflect.DeepEqual(fs, []string{"added", "dropped", "is_small", "fits", "f"}) {
		t.Errorf("Functions() = %v", fs)
	}
}

func TestReadDataKeepsTheDataAsTheChecksRequestCarriesIt(t *testing.T) {
	// Setup
	raw := "\xef\xbb\xbf" + `{"csdf-checks": 1, "types": {}}`

	// Execute
	d, err := ReadData(strings.NewReader(raw))

	// Assert
	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}
	if string(d.Raw) != `{"csdf-checks": 1, "types": {}}` {
		t.Errorf("Raw = %s", d.Raw)
	}
}

func TestIsDataTellsChecksDataFromADiagram(t *testing.T) {
	tests := map[string]struct {
		data string
		want bool
	}{
		"checks data (representative value)":  {`{"csdf-checks": 1, "types": {}}`, true},
		"checks data of another version":      {`{"csdf-checks": 2}`, true},
		"checks data after a byte order mark": {"\xef\xbb\xbf" + `{"csdf-checks": 1}`, true},
		"a diagram":                           {`{"states": [], "edges": []}`, false},
		"no JSON":                             {`{`, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			data := []byte(tt.data)

			// Execute
			got := IsData(data)

			// Assert
			if got != tt.want {
				t.Errorf("want %v, got %v", tt.want, got)
			}
		})
	}
}
