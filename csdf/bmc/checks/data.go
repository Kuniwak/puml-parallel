package checks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// DataVersion is the version of the schema of the checks data ReadData
// reads, its "csdf-checks".
const DataVersion = 1

// Data is the checks data (docs/GLUE_COMMANDS.md, Checks data and checks
// code): the checks of a walk as one JSON file of no language, read as
// csdfbmc.checks_data reads it, each FUNCTION it names by its name.
type Data struct {
	// Raw is the data as the checks request carries it.
	Raw json.RawMessage
	// Types are the domains of the types, a reference to a type resolved.
	Types map[string]Domain
	// Symmetric are the symmetric types, sorted.
	Symmetric []string
	// Ghosts are the ghosts, in order.
	Ghosts []DataGhost
	// Invariants are the invariants, in order.
	Invariants []DataInvariant
	// Environment says how each function of the environment is given.
	Environment map[string]DataGiven
}

// DataGhost is a ghost of the checks data: its name, its initial value and
// the FUNCTION updating it on each event.
type DataGhost struct {
	Name    string
	Initial *value.Value
	Updates map[string]string
}

// DataInvariant is an invariant of the checks data: its name and the
// FUNCTION telling whether it holds.
type DataInvariant struct {
	Name, Holds string
}

// DataGiven is how the checks data gives a function of the environment: a
// truth value (Truth), the FUNCTION deciding it (Decide) or applied as a
// term (Apply), or none of them, which leaves it to --env.
type DataGiven struct {
	Truth         *bool
	Decide, Apply string
}

// utf8BOM is the byte order mark an editor may write before UTF-8 text.
var utf8BOM = []byte("\xef\xbb\xbf")

var dataKeys = []string{"csdf-checks", "types", "symmetric", "ghosts", "invariants", "environment"}

// IsData reports whether raw, a JSON object, is checks data: whether it
// says its version by "csdf-checks" (docs/GLUE_COMMANDS.md, Checks data and
// checks code), as no diagram does.
func IsData(raw []byte) bool {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(bytes.TrimPrefix(raw, utf8BOM), &doc); err != nil {
		return false
	}
	_, ok := doc["csdf-checks"]
	return ok
}

// ReadData reads raw as checks data, strictly: an unknown key, a key twice
// in one object, a version other than the integer DataVersion and what
// Module.Check refuses of its types are refused.
func ReadData(raw []byte) (*Data, error) {
	raw = bytes.TrimPrefix(raw, utf8BOM)
	if err := refuseKeysTwice(raw); err != nil {
		return nil, fmt.Errorf("the checks data is JSON: %w", err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return nil, fmt.Errorf("the checks data is a JSON object, not %s", bytes.TrimSpace(raw))
		}
		return nil, fmt.Errorf("the checks data is JSON: %w", err)
	}
	for _, k := range sortedKeys(doc) {
		if !slices.Contains(dataKeys, k) {
			return nil, fmt.Errorf("the checks data has the unknown key %q; it has %s", k, strings.Join(quoted(dataKeys), ", "))
		}
	}
	if !IsData(raw) {
		return nil, errors.New(`the checks data says its version by "csdf-checks"`)
	}
	version := doc["csdf-checks"]
	if string(bytes.TrimSpace(version)) != fmt.Sprint(DataVersion) {
		return nil, fmt.Errorf("the checks data is of csdf-checks %s, and this tool reads %d", bytes.TrimSpace(version), DataVersion)
	}
	d := &Data{Raw: json.RawMessage(bytes.TrimSpace(raw))}
	var err error
	if d.Types, err = readTypes(doc["types"]); err != nil {
		return nil, err
	}
	if d.Symmetric, err = readSymmetric(doc["symmetric"], d.Types); err != nil {
		return nil, err
	}
	if d.Ghosts, err = readGhosts(doc["ghosts"]); err != nil {
		return nil, err
	}
	if d.Invariants, err = readInvariants(doc["invariants"]); err != nil {
		return nil, err
	}
	if d.Environment, err = readEnvironment(doc["environment"]); err != nil {
		return nil, err
	}
	return d, nil
}

// Functions are the FUNCTIONs d names, each once, in the order of its
// ghosts (each ghost's events sorted), its invariants and its environment
// (sorted).
func (d *Data) Functions() []string {
	var out []string
	add := func(f string) {
		if f != "" && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	for _, g := range d.Ghosts {
		for _, ev := range sortedKeys(g.Updates) {
			add(g.Updates[ev])
		}
	}
	for _, inv := range d.Invariants {
		add(inv.Holds)
	}
	for _, name := range sortedKeys(d.Environment) {
		add(d.Environment[name].Decide)
		add(d.Environment[name].Apply)
	}
	return out
}

func quoted(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

// strict decodes raw into v, refusing a key v does not have.
func strict(raw json.RawMessage, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// refuseKeysTwice says why raw is not JSON, or has a key twice in one
// object, which Go would read as the last of them.
func refuseKeysTwice(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := walkKeys(dec); err != nil {
		return err
	}
	if _, err := dec.Token(); err == nil {
		return errors.New("more than one JSON value")
	}
	return nil
}

func walkKeys(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for dec.More() {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			k := key.(string)
			if seen[k] {
				return fmt.Errorf("the key %q twice in one object", k)
			}
			seen[k] = true
			if err := walkKeys(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	case json.Delim('['):
		for dec.More() {
			if err := walkKeys(dec); err != nil {
				return err
			}
		}
		_, err = dec.Token()
		return err
	}
	return nil
}

func readTypes(raw json.RawMessage) (map[string]Domain, error) {
	var types map[string]json.RawMessage
	if raw == nil || json.Unmarshal(raw, &types) != nil || types == nil {
		return nil, errors.New(`the checks data gives "types", an object of a type -> its DOMAIN`)
	}
	if _, ok := types[anyType]; ok {
		return nil, fmt.Errorf("the checks data's types declare %q, the type that constrains nothing, which has no values", anyType)
	}
	built := map[string]Domain{}
	var building []string
	var resolve func(name string) (Domain, error)
	resolve = func(name string) (Domain, error) {
		if d, ok := built[name]; ok {
			return d, nil
		}
		body, ok := types[name]
		if !ok {
			return Domain{}, fmt.Errorf("a DOMAIN refers to the type %s, but there is no type %s among the types", name, name)
		}
		if i := slices.Index(building, name); i >= 0 {
			return Domain{}, fmt.Errorf("the types refer to themselves in a cycle: %s", strings.Join(append(slices.Clone(building[i:]), name), " -> "))
		}
		building = append(building, name)
		d, err := readDomain(body, "the type "+name, resolve)
		building = building[:len(building)-1]
		if err != nil {
			return Domain{}, err
		}
		built[name] = d
		return d, nil
	}
	for _, name := range sortedKeys(types) {
		if _, err := resolve(name); err != nil {
			return nil, err
		}
	}
	m := Module{Types: built}
	if err := m.Check(); err != nil {
		return nil, fmt.Errorf("the checks data: %w", err)
	}
	return built, nil
}

const domainShapes = `{"values": ...}, {"sample": ...}, {"record": ...}, {"on_demand_record": ...}, {"partial_map": ...} or {"type": TYPE}`

// readDomain reads raw as a DOMAIN; what says where it is, for an error;
// resolve gives the domain of a type it refers to.
func readDomain(raw json.RawMessage, what string, resolve func(string) (Domain, error)) (Domain, error) {
	var doc map[string]json.RawMessage
	if json.Unmarshal(raw, &doc) != nil || len(doc) != 1 {
		return Domain{}, fmt.Errorf("%s is not a DOMAIN: %s", what, domainShapes)
	}
	for kind, body := range doc {
		switch kind {
		case "values":
			vs, err := readValues(body, what)
			if err != nil {
				return Domain{}, err
			}
			return Listed(vs...), nil
		case "type":
			var name string
			if json.Unmarshal(body, &name) != nil {
				return Domain{}, fmt.Errorf("%s refers to a type by its name, not %s", what, body)
			}
			return resolve(name)
		case "sample":
			var s struct {
				Values json.RawMessage `json:"values"`
				Beyond json.RawMessage `json:"beyond"`
			}
			if strict(body, &s) != nil || s.Values == nil || s.Beyond == nil {
				return Domain{}, fmt.Errorf(`%s is a sample of {"values": [VALUE, ...], "beyond": DOMAIN}`, what)
			}
			vs, err := readValues(s.Values, what)
			if err != nil {
				return Domain{}, err
			}
			beyond, err := readDomain(s.Beyond, what+"'s beyond", resolve)
			if err != nil {
				return Domain{}, err
			}
			return Sample(Listed(vs...), beyond), nil
		case "record", "on_demand_record":
			fields, err := readFields(body, what, resolve)
			if err != nil {
				return Domain{}, err
			}
			if kind == "record" {
				return Record(fields...), nil
			}
			return OnDemandRecord(fields...), nil
		case "partial_map":
			var p struct {
				Keys   json.RawMessage `json:"keys"`
				Values json.RawMessage `json:"values"`
				Size   json.RawMessage `json:"size"`
			}
			if strict(body, &p) != nil || p.Keys == nil || p.Values == nil || p.Size == nil {
				return Domain{}, fmt.Errorf(`%s is a partial_map of {"keys": DOMAIN, "values": DOMAIN, "size": N | null}`, what)
			}
			size := -1
			if string(p.Size) != "null" {
				var n uint32
				if json.Unmarshal(p.Size, &n) != nil {
					return Domain{}, fmt.Errorf("%s's size is a natural number or null, not %s", what, p.Size)
				}
				size = int(n)
			}
			keys, err := readDomain(p.Keys, what+"'s keys", resolve)
			if err != nil {
				return Domain{}, err
			}
			values, err := readDomain(p.Values, what+"'s values", resolve)
			if err != nil {
				return Domain{}, err
			}
			return PartialMap(keys, values, size), nil
		}
	}
	return Domain{}, fmt.Errorf("%s is not a DOMAIN: %s", what, domainShapes)
}

func readValues(raw json.RawMessage, what string) ([]*value.Value, error) {
	var ws []json.RawMessage
	if json.Unmarshal(raw, &ws) != nil {
		return nil, fmt.Errorf("%s lists its values as [VALUE, ...]", what)
	}
	vs := make([]*value.Value, len(ws))
	for i, w := range ws {
		v, err := value.FromWire(w)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", what, err)
		}
		vs[i] = v
	}
	return vs, nil
}

func readFields(raw json.RawMessage, what string, resolve func(string) (Domain, error)) ([]Field, error) {
	var docs []json.RawMessage
	if json.Unmarshal(raw, &docs) != nil {
		return nil, fmt.Errorf(`%s lists its fields as [{"name": FIELD, "domain": DOMAIN}, ...]`, what)
	}
	fields := make([]Field, len(docs))
	for i, doc := range docs {
		var f struct {
			Name   *string         `json:"name"`
			Domain json.RawMessage `json:"domain"`
		}
		if strict(doc, &f) != nil || f.Name == nil || f.Domain == nil {
			return nil, fmt.Errorf(`%s lists its fields as [{"name": FIELD, "domain": DOMAIN}, ...]`, what)
		}
		d, err := readDomain(f.Domain, fmt.Sprintf("%s's field %s", what, *f.Name), resolve)
		if err != nil {
			return nil, err
		}
		fields[i] = Field{Name: *f.Name, Domain: d}
	}
	if err := checkFieldNames(fields); err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return fields, nil
}

func readSymmetric(raw json.RawMessage, types map[string]Domain) ([]string, error) {
	if raw == nil {
		return nil, nil
	}
	var symmetric []string
	if json.Unmarshal(raw, &symmetric) != nil {
		return nil, errors.New("the checks data's symmetric lists the names of types")
	}
	m := Module{Types: types, Symmetric: symmetric}
	if err := m.Check(); err != nil {
		return nil, fmt.Errorf("the checks data: %w", err)
	}
	sort.Strings(symmetric)
	return symmetric, nil
}

func readGhosts(raw json.RawMessage) ([]DataGhost, error) {
	if raw == nil {
		return nil, nil
	}
	var docs []json.RawMessage
	if json.Unmarshal(raw, &docs) != nil {
		return nil, errors.New("the checks data's ghosts are a list")
	}
	out := make([]DataGhost, len(docs))
	for i, doc := range docs {
		var g struct {
			Name    *string                    `json:"name"`
			Initial json.RawMessage            `json:"initial"`
			Updates map[string]json.RawMessage `json:"updates"`
		}
		if strict(doc, &g) != nil || g.Name == nil || g.Initial == nil || g.Updates == nil {
			return nil, fmt.Errorf(`a ghost is {"name": NAME, "initial": VALUE, "updates": {EVENT: FUNCTION, ...}}, not %s`, doc)
		}
		if slices.ContainsFunc(out[:i], func(o DataGhost) bool { return o.Name == *g.Name }) {
			return nil, fmt.Errorf("the checks data names the ghost %s twice", *g.Name)
		}
		initial, err := value.FromWire(g.Initial)
		if err != nil {
			return nil, fmt.Errorf("the initial value of the ghost %s: %w", *g.Name, err)
		}
		updates := make(map[string]string, len(g.Updates))
		for ev, f := range g.Updates {
			if updates[ev], err = functionName(f, fmt.Sprintf("the update of the ghost %s on %s", *g.Name, ev)); err != nil {
				return nil, err
			}
		}
		out[i] = DataGhost{Name: *g.Name, Initial: initial, Updates: updates}
	}
	return out, nil
}

func functionName(raw json.RawMessage, what string) (string, error) {
	var name string
	if json.Unmarshal(raw, &name) != nil || name == "" {
		return "", fmt.Errorf("%s is named by the name of a function of the DEFS, not %s", what, raw)
	}
	return name, nil
}

func readInvariants(raw json.RawMessage) ([]DataInvariant, error) {
	if raw == nil {
		return nil, nil
	}
	var docs []json.RawMessage
	if json.Unmarshal(raw, &docs) != nil {
		return nil, errors.New("the checks data's invariants are a list")
	}
	out := make([]DataInvariant, len(docs))
	for i, doc := range docs {
		var inv struct {
			Name  *string         `json:"name"`
			Holds json.RawMessage `json:"holds"`
		}
		if strict(doc, &inv) != nil || inv.Name == nil || inv.Holds == nil {
			return nil, fmt.Errorf(`an invariant is {"name": NAME, "holds": FUNCTION}, not %s`, doc)
		}
		if slices.ContainsFunc(out[:i], func(o DataInvariant) bool { return o.Name == *inv.Name }) {
			return nil, fmt.Errorf("the checks data names the invariant %s twice", *inv.Name)
		}
		holds, err := functionName(inv.Holds, "the invariant "+*inv.Name)
		if err != nil {
			return nil, err
		}
		out[i] = DataInvariant{Name: *inv.Name, Holds: holds}
	}
	return out, nil
}

func readEnvironment(raw json.RawMessage) (map[string]DataGiven, error) {
	out := map[string]DataGiven{}
	if raw == nil {
		return out, nil
	}
	var docs map[string]json.RawMessage
	if json.Unmarshal(raw, &docs) != nil || docs == nil {
		return nil, errors.New("the checks data's environment is an object of the function of an atom -> how it is given")
	}
	for name, doc := range docs {
		given, err := readGiven(name, doc)
		if err != nil {
			return nil, err
		}
		out[name] = given
	}
	return out, nil
}

func readGiven(name string, raw json.RawMessage) (DataGiven, error) {
	var truth *bool
	if json.Unmarshal(raw, &truth) == nil {
		return DataGiven{Truth: truth}, nil
	}
	var by struct {
		Decide json.RawMessage `json:"decide"`
		Apply  json.RawMessage `json:"apply"`
	}
	if strict(raw, &by) == nil && (by.Decide == nil) != (by.Apply == nil) {
		what := "the function of the environment " + name
		if by.Decide != nil {
			f, err := functionName(by.Decide, what)
			return DataGiven{Decide: f}, err
		}
		f, err := functionName(by.Apply, what)
		return DataGiven{Apply: f}, err
	}
	return DataGiven{}, fmt.Errorf(`the checks data's environment gives %s the value %s; give true, false, null, {"decide": FUNCTION} or {"apply": FUNCTION}`, name, raw)
}
