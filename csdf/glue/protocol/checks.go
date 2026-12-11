package protocol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// Checks is the answer to the checks request: what the checks module gives
// a walk (csdfbmc/protocol.py).
type Checks struct {
	// Types are the types of TYPES by name.
	Types map[string]Type `json:"types"`
	// Symmetric are the types whose IDs the checks module declares
	// interchangeable.
	Symmetric []string `json:"symmetric"`
	// Ghosts are the ghosts, in the order of the module.
	Ghosts []Ghost `json:"ghosts"`
	// Invariants are the invariants, in the order of the module.
	Invariants []Invariant `json:"invariants"`
	// Environment says how ENVIRONMENT gives each function it declares.
	Environment map[string]Given `json:"environment"`
}

// Type is a type of TYPES: its domain, and, for a type that is or is built
// of a sample, its domain with each sample extended by the values beyond it.
type Type struct {
	Domain Domain  `json:"domain"`
	Wider  *Domain `json:"wider"`
}

// Domain is the values of a type. Values are the values it lists, nil for
// one never listed; Beyond the values beyond a sample; Record the domains of
// the parts of a type of records; OnDemandRecord those of a type of records
// never listed; Parts the parts of either, in the order the checks module
// gives them.
type Domain struct {
	Values         *[]*value.Value
	Beyond         []*value.Value
	Record         map[string]Domain
	OnDemandRecord map[string]Domain
	Parts          []string
}

func (d *Domain) UnmarshalJSON(b []byte) error {
	var doc struct {
		Values         *[]value.Wire     `json:"values"`
		Beyond         []value.Wire      `json:"beyond"`
		Record         map[string]Domain `json:"record"`
		OnDemandRecord map[string]Domain `json:"on_demand_record"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	if doc.Values != nil {
		vs := value.Unwired(*doc.Values)
		d.Values = &vs
	}
	if doc.Beyond != nil {
		d.Beyond = value.Unwired(doc.Beyond)
	}
	d.Record, d.OnDemandRecord = doc.Record, doc.OnDemandRecord
	if d.Record != nil || d.OnDemandRecord != nil {
		var keyed struct {
			Record         json.RawMessage `json:"record"`
			OnDemandRecord json.RawMessage `json:"on_demand_record"`
		}
		if err := json.Unmarshal(b, &keyed); err != nil {
			return err
		}
		raw := keyed.Record
		if d.Record == nil {
			raw = keyed.OnDemandRecord
		}
		parts, err := keysInOrder(raw)
		if err != nil {
			return err
		}
		d.Parts = parts
	}
	return nil
}

// keysInOrder are the keys of the JSON object raw, in their order.
func keysInOrder(raw json.RawMessage) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}

// Ghost is a ghost: its name, its initial value, and, per event that
// updates it, the names the update reads, nil for any.
type Ghost struct {
	Name    string
	Initial *value.Value
	Updates map[string]*[]string
}

func (g *Ghost) UnmarshalJSON(b []byte) error {
	var doc struct {
		Name    string               `json:"name"`
		Initial value.Wire           `json:"initial"`
		Updates map[string]*[]string `json:"updates"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	g.Name, g.Initial, g.Updates = doc.Name, doc.Initial.V, doc.Updates
	return nil
}

// Invariant is an invariant: its name and the names it reads, nil for any.
type Invariant struct {
	Name  string    `json:"name"`
	Reads *[]string `json:"reads"`
}

// Given is how ENVIRONMENT gives a function: a truth value (Truth) or a
// function of its arguments (Function); neither gives it nothing.
type Given struct {
	Truth    *bool
	Function bool
}

func (g *Given) UnmarshalJSON(b []byte) error {
	var doc any
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	switch doc := doc.(type) {
	case nil:
	case bool:
		g.Truth = &doc
	case string:
		if doc != "function" {
			return fmt.Errorf("%q gives no function: true, false, \"function\" or null", doc)
		}
		g.Function = true
	default:
		return fmt.Errorf("%s gives no function: true, false, \"function\" or null", b)
	}
	return nil
}

// Binding is the names a ghost update or an invariant reads, with their
// values.
type Binding map[string]*value.Value

func (b Binding) MarshalJSON() ([]byte, error) {
	ws := make(map[string]value.Wire, len(b))
	for k, v := range b {
		ws[k] = value.Wire{V: v}
	}
	return json.Marshal(ws)
}

func (b *Binding) UnmarshalJSON(data []byte) error {
	var ws map[string]value.Wire
	if err := json.Unmarshal(data, &ws); err != nil {
		return err
	}
	*b = make(Binding, len(ws))
	for k, w := range ws {
		(*b)[k] = w.V
	}
	return nil
}

// Checks asks what the checks module gives a walk.
func (c *Client) Checks() (Checks, error) {
	var answer struct {
		Checks
		Error *string `json:"error"`
	}
	if err := c.request(map[string]any{"op": OpChecks}, &answer); err != nil {
		return Checks{}, fmt.Errorf("protocol.Client.Checks: %w", err)
	}
	if answer.Error != nil {
		return Checks{}, fmt.Errorf("protocol.Client.Checks: an error: %s", *answer.Error)
	}
	return answer.Checks, nil
}

// Decide gives, per list of values of its arguments, the value ENVIRONMENT
// gives the function, nil where it gives none.
func (c *Client) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return results[*bool](c, "protocol.Client.Decide", map[string]any{"op": OpDecide, "function": function, "values": value.WireLists(values)}, len(values))
}

// Apply gives, per list of values of its arguments, the value of the
// function a term applies.
func (c *Client) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	got, err := results[value.Wire](c, "protocol.Client.Apply", map[string]any{"op": OpApply, "function": function, "values": value.WireLists(values)}, len(values))
	return value.Unwired(got), err
}

// Ghosts gives, per binding of a step of event, the value of every ghost
// after it, in order.
func (c *Client) Ghosts(event string, envs []Binding) ([][]*value.Value, error) {
	got, err := results[[]value.Wire](c, "protocol.Client.Ghosts", map[string]any{"op": OpGhosts, "event": event, "envs": envs}, len(envs))
	if err != nil {
		return nil, err
	}
	return value.UnwiredLists(got), nil
}

// Invariants gives, per binding of a state, the names of the invariants it
// breaks among those whose every name it binds, in order.
func (c *Client) Invariants(envs []Binding) ([][]string, error) {
	return results[[]string](c, "protocol.Client.Invariants", map[string]any{"op": OpInvariants, "envs": envs}, len(envs))
}

// DataChecks is the answer to checks carrying the checks data
// (docs/GLUE_COMMANDS.md, The checks request): what the glue's DEFS give
// of it.
type DataChecks struct {
	// Types are the values of each type, an object of a type -> its
	// DOMAIN, as the glue writes them.
	Types json.RawMessage `json:"types"`
	// Ghosts are the ghosts, in order, each with its initial value and what
	// each of its updates reads.
	Ghosts []Ghost `json:"ghosts"`
	// Invariants are the invariants, in order, with what each reads.
	Invariants []Invariant `json:"invariants"`
}

// ChecksCode sends the checks data data to the glue, which loads the
// functions it names from its DEFS, and is what they give: the types, and
// the ghosts with their initial values and what each update reads, and the
// invariants with what each reads, in order; no other part.
func (c *Client) ChecksCode(data []byte) (DataChecks, error) {
	var answer struct {
		DataChecks
		Error *string `json:"error"`
	}
	if err := c.request(map[string]any{"op": OpChecks, "data": json.RawMessage(data)}, &answer); err != nil {
		return DataChecks{}, fmt.Errorf("protocol.Client.ChecksCode: %w", err)
	}
	if answer.Error != nil {
		return DataChecks{}, fmt.Errorf("protocol.Client.ChecksCode: an error: %s", *answer.Error)
	}
	if answer.Types == nil {
		return DataChecks{}, errors.New("protocol.Client.ChecksCode: the glue answered checks without types")
	}
	return answer.DataChecks, nil
}
