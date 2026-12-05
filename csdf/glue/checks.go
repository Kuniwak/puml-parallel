package glue

import (
	"bytes"
	"encoding/json"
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
		Values         *[]wire           `json:"values"`
		Beyond         []wire            `json:"beyond"`
		Record         map[string]Domain `json:"record"`
		OnDemandRecord map[string]Domain `json:"on_demand_record"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	if doc.Values != nil {
		vs := unwired(*doc.Values)
		d.Values = &vs
	}
	if doc.Beyond != nil {
		d.Beyond = unwired(doc.Beyond)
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
		Initial wire                 `json:"initial"`
		Updates map[string]*[]string `json:"updates"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return err
	}
	g.Name, g.Initial, g.Updates = doc.Name, doc.Initial.v, doc.Updates
	return nil
}

// Invariant is an invariant: its name and the names it reads, nil for any.
type Invariant struct {
	Name  string    `json:"name"`
	Reads *[]string `json:"reads"`
}

// Given is how ENVIRONMENT gives a function: a truth value (Truth), a
// function of its arguments (Function), or neither, which leaves it to the
// walk's --env.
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
	ws := make(map[string]wire, len(b))
	for k, v := range b {
		ws[k] = wire{v}
	}
	return json.Marshal(ws)
}

// Checks asks what the checks module gives a walk.
func (c *Client) Checks() (Checks, error) {
	var answer struct {
		Checks
		Error *string `json:"error"`
	}
	if err := c.request(map[string]any{"op": "checks"}, &answer); err != nil {
		return Checks{}, fmt.Errorf("glue.Client.Checks: %w", err)
	}
	if answer.Error != nil {
		return Checks{}, fmt.Errorf("glue.Client.Checks: an error: %s", *answer.Error)
	}
	return answer.Checks, nil
}

// ChecksCode is the answer to the checks request carrying the checks data
// (docs/GLUE_COMMANDS.md, Checks data and checks code): what each function
// the data names reads, and the functions of the environment the glue's
// DEFS give.
type ChecksCode struct {
	Ghosts      []Ghost          `json:"ghosts"`
	Invariants  []Invariant      `json:"invariants"`
	Environment map[string]Given `json:"environment"`
}

// SendChecks sends the checks data, the JSON object data, with the checks
// request, before any request of evaluation, so that the glue's atoms read
// its types; the glue refuses a function the data names that its DEFS do
// not define.
func (c *Client) SendChecks(data json.RawMessage) (ChecksCode, error) {
	var answer struct {
		ChecksCode
		Error *string `json:"error"`
	}
	request := struct {
		Op   string          `json:"op"`
		Data json.RawMessage `json:"data"`
	}{"checks", data}
	if err := c.request(request, &answer); err != nil {
		return ChecksCode{}, fmt.Errorf("glue.Client.SendChecks: %w", err)
	}
	if answer.Error != nil {
		return ChecksCode{}, fmt.Errorf("glue.Client.SendChecks: the glue refused the checks data: %s", *answer.Error)
	}
	return answer.ChecksCode, nil
}

// Decide gives, per list of values of its arguments, the value ENVIRONMENT
// gives the function, nil where it leaves it to --env.
func (c *Client) Decide(function string, values [][]*value.Value) ([]*bool, error) {
	return results[*bool](c, "glue.Client.Decide", map[string]any{"op": "decide", "function": function, "values": wireLists(values)}, len(values))
}

// Apply gives, per list of values of its arguments, the value of the
// function a term applies.
func (c *Client) Apply(function string, values [][]*value.Value) ([]*value.Value, error) {
	got, err := results[wire](c, "glue.Client.Apply", map[string]any{"op": "apply", "function": function, "values": wireLists(values)}, len(values))
	return unwired(got), err
}

// Ghosts gives, per binding of a step of event, the value of every ghost
// after it, in order.
func (c *Client) Ghosts(event string, envs []Binding) ([][]*value.Value, error) {
	got, err := results[[]wire](c, "glue.Client.Ghosts", map[string]any{"op": "ghosts", "event": event, "envs": envs}, len(envs))
	if err != nil {
		return nil, err
	}
	out := make([][]*value.Value, len(got))
	for i, ws := range got {
		out[i] = unwired(ws)
	}
	return out, nil
}

// Invariants gives, per binding of a state, the names of the invariants it
// breaks among those whose every name it binds, in order.
func (c *Client) Invariants(envs []Binding) ([][]string, error) {
	return results[[]string](c, "glue.Client.Invariants", map[string]any{"op": "invariants", "envs": envs}, len(envs))
}
