package checks

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestReadDataRefusesMalformedData(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"no JSON", `{`, "JSON"},
		{"no object", `[]`, "object"},
		{"another version", `{"csdf-checks": 1, "types": {}}`, "csdf-checks 1"},
		{"a version true", `{"csdf-checks": true, "types": {}}`, "csdf-checks true"},
		{"a version 2.0", `{"csdf-checks": 2.0, "types": {}}`, "csdf-checks 2.0"},
		{"no version", `{"types": {}}`, "csdf-checks"},
		{"no types", `{"csdf-checks": 2}`, `"types"`},
		{"an unknown key", `{"csdf-checks": 2, "types": {}, "TYPES": {}}`, `"TYPES"`},
		{"a key twice", `{"csdf-checks": 2, "types": {}, "types": {}}`, `"types" twice`},
		{"a type given its values", `{"csdf-checks": 2, "types": {"N": {"values": [0, 1]}}}`, "the type N"},
		{"the type any", `{"csdf-checks": 2, "types": {"any": "Any"}}`, `"any"`},
		{"symmetric naming a type by other than a string", `{"csdf-checks": 2, "types": {}, "symmetric": [1]}`, "symmetric"},
		{"symmetric naming no type", `{"csdf-checks": 2, "types": {}, "symmetric": ["ID"]}`, "ID"},
		{"a ghost without updates", `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Zero"}]}`, "a ghost"},
		{"a ghost's initial value given as a value", `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": 0, "updates": {}}]}`, "initial value of the ghost g"},
		{"a ghost twice", `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Zero", "updates": {}}, {"name": "g", "initial": "Zero", "updates": {}}]}`, "ghost g twice"},
		{"an update of no name", `{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Zero", "updates": {"e": 1}}]}`, "ghost g on e"},
		{"an invariant of another key", `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "f", "reads": []}]}`, "an invariant"},
		{"an invariant twice", `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "i", "holds": "f"}, {"name": "i", "holds": "f"}]}`, "invariant i twice"},
		{"an environment of another value", `{"csdf-checks": 2, "types": {}, "environment": {"$_0 is open": 1}}`, "$_0 is open"},
		{"an environment of another function", `{"csdf-checks": 2, "types": {}, "environment": {"$_0 is open": {"call": "f"}}}`, "$_0 is open"},
		{"a function given null", `{"csdf-checks": 2, "types": {}, "environment": {"$_0 is fine": null}}`,
			"the checks data's environment gives $_0 is fine null; give it true, false"},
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

func TestReadDomainsRefusesMalformedDomains(t *testing.T) {
	cases := []struct {
		name, types, want string
	}{
		{"no object", `[]`, "object"},
		{"a key twice deep", `{"N": {"values": [{"tuple": [1], "tuple": [2]}]}}`, `"tuple" twice`},
		{"a domain of another shape", `{"N": [0, 1]}`, "the type N"},
		{"a domain of two shapes", `{"N": {"values": [0], "type": "M"}}`, "the type N"},
		{"a value of no encoding", `{"N": {"values": [{"no": 1}]}}`, "the type N"},
		{"the type any", `{"any": {"values": [1]}}`, `"any"`},
		{"a reference to no type", `{"R": {"type": "ID"}}`, "no type ID"},
		{"a cycle of references", `{"A": {"type": "B"}, "B": {"record": [{"name": "a", "domain": {"type": "A"}}]}}`, "cycle: A -> B -> A"},
		{"a size true", `{"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1]}, "size": true}}}`, "size"},
		{"a negative size", `{"M": {"partial_map": {"keys": {"values": ["k"]}, "values": {"values": [1]}, "size": -1}}}`, "size"},
		{"a field of another key", `{"R": {"record": [{"name": "a", "domain": {"values": [1]}, "x": 1}]}}`, "the type R"},
		{"a field twice", `{"R": {"record": [{"name": "a", "domain": {"values": [1]}}, {"name": "a", "domain": {"values": [1]}}]}}`, "twice"},
		{"a sample of nothing beyond", `{"N": {"sample": {"values": [1], "beyond": {"values": []}}}}`, "beyond"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(c.types)

			// Execute
			_, err := ReadDomains(raw)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ReadDomains(%s) = %v, want an error naming %q", c.types, err, c.want)
			}
		})
	}
}

// domainCases are each DOMAIN and the domain it is.
func domainCases() []struct {
	name, domain string
	want         Domain
} {
	ab := Listed(value.String("a"), value.String("b"))
	return []struct {
		name, domain string
		want         Domain
	}{
		{"values as the protocol writes them", `{"values":[0,{"tuple":[1,"a"]}]}`, Listed(value.Int(0), value.Tuple(value.Int(1), value.String("a")))},
		{"a sample", `{"sample":{"values":["a","b"],"beyond":{"values":["c"]}}}`, Sample(ab, Listed(value.String("c")))},
		{"a record, its fields in order", `{"record":[{"name":"y","domain":{"values":[1]}},{"name":"x","domain":{"values":["a","b"]}}]}`,
			Record(Field{Name: "y", Domain: Listed(value.Int(1))}, Field{Name: "x", Domain: ab})},
		{"an on_demand_record", `{"on_demand_record":[{"name":"x","domain":{"values":["a","b"]}}]}`, OnDemandRecord(Field{Name: "x", Domain: ab})},
		{"a partial_map of every size", `{"partial_map":{"keys":{"values":["a","b"]},"values":{"values":[1]},"size":null}}`, PartialMap(ab, Listed(value.Int(1)), -1)},
		{"a partial_map of at most a size", `{"partial_map":{"keys":{"values":["a","b"]},"values":{"values":[1]},"size":1}}`, PartialMap(ab, Listed(value.Int(1)), 1)},
	}
}

func TestReadDomainsReadsEachDomain(t *testing.T) {
	cases := append(domainCases(), struct {
		name, domain string
		want         Domain
	}{"a reference to a type", `{"record": [{"name": "id", "domain": {"type": "ID"}}]}`, Record(Field{Name: "id", Domain: Listed(value.String("a"), value.String("b"))})})
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			raw := []byte(`{"T": ` + c.domain + `, "ID": {"values": ["a", "b"]}}`)

			// Execute
			types, err := ReadDomains(raw)

			// Assert
			if err != nil {
				t.Fatalf("ReadDomains: %v", err)
			}
			if got := types["T"]; !reflect.DeepEqual(got, c.want) {
				t.Errorf("the type T = %#v, want %#v", got, c.want)
			}
		})
	}
}

func TestADomainIsWrittenAsTheDomainReadBackAsIt(t *testing.T) {
	for _, c := range domainCases() {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			got, err := json.Marshal(c.want)

			// Assert
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			if string(got) != c.domain {
				t.Errorf("json.Marshal = %s, want %s", got, c.domain)
			}
		})
	}
}

// tablesData is checks data of every table, naming functions.
const tablesData = `{"csdf-checks": 2, "types": {"ID": "Ids"}, "symmetric": ["ID"],
	  "ghosts": [{"name": "total", "initial": "nothing", "updates": {"add": "added", "drop": "dropped"}}],
	  "invariants": [{"name": "small", "holds": "is_small"}],
	  "environment": {"$_0 is open": true, "$_0 is shut": false, "$_0 fits": {"decide": "fits"}, "f($_0)": {"apply": "f"}}}`

func TestReadDataReadsTheTablesNamingTheirFunctions(t *testing.T) {
	// Setup
	raw := []byte(tablesData)
	yes, no := true, false
	want := &Data{
		Types:      map[string]string{"ID": "Ids"},
		Symmetric:  []string{"ID"},
		Ghosts:     []DataGhost{{Name: "total", Initial: "nothing", Updates: map[string]string{"add": "added", "drop": "dropped"}}},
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
	fs, code := d.Functions(), d.Code()

	// Assert
	if !reflect.DeepEqual(fs, []string{"Ids", "nothing", "added", "dropped", "is_small", "fits", "f"}) {
		t.Errorf("Functions() = %v", fs)
	}
	if !reflect.DeepEqual(code, []string{"added", "dropped", "is_small", "fits", "f"}) {
		t.Errorf("Code() = %v", code)
	}
}

func TestReadDataKeepsTheDataAsTheChecksRequestCarriesIt(t *testing.T) {
	// Setup
	raw := "\xef\xbb\xbf" + `{"csdf-checks": 2, "types": {}}`

	// Execute
	d, err := ReadData(strings.NewReader(raw))

	// Assert
	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}
	if string(d.Raw) != `{"csdf-checks": 2, "types": {}}` {
		t.Errorf("Raw = %s", d.Raw)
	}
}

func TestIsDataTellsChecksDataFromADiagram(t *testing.T) {
	tests := map[string]struct {
		data string
		want bool
	}{
		"checks data (representative value)":  {`{"csdf-checks": 2, "types": {}}`, true},
		"checks data of another version":      {`{"csdf-checks": 2}`, true},
		"checks data after a byte order mark": {"\xef\xbb\xbf" + `{"csdf-checks": 2}`, true},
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

func TestTypesGivenAreReadFromWhatIsGiven(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}}`))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := d.TypesGiven(func() (json.RawMessage, error) { return json.RawMessage(`{"L": {"values": ["l0"]}}`), nil })

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Domain{"L": Listed(value.String("l0"))}
	if diff := cmp.Diff(want, got, cmp.AllowUnexported(Domain{}), cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestTypesGivenOfDataOfNoTypeAskNothing(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {}}`))
	if err != nil {
		t.Fatal(err)
	}
	asked := false

	// Execute
	got, err := d.TypesGiven(func() (json.RawMessage, error) { asked = true; return nil, nil })

	// Assert
	if err != nil || len(got) != 0 || asked {
		t.Errorf("TypesGiven = %v, %v, asked %v; want none, nothing asked", got, err, asked)
	}
}

func TestGlueGivenIsTheGlueOfTheTypesGiven(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}, "symmetric": ["L"]}`))
	if err != nil {
		t.Fatal(err)
	}
	given := func() (json.RawMessage, error) { return json.RawMessage(`{"L": {"values": ["l0"]}}`), nil }
	types, err := d.TypesGiven(given)
	if err != nil {
		t.Fatal(err)
	}
	want, err := d.Glue(types)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := d.GlueGiven(given)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
