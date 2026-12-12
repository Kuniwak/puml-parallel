// Package checks is the schema of a checks module of the Go glue
// (docs/glues/go.md): the tables of csdfbmc.checks, TYPES, GHOSTS,
// INVARIANTS, ENVIRONMENT and SYMMETRIC, as one Go value a module's
// Module function gives.
package checks

import (
	"fmt"
	"slices"
	"sort"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Module is the tables of a checks module.
type Module struct {
	// Types are the values of each type, by name (TYPES).
	Types map[string]Domain
	// Ghosts are the ghosts, in order (GHOSTS).
	Ghosts []Ghost
	// Invariants are the invariants, in order (INVARIANTS).
	Invariants []Invariant
	// Environment gives the functions of the environment, by name
	// (ENVIRONMENT).
	Environment map[string]Given
	// Symmetric are the types whose values symmetry reduction may rename
	// (SYMMETRIC).
	Symmetric []string
}

type shape uint8

const (
	listed shape = iota
	sample
	record
	onDemandRecord
	partialMap
)

// Domain is the values of a type, built as csdfbmc.values builds them.
type Domain struct {
	shape   shape
	values  []*value.Value // listed
	parts   []Domain       // sample: values, beyond; partialMap: keys, values
	fields  []Field        // record, onDemandRecord
	maxSize int            // partialMap; -1 for every size
}

// Field is a field of a record: its name and the domain it ranges over.
type Field struct {
	Name   string
	Domain Domain
}

// Listed is the values listed, a tuple of csdfbmc.values.
func Listed(values ...*value.Value) Domain {
	return Domain{shape: listed, values: slices.Clone(values)}
}

// Sample is sample(values, beyond): values, a sample of the type, and
// values of it beyond the sample, any domain that lists its values (not
// an OnDemandRecord).
func Sample(values, beyond Domain) Domain {
	return Domain{shape: sample, parts: []Domain{values, beyond}}
}

// Record is record(**fields): every record whose fields range over their
// domains, its fields in the order they are given.
func Record(fields ...Field) Domain {
	return Domain{shape: record, fields: slices.Clone(fields)}
}

// OnDemandRecord is on_demand_record(**fields): the records of Record,
// never listed.
func OnDemandRecord(fields ...Field) Domain {
	return Domain{shape: onDemandRecord, fields: slices.Clone(fields)}
}

// PartialMap is partial_map(keys, values, maxSize): every partial function
// from keys to values of at most maxSize entries, -1 for every size.
func PartialMap(keys, values Domain, maxSize int) Domain {
	return Domain{shape: partialMap, parts: []Domain{keys, values}, maxSize: maxSize}
}

// Ghost is a ghost: its initial value, and its update on each event that
// changes it.
type Ghost struct {
	Name    string
	Initial *value.Value
	Updates map[string]Update
}

// Update is the value of a ghost after a step: Fn of the binding, which
// binds the names Reads lists, or every name when ReadsAll; one of the two
// says what it reads.
type Update struct {
	Reads    []string
	ReadsAll bool
	Fn       func(b protocol.Binding) *value.Value
}

// Invariant is a predicate over a state: Holds of the binding, which binds
// the names Reads lists, or every name when ReadsAll; one of the two says
// what it reads.
type Invariant struct {
	Name     string
	Reads    []string
	ReadsAll bool
	Holds    func(b protocol.Binding) bool
}

// Given is how ENVIRONMENT gives a function; build it by Truth, Decide or
// Apply.
type Given struct {
	truth  *bool
	decide func(args ...*value.Value) bool
	apply  func(args ...*value.Value) *value.Value
}

// Truth gives an atom the truth value b, True or False in Python.
func Truth(b bool) Given { return Given{truth: &b} }

// Decide gives an atom the truth of f of its arguments in order.
func Decide(f func(args ...*value.Value) bool) Given { return Given{decide: f} }

// Apply gives a function a term applies the value of f of its arguments
// in order.
func Apply(f func(args ...*value.Value) *value.Value) Given { return Given{apply: f} }

// anyType is the type that constrains nothing (csdf/types.AnyName).
const anyType = "any"

// Check says why m is not a checks module csdfbmc.checks would load, or
// nil: a sample lists its values and values beyond it, none of them of it;
// a record names each field once; a record or a partial map is not built
// of an on_demand_record; TYPES does not declare any; SYMMETRIC names
// types of TYPES; each update, invariant and given function has what gives
// it, and says what it reads.
func (m Module) Check() error {
	for _, name := range sortedKeys(m.Types) {
		if name == anyType {
			return fmt.Errorf("TYPES declares %q, the type that constrains nothing, which has no values", anyType)
		}
		if err := m.Types[name].check(); err != nil {
			return fmt.Errorf("the type %s: %w", name, err)
		}
	}
	for _, t := range m.Symmetric {
		if _, ok := m.Types[t]; !ok {
			return fmt.Errorf("SYMMETRIC names %s, which is no type of TYPES", t)
		}
	}
	for _, g := range m.Ghosts {
		for _, ev := range sortedKeys(g.Updates) {
			u := g.Updates[ev]
			if u.Fn == nil {
				return fmt.Errorf("the update of ghost %s on %s has no function", g.Name, ev)
			}
			if err := checkReads(u.Reads, u.ReadsAll); err != nil {
				return fmt.Errorf("the update of ghost %s on %s: %w", g.Name, ev, err)
			}
		}
	}
	for _, inv := range m.Invariants {
		if inv.Holds == nil {
			return fmt.Errorf("the invariant %s has no function", inv.Name)
		}
		if err := checkReads(inv.Reads, inv.ReadsAll); err != nil {
			return fmt.Errorf("the invariant %s: %w", inv.Name, err)
		}
	}
	for _, fn := range sortedKeys(m.Environment) {
		g := m.Environment[fn]
		if g.truth == nil && g.decide == nil && g.apply == nil {
			return givenNothing(fn)
		}
	}
	return nil
}

// givenNothing refuses the function fn ENVIRONMENT gives by nothing.
func givenNothing(fn string) error {
	return fmt.Errorf("ENVIRONMENT gives %s by nothing; give it by Truth, Decide or Apply, or define it in the DEFS of the glue and leave the key out", fn)
}

// checkReads says why reads and all do not say what a function reads: by
// the names reads lists, or by all for every name, one of the two.
func checkReads(reads []string, all bool) error {
	switch {
	case reads == nil && !all:
		return fmt.Errorf("it says not what it reads; list the names in Reads, or set ReadsAll")
	case reads != nil && all:
		return fmt.Errorf("it lists names in Reads and sets ReadsAll; say one of the two")
	}
	return nil
}

func (d Domain) check() error {
	switch d.shape {
	case sample:
		values, beyond := d.parts[0], d.parts[1]
		for _, p := range []struct {
			d    Domain
			what string
		}{{values, "for its values"}, {beyond, "beyond it"}} {
			if p.d.shape == onDemandRecord {
				return fmt.Errorf("a sample is given an on_demand_record %s, whose records are never listed; give it a listed type", p.what)
			}
		}
		if err := beyond.check(); err != nil {
			return err
		}
		bs := beyond.list()
		if len(bs) == 0 {
			return fmt.Errorf("a sample needs at least one value beyond it")
		}
		vs := values.list()
		for _, b := range bs {
			if slices.ContainsFunc(vs, func(v *value.Value) bool { return value.Equal(v, b) }) {
				return fmt.Errorf("a sample is given %v beyond it, which is a value of it", b)
			}
		}
		return values.check()
	case record:
		if err := checkFieldNames(d.fields); err != nil {
			return err
		}
		for _, f := range d.fields {
			if f.Domain.shape == onDemandRecord {
				return fmt.Errorf("a record is given an on_demand_record for %s; build it by OnDemandRecord instead", f.Name)
			}
			if err := f.Domain.check(); err != nil {
				return err
			}
		}
	case onDemandRecord:
		if err := checkFieldNames(d.fields); err != nil {
			return err
		}
		for _, f := range d.fields {
			if err := f.Domain.check(); err != nil {
				return err
			}
		}
	case partialMap:
		for _, p := range d.parts {
			if p.shape == onDemandRecord {
				return fmt.Errorf("a partial map is given an on_demand_record; give it a listed type")
			}
			if err := p.check(); err != nil {
				return err
			}
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// checkFieldNames says why fields are not the fields of a record: a name
// given twice.
func checkFieldNames(fields []Field) error {
	for i, f := range fields {
		if slices.ContainsFunc(fields[:i], func(g Field) bool { return g.Name == f.Name }) {
			return fmt.Errorf("a record is given the field %s twice", f.Name)
		}
	}
	return nil
}
