// Package core is the constructors of docs/CLAUSE_DESIGN.md — composition,
// hiding and promotion — on diagrams whose clauses are in the csdf/clause
// representation, and the meaning they are tested against: a diagram
// expanded over finite types into an LTS (csdf/lts).
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/types"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
)

// Tau is the channel of an internal event.
const Tau = "tau"

// Field is a field of an event: received (?Name) or sent (!Name).
type Field struct {
	Send bool
	Name string
}

// Dir is how a label writes f's direction: "!" for a field sent, "?" for
// one received.
func (f Field) Dir() string {
	if f.Send {
		return "!"
	}
	return "?"
}

// FieldOfDir is the field named name whose direction dir writes, as Dir
// does; any other dir is an error.
func FieldOfDir(dir, name string) (Field, error) {
	f, err := fieldOfDir(dir, name)
	if err != nil {
		return Field{}, fmt.Errorf("core.FieldOfDir: %w", err)
	}
	return f, nil
}

func fieldOfDir(dir, name string) (Field, error) {
	switch dir {
	case "?", "!":
		return Field{Send: dir == "!", Name: name}, nil
	}
	return Field{}, fmt.Errorf("the field %s has the direction %q, neither ? nor !", name, dir)
}

// Event is a channel with its fields.
type Event struct {
	Channel string
	Fields  []Field
}

// SameShape says whether e and o are on one channel with fields of the
// same directions, in order, whatever their names.
func (e Event) SameShape(o Event) bool {
	if e.Channel != o.Channel || len(e.Fields) != len(o.Fields) {
		return false
	}
	for i := range e.Fields {
		if e.Fields[i].Send != o.Fields[i].Send {
			return false
		}
	}
	return true
}

// Edge is a transition: Src --> Dst : Event ; Guard ; Post. Drawn are the
// positions the edge was drawn at, for a reader of a report alone: outside
// the meaning of the edge, empty for an edge drawn nowhere, such as one a
// constructor built; they outlive a JSON round trip. Moves are, for an edge
// of a promoted diagram, the moves of local edges it is made of: one for an
// edge of a family alone, one per target for a sync, none for a
// hand-written edge; like Drawn, they are outside the meaning of the edge,
// for a reader that shows the local diagrams. Hints are the author's hints
// on the post (Hints), the zero Hints for none.
type Edge struct {
	Src, Dst    string
	Event       Event
	Guard, Post clause.And
	Hints       Hints
	Drawn       []Position
	Moves       []Move
}

// Position is where a reader read an edge: the File it read, as it was
// given (the path an !include writes, as written, for a local diagram; "-"
// for standard input), and the Line there, from 1.
type Position struct {
	File string
	Line int
}

// String is p as the tools name a position: "<file>:L<line>".
func (p Position) String() string { return fmt.Sprintf("%s:L%d", p.File, p.Line) }

// Where is drawn as the tools name several positions: each as
// Position.String names it, in order, joined by ", "; "" for none.
func Where(drawn []Position) string {
	out := make([]string, len(drawn))
	for i, p := range drawn {
		out[i] = p.String()
	}
	return strings.Join(out, ", ")
}

// DrawnNote is drawn as a report notes it after an edge: " (" + Where +
// ")", or "" for an edge drawn nowhere.
func DrawnNote(drawn []Position) string {
	if len(drawn) == 0 {
		return ""
	}
	return " (" + Where(drawn) + ")"
}

// First is the position an edge was first drawn at, the one a single
// place names: the zero Position for one drawn nowhere.
func First(drawn []Position) Position {
	if len(drawn) == 0 {
		return Position{}
	}
	return drawn[0]
}

// Merged are the positions of sides, one edge made of several: those of
// the first side before those of the next, each position once, where it
// is first seen.
func Merged(sides ...[]Position) []Position {
	var out []Position
	for _, side := range sides {
		for _, p := range side {
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	return out
}

// DrawnAt are the positions of what a reader read on line of file: none
// for line 0, which is no line.
func DrawnAt(file string, line int) []Position {
	if line == 0 {
		return nil
	}
	return []Position{{File: file, Line: line}}
}

// LineIn is the line of the first position of drawn in file, for a reader
// of one file: 0, which is no line, when drawn has none there.
func LineIn(drawn []Position, file string) int {
	for _, p := range drawn {
		if p.File == file {
			return p.Line
		}
	}
	return 0
}

// Omega is the state after an end edge's ✓, in which nothing happens: no
// diagram has it, since an end edge leads to no state of its own
// (docs/CLAUSE_DESIGN.md, termination), and no report names it. It is
// spelled as no state ID is (ident.Is), so it is no state of any diagram.
const Omega = "[Ω]"

// Pseudo is the pseudo-state a diagram draws for its start and its ends,
// [*]: the start edge is Pseudo --> Init and an end edge Src --> Pseudo.
// It is no state, and no event.
const Pseudo = "[*]"

// End is an end edge: Src --> [*], drawn at Drawn, as Edge.Drawn is. It
// has no guard (docs/CLAUSE_DESIGN.md).
type End struct {
	Src   string
	Drawn []Position
}

// Diagram is a diagram whose clauses are formulas. States are its states;
// Vars gives the state variables of those that hold any; Init is the state
// the start edge leads to and InitPost the post of that edge; Ends are its
// end edges, which only promotion reads, as deletions. Assumes are what its
// runs as a whole are assumed to satisfy, outside its meaning
// (docs/CLAUSE_DESIGN.md). Name and Labels are for the reader alone, outside
// its meaning too: the title of the diagram, and the label of each state
// labelled apart from its ID.
type Diagram struct {
	Name   string
	Labels map[string]string
	States []string
	Vars   map[string][]string
	// Types are the types the state lines declare, of each variable one
	// for the whole diagram (docs/CLAUSE_DESIGN.md, Types).
	Types map[string]types.Type
	// Channels are the channels the channel notes declare, each with the
	// types of its fields in order.
	Channels map[string][]types.Type
	Init     string
	InitPost clause.And
	// InitHints are the hints on the start edge's post, as Edge.Hints.
	InitHints Hints
	// InitDrawn are the positions the start edge was drawn at, as
	// Edge.Drawn are.
	InitDrawn []Position
	Edges     []Edge
	Ends      []End
	Assumes   []Assumption
	// Families are, for a promoted diagram, the local states of the family
	// whose instances each map holds: what an instance in the map may be
	// (docs/PROMOTION.md). A diagram no promotion made has none.
	Families []FamilyStates
	// Observes is, for a local diagram, what a clause of the global diagram
	// may read of its instances (docs/PROMOTION.md, Observations); nil when
	// it declares nothing, and everything is observed.
	Observes *Observation
	// Language is the language of the glue that rendered the diagram's
	// markers, as its CSDF-LANGUAGE line records it; nil when it records
	// none (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).
	Language *Language
	// PostMode is how the diagram's posts read
	// (docs/NEXT_STATE_FUNCTIONS.md).
	PostMode PostMode
	// Annotations are what a pass over the diagram's JSON found and a later
	// pass or a driver reads, each by the name of the pass that wrote it;
	// nil for none. They carry no meaning: a pass changing what one says
	// drops it.
	Annotations map[string]json.RawMessage
}

// PostMode is how a diagram's posts are read (docs/NEXT_STATE_FUNCTIONS.md).
// Its zero value names no post mode: a tool building a diagram says how
// its posts read, and a diagram naming none is refused where it is
// written.
type PostMode int

const (
	// PostModePredicate is a diagram whose posts are predicates over the
	// state before and after the step.
	PostModePredicate PostMode = iota + 1
	// PostModeNextStateFunc is a diagram each of whose posts is a
	// next-state function, of the state before the step to the states
	// after it, written in the glue's language.
	PostModeNextStateFunc
)

// String is m as CSDF-POST-MODE and the diagram JSON write it.
// A value naming no post mode is written as such, never as a mode.
func (m PostMode) String() string {
	switch m {
	case PostModePredicate:
		return "predicate"
	case PostModeNextStateFunc:
		return "next-state-func"
	}
	return fmt.Sprintf("PostMode(%d)", int(m))
}

// ParsePostMode is the post mode s writes, as String writes it.
func ParsePostMode(s string) (PostMode, error) {
	for _, m := range AllPostModes {
		if m.String() == s {
			return m, nil
		}
	}
	return 0, fmt.Errorf("the post mode %q is neither %s nor %s", s, PostModePredicate, PostModeNextStateFunc)
}

// PostModes are the post modes a reader accepts, a diagram in another
// refused.
type PostModes []PostMode

// PredicatePostModes are the post modes of a reader that reads every post
// as a predicate.
var PredicatePostModes = PostModes{PostModePredicate}

// AllPostModes are the post modes of a reader that judges each post by
// the mode of its diagram.
var AllPostModes = PostModes{PostModePredicate, PostModeNextStateFunc}

// Named is nil when m names a post mode, and otherwise refuses it: a
// diagram naming none is never written.
func (m PostMode) Named() error {
	if !AllPostModes.Accepts(m) {
		return fmt.Errorf("the diagram names no post mode: %s", m)
	}
	return nil
}

// Accepts reports whether m is one of ms.
func (ms PostModes) Accepts(m PostMode) bool { return slices.Contains(ms, m) }

// Language is the language Name of a glue and the Version of its marker
// spellings.
type Language struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Observation is what a local diagram declares a global clause may read of
// an instance, in the order it declares them: views, each a named set of
// local states, and state variables. Whether the instance exists is always
// observed.
type Observation struct {
	Observables []Observable
}

// Observation is what a clause of a global diagram may read of an instance
// of d: the observation d declares, or, when it declares none, a view of
// each state but its start state, named after it and of it alone, and every
// variable.
func (d *Diagram) Observation() *Observation {
	if d.Observes != nil {
		return d.Observes
	}
	o := &Observation{}
	for _, s := range d.States {
		if s != d.Init {
			o.Observables = append(o.Observables, Observable{Name: s, States: []string{s}})
		}
	}
	for _, v := range d.varNames() {
		o.Observables = append(o.Observables, Observable{Name: v})
	}
	return o
}

// unobserved are the state variables of d its observation does not
// declare, in order.
func (d *Diagram) unobserved() []string {
	o := d.Observation()
	var out []string
	for _, v := range d.varNames() {
		if !o.Observes(v) {
			out = append(out, v)
		}
	}
	return out
}

// varNames are the state variables of d, each once, in the order its
// states hold them.
func (d *Diagram) varNames() []string {
	var vars []string
	for _, s := range d.States {
		for _, v := range d.Vars[s] {
			if !slices.Contains(vars, v) {
				vars = append(vars, v)
			}
		}
	}
	return vars
}

// Observable is one declaration of an observation: the view Name of the
// local states States, or, when States is nil, the state variable Name.
type Observable struct {
	Name   string
	States []string
}

// IsView says whether d declares a view rather than a variable.
func (d Observable) IsView() bool { return d.States != nil }

// View is the states of the view name; ok is false when o declares no such
// view.
func (o *Observation) View(name string) (states []string, ok bool) {
	for _, d := range o.Observables {
		if d.IsView() && d.Name == name {
			return d.States, true
		}
	}
	return nil, false
}

// Observes says whether o declares the state variable v.
func (o *Observation) Observes(v string) bool {
	return slices.ContainsFunc(o.Observables, func(d Observable) bool { return !d.IsView() && d.Name == v })
}

// within is o in the diagram d, cut from the one o was declared in: each
// view keeps the states d has, an empty view staying, and a variable no
// state of d holds is dropped; nil for no observation.
func (o *Observation) within(d *Diagram) *Observation {
	if o == nil {
		return nil
	}
	held := map[string]bool{}
	for _, vs := range d.Vars {
		for _, v := range vs {
			held[v] = true
		}
	}
	out := &Observation{}
	for _, ob := range o.Observables {
		if !ob.IsView() {
			if held[ob.Name] {
				out.Observables = append(out.Observables, ob)
			}
			continue
		}
		kept := []string{}
		for _, s := range ob.States {
			if slices.Contains(d.States, s) {
				kept = append(kept, s)
			}
		}
		out.Observables = append(out.Observables, Observable{Name: ob.Name, States: kept})
	}
	return out
}

// Views are the names of the views of o, in the order it declares them.
func (o *Observation) Views() []string {
	var names []string
	for _, d := range o.Observables {
		if d.IsView() {
			names = append(names, d.Name)
		}
	}
	return names
}

// FamilyStates is what an instance in the map Map may be: at one of
// States other than Init, holding that state's Vars as its fields. Init,
// the local start state, is absence: an instance there has no entry in
// the map, and it holds no variables. Key is the ID parameter of the
// promote directive (Family.ID): the name whose type is the domain of the
// map, the type of the IDs that key it.
type FamilyStates struct {
	Map    string
	Key    string
	Init   string
	States []string
	Vars   map[string][]string
	// KeyType is the type of the IDs (Family.Key), and Types the types of
	// the variables of the local states.
	KeyType types.Type
	Types   map[string]types.Type
	// Blocks are Family.Blocks, and Labels the labels of the local states
	// as the local diagram gives them, both outside the meaning.
	Blocks map[string]string
	Labels map[string]string
	// Observes is the observation of the local diagram, what a clause of
	// the diagram may read of an instance; nil when everything is.
	Observes *Observation
}

// OwnVars are the variables of state but the maps of d's families: those a
// next-state function of a promoted diagram's controller returns, the maps
// not being the controller's to write (docs/NEXT_STATE_FUNCTIONS.md,
// Promotion).
func (d *Diagram) OwnVars(state string) []string {
	return slices.DeleteFunc(slices.Clone(d.Vars[state]), func(v string) bool {
		return slices.ContainsFunc(d.Families, func(f FamilyStates) bool { return f.Map == v })
	})
}

// Locals are the local names a next-state term of an instance moving from
// source to target binds (docs/NEXT_STATE_FUNCTIONS.md, Promotion): the
// variables of source, then those of target it does not hold, in the order
// each declares them.
func (f FamilyStates) Locals(source, target string) []string {
	var locals []string
	for _, s := range []string{source, target} {
		for _, v := range f.Vars[s] {
			if !slices.Contains(locals, v) {
				locals = append(locals, v)
			}
		}
	}
	return locals
}

// clone is f sharing no slice or map with it.
func (f FamilyStates) clone() FamilyStates {
	vars := make(map[string][]string, len(f.Vars))
	for s, vs := range f.Vars {
		vars[s] = slices.Clone(vs)
	}
	return FamilyStates{Map: f.Map, Key: f.Key, Init: f.Init, States: slices.Clone(f.States), Vars: vars, KeyType: f.KeyType, Types: maps.Clone(f.Types), Blocks: maps.Clone(f.Blocks), Labels: maps.Clone(f.Labels), Observes: f.Observes}
}

// observesAt says whether an instance of f at the state s observes the
// variable v: s holds v and the observation declares it, every variable
// when it declares nothing.
func (f FamilyStates) observesAt(s, v string) bool {
	return slices.Contains(f.Vars[s], v) && (f.Observes == nil || f.Observes.Observes(v))
}

// cloneFamilies are fs, each cloned.
func cloneFamilies(fs []FamilyStates) []FamilyStates {
	var out []FamilyStates
	for _, f := range fs {
		out = append(out, f.clone())
	}
	return out
}

// FamiliesWellFormed reports, as an error, a family of d of a map no state
// of d holds, two families of one map, or a family whose start state or
// variables are of no state of it, or whose start state holds variables.
func (d *Diagram) FamiliesWellFormed() error {
	seen := map[string]bool{}
	for _, f := range d.Families {
		if seen[f.Map] {
			return fmt.Errorf("two families of %s", f.Map)
		}
		seen[f.Map] = true
		if f.Key == "" {
			return fmt.Errorf("the family of %s: no key names the IDs of its map", f.Map)
		}
		held := false
		for _, vs := range d.Vars {
			held = held || slices.Contains(vs, f.Map)
		}
		if !held {
			return fmt.Errorf("the family of %s: %s is no variable of any state", f.Map, f.Map)
		}
		if !slices.Contains(f.States, f.Init) {
			return fmt.Errorf("the family of %s: its start state %s is none of its states", f.Map, f.Init)
		}
		for _, s := range slices.Sorted(maps.Keys(f.Vars)) {
			if !slices.Contains(f.States, s) {
				return fmt.Errorf("the family of %s: variables of %s, which is none of its states", f.Map, s)
			}
		}
		if len(f.Vars[f.Init]) > 0 {
			return fmt.Errorf("the family of %s: its start state %s, which is absence, holds variables", f.Map, f.Init)
		}
	}
	return nil
}

// Assumption is one assume note: ID names the note, Text is what it
// assumes, which no clause can say.
type Assumption struct {
	ID, Text string
}

// label is what s is labelled: its label, or its ID.
func (d *Diagram) label(s string) string {
	if l, ok := d.Labels[s]; ok {
		return l
	}
	return s
}

// StatesDeclared reports, as an error, a state d names but does not declare.
func (d *Diagram) StatesDeclared() error {
	has := func(s string) bool { return slices.Contains(d.States, s) }
	if !has(d.Init) {
		return fmt.Errorf("no state %s, which the start edge leads to", d.Init)
	}
	for s := range d.Vars {
		if !has(s) {
			return fmt.Errorf("no state %s, which holds variables", s)
		}
	}
	for _, e := range d.Ends {
		if !has(e.Src) {
			return fmt.Errorf("no state %s, which an end edge leaves", e.Src)
		}
	}
	for _, e := range d.Edges {
		for _, s := range []string{e.Src, e.Dst} {
			if !has(s) {
				return fmt.Errorf("no state %s, which the edge on %s names", s, e.Event.Channel)
			}
		}
	}
	return nil
}

// NamesWellFormed reports, as an error, a name d gives that the identifier
// rule refuses (docs/SYNTAX.md): a state, a variable, a channel, a field,
// an assumption, or a family's map, key or local state; or an event that
// repeats a field name (FieldsDistinct).
func (d *Diagram) NamesWellFormed() error {
	if err := ident.CheckAll(d.States...); err != nil {
		return fmt.Errorf("a state: %w", err)
	}
	for _, vs := range d.Vars {
		if err := ident.CheckAll(vs...); err != nil {
			return fmt.Errorf("a variable: %w", err)
		}
	}
	for _, e := range d.Edges {
		if err := ident.Check(e.Event.Channel); err != nil {
			return fmt.Errorf("%s --> %s: the channel: %w", e.Src, e.Dst, err)
		}
		for _, f := range e.Event.Fields {
			if err := ident.Check(f.Name); err != nil {
				return fmt.Errorf("%s --> %s : %s: a field: %w", e.Src, e.Dst, e.Event.Channel, err)
			}
		}
		if err := e.Event.fieldsDistinct(); err != nil {
			return fmt.Errorf("%s --> %s: %w", e.Src, e.Dst, err)
		}
	}
	for _, a := range d.Assumes {
		if err := ident.Check(a.ID); err != nil {
			return fmt.Errorf("an assumption: %w", err)
		}
	}
	for _, f := range d.Families {
		if err := ident.CheckAll(append([]string{f.Map, f.Key, f.Init}, f.States...)...); err != nil {
			return fmt.Errorf("the family of %s: %w", f.Map, err)
		}
		for _, vs := range f.Vars {
			if err := ident.CheckAll(vs...); err != nil {
				return fmt.Errorf("the family of %s: a variable: %w", f.Map, err)
			}
		}
	}
	return nil
}

// WellFormed reports, as an error, the first rule of the diagram d breaks,
// checked in this order.
func (d *Diagram) WellFormed() error {
	for _, rule := range []func() error{
		d.StatesDeclared,
		d.FamiliesWellFormed,
		d.NamesWellFormed,
		d.ClausesWellFormed,
		d.EndsAlone,
		d.EdgesDistinct,
		d.AtsWellFormed,
		d.NamesBound,
	} {
		if err := rule(); err != nil {
			return err
		}
	}
	return nil
}

// ClausesWellFormed reports, as an error, a clause of d that is not well
// formed (clause.WellFormed).
func (d *Diagram) ClausesWellFormed() error {
	if err := clause.WellFormed(d.InitPost); err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	for _, e := range d.Edges {
		for _, c := range []clause.And{e.Guard, e.Post} {
			if err := clause.WellFormed(c); err != nil {
				return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
			}
		}
	}
	return nil
}

// EndsAlone reports, as an *EndBesideError, an end edge of d from a state
// with another edge out (EdgeOutOf).
func (d *Diagram) EndsAlone() error {
	srcs := Sources(d.Edges, Edge.Source)
	for _, e := range d.Ends {
		if i, ok := EdgeOutOf(e.Src, srcs); ok {
			o := d.Edges[i]
			return &EndBesideError{End: e.Name(), Edge: o.Name()}
		}
	}
	return nil
}

// NamesBound reports, as an error, a free name a clause of d reads that
// nothing binds (docs/CLAUSE_DESIGN.md, "Literals"): before the step a
// state variable of the source or a field of the event, after it a state
// variable of the target. A variable ∃ binds is no free name, and an
// environment function is applied, never read as a name; so a name that
// is none of these is a slip, such as a literal written as a name, never
// a free parameter.
func (d *Diagram) NamesBound() error {
	start := scope{src: "before the start", dst: "of " + d.Init, after: d.Vars[d.Init]}
	if err := start.check("post", d.InitPost); err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	for _, e := range d.Edges {
		sc := scope{src: "of " + e.Src, before: d.Vars[e.Src], dst: "of " + e.Dst, after: d.Vars[e.Dst]}
		for _, f := range e.Event.Fields {
			sc.fields = append(sc.fields, f.Name)
		}
		if err := sc.check("guard", e.Guard); err != nil {
			return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
		}
		if err := sc.check("post", e.Post); err != nil {
			return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
		}
	}
	return nil
}

// scope is what binds the free names of a clause: before the step the
// variables before of the state src names and the fields of the event,
// after it the variables after of the state dst names.
type scope struct {
	src, dst      string
	before, after []string
	fields        []string
}

// check is NamesBound of the clause c, what it is.
func (sc scope) check(what string, c clause.And) error {
	for _, v := range clause.FreeVars(c) {
		if v.Primed {
			if !slices.Contains(sc.after, v.Name) {
				return fmt.Errorf("the %s reads %s', which is no state variable %s", what, v.Name, sc.dst)
			}
			continue
		}
		if !slices.Contains(sc.before, v.Name) && !slices.Contains(sc.fields, v.Name) {
			return fmt.Errorf("the %s reads %s, which is no state variable %s, no field of the event and bound by no ∃", what, v.Name, sc.src)
		}
	}
	return nil
}

// BindersApart reports, as an error, an ∃ of a clause of d that binds a
// name the clause could otherwise read (docs/CLAUSE_DESIGN.md, Binding): a
// state variable of the source or the target, a field of the event, or an
// environment function a clause of d applies. Such an ∃ is no error of the
// meaning, its variable being an index, but an author who writes it reads
// one name as two things. Tools bind with hints only, chosen apart when a
// clause is printed, so only an authored diagram is held to this.
func (d *Diagram) BindersApart() error {
	fns := d.FunctionNames()
	if err := d.startScope().apart(d.InitPost, fns); err != nil {
		return fmt.Errorf("%s: the start edge: %w", Where(d.InitDrawn), err)
	}
	for _, e := range d.Edges {
		sc := d.edgeScope(e)
		for _, c := range []clause.And{e.Guard, e.Post} {
			if err := sc.apart(c, fns); err != nil {
				return fmt.Errorf("%s: %s --> %s : %s: %w", Where(e.Drawn), e.Src, e.Dst, e.Event.Label(), err)
			}
		}
	}
	return nil
}

// FunctionNames are the names of the environment functions the clauses of
// d apply, each once.
func (d *Diagram) FunctionNames() []string {
	var fns []string
	for _, c := range d.clauses() {
		for _, f := range clause.FunctionNames(c) {
			if !slices.Contains(fns, f) {
				fns = append(fns, f)
			}
		}
	}
	return fns
}

func (d *Diagram) startScope() scope {
	return scope{dst: "of " + d.Init, after: d.Vars[d.Init]}
}

func (d *Diagram) edgeScope(e Edge) scope {
	sc := scope{src: "of " + e.Src, before: d.Vars[e.Src], dst: "of " + e.Dst, after: d.Vars[e.Dst]}
	for _, f := range e.Event.Fields {
		sc.fields = append(sc.fields, f.Name)
	}
	return sc
}

// apart is BindersApart of the clause c, fns the environment functions of
// the diagram.
func (sc scope) apart(c clause.And, fns []string) error {
	return BindersApartFrom(c, func(h string) string {
		switch {
		case slices.Contains(sc.before, h):
			return "a state variable " + sc.src
		case slices.Contains(sc.after, h):
			return "a state variable " + sc.dst
		case slices.Contains(sc.fields, h):
			return "a field of the event"
		case slices.Contains(fns, h):
			return "an environment function"
		}
		return ""
	})
}

// BindersApartFrom reports, as an error, an ∃ of c binding a name that
// taken says what it is of, by a phrase such as "a field of the event";
// taken gives "" for a name that is free to bind.
func BindersApartFrom(c clause.And, taken func(name string) string) error {
	for _, h := range clause.BinderHints(c) {
		if what := taken(h); what != "" {
			return fmt.Errorf("the construct `exists` binds %s, which is %s; give it another name", h, what)
		}
	}
	return nil
}

// AtsWellFormed reports, as an error, a construct `at` of an entry of a family's map
// at a state that is none of the family's, or at its start state, which is
// absence (said with the construct `notin`).
func (d *Diagram) AtsWellFormed() error {
	if err := d.atsIn(d.InitPost); err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	for _, e := range d.Edges {
		for _, c := range []clause.And{e.Guard, e.Post} {
			if err := d.atsIn(c); err != nil {
				return fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, e.Event.Channel, err)
			}
		}
	}
	return nil
}

// atsIn is AtsWellFormed of the clause c.
func (d *Diagram) atsIn(c clause.And) error {
	for _, f := range c.Conjuncts {
		switch f := f.(type) {
		case clause.Exists:
			if err := d.atsIn(f.Body); err != nil {
				return err
			}
		case clause.Builtin:
			if f.Op != clause.OpAt || len(f.Args) == 0 {
				continue
			}
			ix, ok := f.Args[0].(clause.Index)
			if !ok {
				continue
			}
			m, ok := ix.Map.(clause.Free)
			if !ok {
				continue
			}
			i := slices.IndexFunc(d.Families, func(x FamilyStates) bool { return x.Map == m.Name })
			if i < 0 {
				continue
			}
			fam := d.Families[i]
			for _, s := range f.States {
				if !slices.Contains(fam.States, s) {
					prime := ""
					if m.Primed {
						prime = "'"
					}
					return fmt.Errorf("the construct `at` of %s%s[…] names %s, but %s is no state of the family of %s", m.Name, prime, strings.Join(f.States, ", "), s, m.Name)
				}
				if s == fam.Init {
					return fmt.Errorf("%s is the start state of the family of %s, which is absence; say the construct `notin`", s, m.Name)
				}
			}
		}
	}
	return nil
}

// ErrClauseWithoutLanguage refuses a clause of a diagram recording no language: every
// diagram a glue reads records its glue's (docs/NO_BUILTIN_SYNTAX.md, The
// language of a CSDF).
var ErrClauseWithoutLanguage = errors.New("the diagram holds a clause but records no language: record it by csdflint -rewrite -evaluator LANG=CMD, which writes the line ' CSDF-LANGUAGE NAME VERSION of the glue (docs/NO_BUILTIN_SYNTAX.md)")

// RequireLanguage refuses d with ErrClauseWithoutLanguage when it holds a guard or a
// post but records no language; a diagram of events alone gives a glue
// nothing to read and need record none.
func (d *Diagram) RequireLanguage() error {
	if d.Language != nil {
		return nil
	}
	for _, c := range d.clauses() {
		if len(c.Conjuncts) > 0 {
			return ErrClauseWithoutLanguage
		}
	}
	return nil
}

// clauses are every guard and post of d.
func (d *Diagram) clauses() []clause.And {
	fs := []clause.And{d.InitPost}
	for _, e := range d.Edges {
		fs = append(fs, e.Guard, e.Post)
	}
	return fs
}

// Received are the names of the fields e receives, in order: those the
// environment offers, or for a tau the diagram chooses.
func (e Event) Received() []string {
	names := []string{}
	for _, f := range e.Fields {
		if !f.Send {
			names = append(names, f.Name)
		}
	}
	return names
}

// ReceivesOver reports whether a field named field, received by an edge,
// names a variable of one of the states vars lists, over which it would
// bind: a received field must be named apart from the variables of the
// states of its edge.
func ReceivesOver(field string, vars ...[]string) bool {
	for _, vs := range vars {
		if slices.Contains(vs, field) {
			return true
		}
	}
	return false
}

// ParseEvent reads an event written as a label is (Label), as
// SplitEvent takes it apart: a channel, then ?x for each field
// received and !x for each sent, in order, where x is the field's name or
// the value it carries. An x that is empty is refused; neither it nor the
// channel may hold ? or !.
func ParseEvent(text string) (Event, error) {
	channel, parts, err := SplitEvent(text, FieldNameOrValue)
	if err != nil {
		return Event{}, fmt.Errorf("core.ParseEvent: %w", err)
	}
	e := Event{Channel: channel}
	for _, p := range parts {
		e.Fields = append(e.Fields, Field{Send: p.Send, Name: p.Name})
	}
	return e, nil
}

// FormatEvent writes e as taken, as ParseEvent reads it back: its
// channel, then ? or ! and values[i] for its i-th field, in order. A
// count of values other than of the fields, and a value ParseEvent would
// not read back as it is, empty, holding ? or !, or begun or ended by a
// space, are refused.
func FormatEvent(e Event, values []string) (string, error) {
	if len(values) != len(e.Fields) {
		return "", fmt.Errorf("core.FormatEvent: %s: %d values for %d fields", e.Label(), len(values), len(e.Fields))
	}
	var sb strings.Builder
	sb.WriteString(e.Channel)
	for i, f := range e.Fields {
		v := values[i]
		if v == "" || strings.ContainsAny(v, "?!") || strings.TrimSpace(v) != v {
			return "", fmt.Errorf("core.FormatEvent: %s: the value %q of the field %s cannot be written in an event", e.Label(), v, f.Name)
		}
		sb.WriteString(f.Dir())
		sb.WriteString(v)
	}
	return sb.String(), nil
}

// fieldsDistinct is FieldsDistinct of e's fields.
func (e Event) fieldsDistinct() error {
	parts := make([]EventField, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = EventField{Send: f.Send, Name: f.Name}
	}
	return FieldsDistinct(e.Label(), parts)
}

// Label is e as a diagram writes it: its channel, then ?name for each field
// it receives and !name for each it sends, in order.
func (e Event) Label() string {
	var sb strings.Builder
	sb.WriteString(e.Channel)
	for _, f := range e.Fields {
		sb.WriteString(f.Dir())
		sb.WriteString(f.Name)
	}
	return sb.String()
}

// UnnamedAfter are the variables of vars that post does not name after the
// step (clause.PrimedNames), in the order of vars: constrained by nothing,
// each may be any value of its type after the step.
func UnnamedAfter(post clause.And, vars []string) []string {
	named := clause.PrimedNames(post)
	var free []string
	for _, v := range vars {
		if !slices.Contains(named, v) {
			free = append(free, v)
		}
	}
	return free
}

// ResolvePostMode is the post mode of a diagram recording recorded, by its
// CSDF-POST-MODE line, "" for none, where the option -post-mode gives
// given, nil for none, resolved by the rule of every directive
// (ResolveDirective): next-state-func when neither gives one.
func ResolvePostMode(recorded string, given *PostMode) (PostMode, error) {
	return resolvePostMode(recorded, given, PostModeNextStateFunc)
}

// RewritePostMode is the post mode a rewrite records in a diagram
// recording recorded, by its CSDF-POST-MODE line, "" for none, where the
// option -post-mode gives given, nil for none, resolved by the rule of
// every directive (ResolveDirective): predicate when neither gives one,
// since a diagram written before the post mode is in predicate posts
// (docs/DIRECTIVES.md). It differs from ResolvePostMode, which reads such
// a diagram in next-state-func.
func RewritePostMode(recorded string, given *PostMode) (PostMode, error) {
	return resolvePostMode(recorded, given, PostModePredicate)
}

// resolvePostMode is the post mode recorded and given resolve to by
// ResolveDirective, def when neither gives one.
func resolvePostMode(recorded string, given *PostMode, def PostMode) (PostMode, error) {
	var fromDiagram, fromCLI *string
	if recorded != "" {
		fromDiagram = &recorded
	}
	if given != nil {
		name := given.String()
		fromCLI = &name
	}
	name, err := ResolveDirective("CSDF-POST-MODE", "-post-mode", fromDiagram, fromCLI, def.String())
	if err != nil {
		return 0, err
	}
	return ParsePostMode(name)
}
