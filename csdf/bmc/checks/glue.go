package checks

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Glue is what the protocol's checks answer gives of m
// (csdfbmc/checks_requests.py, describe): each type by its domain and,
// when it is or is built of a sample, its wider domain; the ghosts and the
// invariants in order with the names they read, sorted, nil for every
// name; how ENVIRONMENT gives each function; the symmetric types. m that
// Check refuses is refused.
func (m Module) Glue() (protocol.Checks, error) {
	if err := m.Check(); err != nil {
		return protocol.Checks{}, err
	}
	out := protocol.Checks{Types: map[string]protocol.Type{}, Symmetric: append([]string{}, m.Symmetric...)}
	for name, d := range m.Types {
		ty := protocol.Type{Domain: d.described()}
		if d.hasSample() {
			w := d.widened().described()
			ty.Wider = &w
		}
		out.Types[name] = ty
	}
	for _, g := range m.Ghosts {
		updates := map[string]*[]string{}
		for ev, u := range g.Updates {
			updates[ev] = sortedReads(u.Reads, u.ReadsAll)
		}
		out.Ghosts = append(out.Ghosts, protocol.Ghost{Name: g.Name, Initial: g.Initial, Updates: updates})
	}
	for _, inv := range m.Invariants {
		out.Invariants = append(out.Invariants, protocol.Invariant{Name: inv.Name, Reads: sortedReads(inv.Reads, inv.ReadsAll)})
	}
	out.Environment = map[string]protocol.Given{}
	for fn, g := range m.Environment {
		out.Environment[fn] = protocol.Given{Truth: g.truth, Function: g.decide != nil || g.apply != nil}
	}
	return out, nil
}

// sortedReads are the names reads lists, sorted, or nil when all.
func sortedReads(reads []string, all bool) *[]string {
	if all {
		return nil
	}
	out := slices.Sorted(slices.Values(reads))
	return &out
}

// described is d as the checks answer describes a domain: the values it
// lists, those beyond a sample, and the domains of the parts of a type of
// records.
func (d Domain) described() protocol.Domain {
	var out protocol.Domain
	if d.shape != onDemandRecord {
		vs := d.list()
		out.Values = &vs
	}
	switch d.shape {
	case sample:
		out.Beyond = d.parts[1].list()
	case record, onDemandRecord:
		parts := map[string]protocol.Domain{}
		for _, f := range d.fields {
			parts[f.Name] = f.Domain.described()
			out.Parts = append(out.Parts, f.Name)
		}
		if d.shape == record {
			out.Record = parts
		} else {
			out.OnDemandRecord = parts
		}
	}
	return out
}

// list is the values of d, which is no on_demand_record, in the order
// csdfbmc.values builds them: a record's by the product of its fields in
// the order they are given, the first outermost; a partial map's by size,
// then by the combination of keys, then by the product of their values.
func (d Domain) list() []*value.Value {
	switch d.shape {
	case listed:
		return append([]*value.Value{}, d.values...)
	case sample:
		return d.parts[0].list()
	case record:
		fields := d.fields
		lists := make([][]*value.Value, len(fields))
		for i, f := range fields {
			lists[i] = f.Domain.list()
		}
		var out []*value.Value
		product(lists, func(combo []*value.Value) {
			es := make([]value.Entry, len(fields))
			for i, f := range fields {
				es[i] = value.Entry{Key: value.String(f.Name), Val: combo[i]}
			}
			out = append(out, value.Map(es...))
		})
		return out
	case partialMap:
		keys, vals := d.parts[0].list(), d.parts[1].list()
		limit := len(keys)
		if d.maxSize >= 0 && d.maxSize < limit {
			limit = d.maxSize
		}
		var out []*value.Value
		for size := 0; size <= limit; size++ {
			combinations(keys, size, func(chosen []*value.Value) {
				lists := make([][]*value.Value, size)
				for i := range lists {
					lists[i] = vals
				}
				product(lists, func(combo []*value.Value) {
					es := make([]value.Entry, size)
					for i := range chosen {
						es[i] = value.Entry{Key: chosen[i], Val: combo[i]}
					}
					out = append(out, value.Map(es...))
				})
			})
		}
		return out
	}
	return nil
}

// product gives yield each combination of an element of each list, the
// first list outermost, as itertools.product.
func product(lists [][]*value.Value, yield func([]*value.Value)) {
	combo := make([]*value.Value, len(lists))
	var rec func(i int)
	rec = func(i int) {
		if i == len(lists) {
			yield(append([]*value.Value{}, combo...))
			return
		}
		for _, v := range lists[i] {
			combo[i] = v
			rec(i + 1)
		}
	}
	rec(0)
}

// combinations gives yield each choice of size elements of xs in their
// order, as itertools.combinations.
func combinations(xs []*value.Value, size int, yield func([]*value.Value)) {
	chosen := make([]*value.Value, 0, size)
	var rec func(from int)
	rec = func(from int) {
		if len(chosen) == size {
			yield(append([]*value.Value{}, chosen...))
			return
		}
		for i := from; i < len(xs); i++ {
			chosen = append(chosen, xs[i])
			rec(i + 1)
			chosen = chosen[:len(chosen)-1]
		}
	}
	rec(0)
}

// Every is every value of d, as the walk enumerates them, when d lists
// them all: it is not and is not built of a sample, whose values are only
// some of the type's, nor of an on_demand_record, whose values are never
// listed.
func (d Domain) Every() ([]*value.Value, bool) {
	if d.hasSample() || d.hasOnDemandRecord() {
		return nil, false
	}
	return d.list(), true
}

// hasOnDemandRecord says whether d is or is built of an on_demand_record.
func (d Domain) hasOnDemandRecord() bool {
	switch d.shape {
	case onDemandRecord:
		return true
	case record:
		for _, f := range d.fields {
			if f.Domain.hasOnDemandRecord() {
				return true
			}
		}
	case partialMap, sample:
		return d.parts[0].hasOnDemandRecord() || d.parts[1].hasOnDemandRecord()
	}
	return false
}

// hasSample says whether d is or is built of a sample.
func (d Domain) hasSample() bool {
	switch d.shape {
	case sample:
		return true
	case record, onDemandRecord:
		for _, f := range d.fields {
			if f.Domain.hasSample() {
				return true
			}
		}
	case partialMap:
		return d.parts[0].hasSample() || d.parts[1].hasSample()
	}
	return false
}

// widened is d with each sample it is or is built of extended by the
// values beyond it, and built again (csdfbmc.values._widened).
func (d Domain) widened() Domain {
	if !d.hasSample() {
		return d
	}
	switch d.shape {
	case sample:
		return Listed(append(d.parts[0].list(), d.parts[1].list()...)...)
	case record, onDemandRecord:
		fields := make([]Field, len(d.fields))
		for i, f := range d.fields {
			fields[i] = Field{Name: f.Name, Domain: f.Domain.widened()}
		}
		return Domain{shape: d.shape, fields: fields}
	case partialMap:
		return PartialMap(d.parts[0].widened(), d.parts[1].widened(), d.maxSize)
	}
	return d
}

// GhostNames are the names of the ghosts, in order.
func (m Module) GhostNames() []string {
	out := make([]string, len(m.Ghosts))
	for i, g := range m.Ghosts {
		out[i] = g.Name
	}
	return out
}

// Glue is what the protocol's checks answer gives of the data d's types,
// symmetric types and environment, the types as the glue gives them
// (ReadDomains of its answer): what a pass judging SYMMETRIC (csdfirbmcshrink -symmetry)
// reads of the data; no ghost or invariant, whose reads only the glue
// tells.
func (d *Data) Glue(types map[string]Domain) (protocol.Checks, error) {
	out, err := Module{Types: types, Symmetric: d.Symmetric}.Glue()
	if err != nil {
		return protocol.Checks{}, err
	}
	for fn, g := range d.Environment {
		out.Environment[fn] = protocol.Given{Truth: g.Truth, Function: g.Decide != "" || g.Apply != ""}
	}
	return out, nil
}

// GlueGiven is Glue of the types given gives (TypesGiven), asked only of
// data declaring a type.
func (d *Data) GlueGiven(given func() (json.RawMessage, error)) (protocol.Checks, error) {
	types, err := d.TypesGiven(given)
	if err != nil {
		return protocol.Checks{}, err
	}
	return d.Glue(types)
}

// Values are the functions of d's DEFS giving values, its types and its
// ghosts' initial values, as the glue's answer to checks carrying d
// (protocol.Client.ChecksCode) gives them: what a model of d asks of the DEFS
// besides code. An answer that does not read, or lacks a ghost of d, is
// refused.
func (d *Data) Values(answer protocol.DataChecks) (Functions, error) {
	domains, err := ReadDomains(answer.Types)
	if err != nil {
		return nil, err
	}
	fs := Functions{}
	for name, f := range d.Types {
		domain, ok := domains[name]
		if !ok {
			return nil, fmt.Errorf("the glue's checks answer gives no type %s", name)
		}
		fs[f] = Function{Domain: func() Domain { return domain }}
	}
	for _, g := range d.Ghosts {
		i := slices.IndexFunc(answer.Ghosts, func(a protocol.Ghost) bool { return a.Name == g.Name })
		if i < 0 {
			return nil, fmt.Errorf("the glue's checks answer gives no initial value of the ghost %s", g.Name)
		}
		initial := answer.Ghosts[i].Initial
		fs[g.Initial] = Function{Value: func(...*value.Value) *value.Value { return initial }}
	}
	return fs, nil
}
