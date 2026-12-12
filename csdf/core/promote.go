package core

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// Family is a promoted family: its instances live in the map Map, an
// instance ID is written ID, and an instance runs Local. Local's start state
// means that the instance does not exist (docs/PROMOTION.md, the
// local-diagram contract): it holds no state variables and has no
// self-loop, an edge out of it creates an instance, an edge into it deletes
// one, and Local has no end edge. An instance that does not exist has no
// entry in the map. Frozen are the modes in which the family holds its map
// but takes no event (docs/CLAUSE_DESIGN.md). Key is the type of the IDs
// and Val the type of one instance, as the title of a <<promote>> block
// writes them, (ID : Key) ⇸ Val: the map is of the type Key ⇸ Val. Blocks
// are, by mode, the alias of the <<promote>> block that draws the family
// there, for a reader that shows the local diagrams; outside the meaning.
type Family struct {
	Map, ID  string
	Key, Val types.Type
	Local    *Diagram
	Frozen   []string
	Blocks   map[string]string
}

// States is what an instance of f may be: the local states of f.Local and
// the variables of each, under the map f.Map keyed by f.ID.
func (f Family) States() FamilyStates {
	vars := map[string][]string{}
	for _, s := range f.Local.States {
		if vs := f.Local.Vars[s]; len(vs) > 0 {
			vars[s] = slices.Clone(vs)
		}
	}
	return FamilyStates{Map: f.Map, Key: f.ID, KeyType: f.Key, Init: f.Local.Init, States: slices.Clone(f.Local.States), Vars: vars, Types: maps.Clone(f.Local.Types), Blocks: maps.Clone(f.Blocks), Labels: maps.Clone(f.Local.Labels), Observes: f.Local.Observes}
}

// movesIn says whether f takes its events in mode.
func (f Family) movesIn(mode string) bool { return !slices.Contains(f.Frozen, mode) }

// Target is one occurrence in a sync: an instance of the family of Map,
// bound to the ID variable ID, taking the local event Event.
type Target struct {
	Map, ID, Event string
}

// Sync is a global event Event taken by its Targets together. Guard is a
// clause of the global diagram on it, over the maps and the IDs of the
// targets: what it reads of a bound instance is carried by the event
// (docs/CLAUSE_DESIGN.md).
type Sync struct {
	Event   string
	Guard   clause.And
	Targets []Target
}

// Constrain is a guard conjoined onto every generated edge that matches
// Event in channel and the directions of its fields (docs/PROMOTION.md). Its
// field names are what Guard reads, beside the maps.
type Constrain struct {
	Event Event
	Guard clause.And
}

// Promotion is a global diagram whose states, its Modes, hold the maps of
// its Families, Init being the mode the start edge leads to, with Syncs
// among them and Constrains on them. Edges are its hand-written edges
// between modes, a controller's own steps (docs/CLAUSE_DESIGN.md).
// Vars are the controller's own variables each mode holds, beside the
// maps (docs/CLAUSE_DESIGN.md). InitPost is the post the author wrote on
// the global start edge, which may only say that maps are empty, as they
// start, and give the start mode's controller variables their values.
// Assumes are the assume notes of the global diagram, which the expansion
// carries. Labels label the modes, and Name, what follows @startuml, the
// diagram, for the reader alone.
type Promotion struct {
	Name    string
	Labels  map[string]string
	Assumes []Assumption
	Modes   []string
	Vars    map[string][]string
	// Types are the types of the controller's own variables, and Channels
	// the channels of its hand-written edges, as the global diagram
	// declares them.
	Types      map[string]types.Type
	Channels   map[string][]types.Type
	Init       string
	InitPost   clause.And
	InitHints  Hints
	Edges      []Edge
	Families   []Family
	Syncs      []Sync
	Constrains []Constrain
	Inputs     []InputFunction
	// Language is the language the global diagram and its local diagrams
	// record, nil when none does (Diagram.Language).
	Language *Language
	// PostMode is how the posts of the global diagram and of its local
	// diagrams read, one mode for them all (Diagram.PostMode).
	PostMode PostMode
}

// InputFunction is a CSDF-INPUTS line of a global diagram, at Line: on
// every edge of the promoted diagram on Channel, the received fields at
// Positions, from 1 in the order of the promoted event's fields, are among
// the valuations Function returns of the state variables of the edge's
// source (docs/NEXT_STATE_FUNCTIONS.md, A global input function).
type InputFunction struct {
	Channel, Function string
	Positions         []int
	Line              int
}

// Promote is the global diagram of p (docs/CLAUSE_DESIGN.md, a constructor):
// ⟦Promote(p)⟧ is the instances of every family interleaved, each running
// its local diagram with its own events renamed e to e.i, synchronised on
// the syncs, each instance at its local start state, absent from the map,
// until created and after it is deleted. The posts of Local's start edge
// and of a deletion say nothing, there being no instance for them to be
// about, and are dropped with a warning (docs/PROMOTION.md). A
// local variable v of an instance bound to x is the term
// m[x].v: promotion substitutes it into the holes of the local clauses (O3),
// so that two instances of one family in one sync are told apart, and the
// sync says their IDs differ (@ne). Two moves of one map in one step chain
// through the intermediate map, bound by ∃. The families are taken by map
// name, their order in p being how the diagram was drawn.
func Promote(p Promotion) (*Diagram, []Warning, error) {
	p.Families = slices.SortedStableFunc(slices.Values(p.Families), func(a, b Family) int { return cmp.Compare(a.Map, b.Map) })
	out := &Diagram{States: slices.Clone(p.Modes), Labels: maps.Clone(p.Labels), Init: p.Init, Vars: map[string][]string{}, Assumes: slices.Clone(p.Assumes), Language: p.Language, PostMode: p.PostMode}
	out.Types = promotedTypes(p)
	ch := channelTypes{}
	for c, ts := range p.Channels {
		if err := ch.add(c, ts, nil); err != nil {
			return nil, nil, fmt.Errorf("core.Promote: %w", err)
		}
	}
	var maps []string
	var start []clause.Formula
	var warnings []Warning
	for _, f := range p.Families {
		if f.Key.IsZero() || f.Val.IsZero() {
			return nil, nil, fmt.Errorf("core.Promote: the family of %s: its IDs or its instances have no type", f.Map)
		}
		if err := lifecycle(f); err != nil {
			return nil, nil, fmt.Errorf("core.Promote: %s: %w", f.Map, err)
		}
		for _, mode := range f.Frozen {
			if !slices.Contains(p.Modes, mode) {
				return nil, nil, fmt.Errorf("core.Promote: %s is frozen in %s, which is no mode", f.Map, mode)
			}
			warnings = append(warnings, Warning{Level: Info, Map: f.Map, Text: "frozen in " + mode + ": it takes no event there"})
		}
		warnings = append(warnings, dropped(f)...)
		maps = append(maps, f.Map)
		out.Families = append(out.Families, f.States())
		start = append(start, clause.Builtin{Op: clause.OpEmpty, Args: []clause.Term{clause.Free{Name: f.Map, Primed: true}}})
	}
	p, err := p.Observed()
	if err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	if err := controllerVars(p, maps); err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	for _, mode := range p.Modes {
		for _, v := range p.Vars[mode] {
			if _, ok := p.Types[v]; !ok {
				return nil, nil, fmt.Errorf("core.Promote: the controller variable %s has no type", v)
			}
		}
	}
	for _, mode := range p.Modes {
		out.Vars[mode] = append(slices.Clone(maps), p.Vars[mode]...)
	}
	given, err := startPost(p, maps)
	if err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	if err := CheckInitPost(p.PostMode, p.Vars, p.Init, given); err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	out.InitPost, out.InitHints = given, p.InitHints
	if p.PostMode != PostModeNextStateFunc {
		out.InitPost = Conj(clause.And{Conjuncts: start}, given)
	}
	taken := map[string]bool{}
	for _, s := range p.Syncs {
		if p.PostMode == PostModeNextStateFunc {
			// Joining the results of next-state functions is step S6
			// (docs/NEXT_STATE_FUNCTIONS.md, Order of implementation).
			return nil, nil, fmt.Errorf("core.Promote: sync %s: a sync of next-state functions is not supported yet", s.Event)
		}
		if err := clause.WellFormed(s.Guard); err != nil {
			return nil, nil, fmt.Errorf("core.Promote: sync %s: %w", s.Event, err)
		}
		for _, mode := range p.Modes {
			moves, err := syncMovesIn(p, s, mode)
			if err != nil {
				return nil, nil, fmt.Errorf("core.Promote: sync %s: %w", s.Event, err)
			}
			if !moves {
				continue
			}
			edges, err := promoteSync(p, s, mode, ch)
			if err != nil {
				return nil, nil, fmt.Errorf("core.Promote: sync %s: %w", s.Event, err)
			}
			out.Edges = append(out.Edges, edges...)
		}
		for _, tg := range s.Targets {
			taken[tg.Map+"."+tg.Event] = true
		}
	}
	for _, f := range p.Families {
		var alone []move
		for i, e := range f.Local.Edges {
			if !taken[f.Map+"."+e.Event.Channel] {
				alone = append(alone, moveOf(f, f.ID, i))
			}
		}
		for _, mode := range p.Modes {
			if !f.movesIn(mode) {
				continue
			}
			for _, m := range alone {
				edge, err := promoteAlone(p, m, mode, ch)
				if err != nil {
					return nil, nil, fmt.Errorf("core.Promote: %s: %w", f.Map, err)
				}
				out.Edges = append(out.Edges, edge)
			}
		}
	}
	if err := constrain(p, out.Edges); err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	switches, err := controlled(p, maps, out.Edges)
	if err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	out.Edges = append(out.Edges, switches...)
	if err := withGlobalInputs(p, out); err != nil {
		return nil, nil, fmt.Errorf("core.Promote: %w", err)
	}
	if len(ch) > 0 {
		out.Channels = ch
	}
	return out, warnings, nil
}

// promotedTypes are the types of the variables of the global diagram of p:
// each map of the type its family gives it, Key ⇸ Val, and the
// controller's own variables of the types p declares; nil when there is
// none.
func promotedTypes(p Promotion) map[string]types.Type {
	out := maps.Clone(p.Types)
	for _, f := range p.Families {
		if out == nil {
			out = map[string]types.Type{}
		}
		out[f.Map] = types.MapOf(f.Key, f.Val)
	}
	return out
}

// channelTypes are the channels of a global diagram, each with the types
// of its fields.
type channelTypes map[string][]types.Type

// add declares the channel c with fields of the types ts, the names of
// the fields being names, or nil when the declaration is written; a
// channel declared twice is declared alike.
func (ch channelTypes) add(c string, ts []types.Type, names []string) error {
	prev, ok := ch[c]
	if !ok {
		ch[c] = ts
		return nil
	}
	if len(prev) != len(ts) {
		return fmt.Errorf("the channel %s is declared %s and %s", c, ChannelDecl(c, prev), ChannelDecl(c, ts))
	}
	for i := range ts {
		if i < len(prev) && !prev[i].Equal(ts[i]) {
			if names != nil {
				return fmt.Errorf("the field %s of %s is of the type %s and of the type %s", names[i], c, prev[i], ts[i])
			}
			return fmt.Errorf("the channel %s is declared %s and %s", c, ChannelDecl(c, prev), ChannelDecl(c, ts))
		}
	}
	return nil
}

// fieldType is the type of the field name of the generated event on
// channel: an ID's, as ids gives it, or the one the local channels of moves
// that name it declare alike.
func fieldType(name, channel string, ids map[string]types.Type, moves []move) (types.Type, error) {
	if t, ok := ids[name]; ok {
		return t, nil
	}
	var t types.Type
	for _, m := range moves {
		for i, g := range m.e.Event.Fields {
			if g.Name != name {
				continue
			}
			u, err := m.f.Local.FieldType(m.e.Event, i)
			if err != nil {
				return types.Type{}, fmt.Errorf("%s: the local %w", channel, err)
			}
			if !t.IsZero() && !t.Equal(u) {
				return types.Type{}, fmt.Errorf("the field %s of %s is of the type %s and of the type %s", name, channel, t, u)
			}
			t = u
		}
	}
	if t.IsZero() {
		return types.Type{}, fmt.Errorf("%s: the field %s has no type", channel, name)
	}
	return t, nil
}

// declareEvent declares the channel of the generated event e, whose
// fields are the IDs ids of the types of their families' keys, then the
// fields of the local events of moves, of the types their local channels
// declare; a field that no local channel types, or that two moves give two
// types, is refused.
func (ch channelTypes) declareEvent(e Event, ids map[string]types.Type, moves []move) error {
	var ts []types.Type
	var names []string
	for _, f := range e.Fields {
		t, err := fieldType(f.Name, e.Channel, ids, moves)
		if err != nil {
			return err
		}
		ts, names = append(ts, t), append(names, f.Name)
	}
	return ch.add(e.Channel, ts, names)
}

// constrain conjoins each constrain of p onto every edge that matches its
// event in channel and field directions (docs/CLAUSE_DESIGN.md: the
// expansion of a monitor process in parallel).
// renamedTo is c's guard with each of c's fields renamed to the field of e
// at its position, all at once (docs/CLAUSE_DESIGN.md: a constrain matches by
// position).
func renamedTo(c Constrain, e Event) clause.And {
	to := map[string]string{}
	for i, fl := range c.Event.Fields {
		to[fl.Name] = e.Fields[i].Name
	}
	return clause.Normalize(clause.MapFormula(c.Guard, 0, func(u clause.Term, _ int) clause.Term {
		if v, ok := u.(clause.Free); ok {
			if n, ok := to[v.Name]; ok {
				return clause.Free{Name: n, Primed: v.Primed}
			}
		}
		return u
	}))
}

func constrain(p Promotion, edges []Edge) error {
	mapNames := map[string]bool{}
	for _, f := range p.Families {
		mapNames[f.Map] = true
	}
	for _, c := range p.Constrains {
		if err := clause.WellFormed(c.Guard); err != nil {
			return fmt.Errorf("constrain %s: %w", c.Event.Channel, err)
		}
		if len(c.Guard.Conjuncts) == 0 {
			return fmt.Errorf("constrain %s has an empty guard, which constrains nothing", c.Event.Channel)
		}
		allowed := maps.Clone(mapNames)
		controller := map[string]bool{}
		for _, vars := range p.Vars {
			for _, v := range vars {
				allowed[v], controller[v] = true, true
			}
		}
		for _, fl := range c.Event.Fields {
			if fl.Send {
				return fmt.Errorf("constrain %s sends %s: every field of a global event is ?", c.Event.Channel, fl.Name)
			}
			allowed[fl.Name] = true
		}
		for _, v := range clause.FreeVars(c.Guard) {
			if v.Primed {
				return fmt.Errorf("constrain %s reads %s', a primed name: it reads the maps as they are", c.Event.Channel, v.Name)
			}
			if !allowed[v.Name] {
				return fmt.Errorf("constrain %s reads %s, which is no map and no field of its event", c.Event.Channel, v.Name)
			}
		}
		matched := 0
		for i, e := range edges {
			if e.Event.Channel != c.Event.Channel {
				continue
			}
			if !e.Event.SameShape(c.Event) {
				return fmt.Errorf("constrain %s: a generated edge on %s has fields of another shape, which it would leave unconstrained", c.Event.Channel, c.Event.Channel)
			}
			for _, v := range clause.FreeVars(c.Guard) {
				if controller[v.Name] && !slices.Contains(p.Vars[e.Src], v.Name) {
					return fmt.Errorf("constrain %s reads %s, which %s does not hold", c.Event.Channel, v.Name, e.Src)
				}
			}
			matched++
			edges[i].Guard = Conj(e.Guard, renamedTo(c, e.Event))
		}
		if matched == 0 {
			return fmt.Errorf("constrain %s: no generated edge is on %s with fields of those directions", c.Event.Channel, c.Event.Channel)
		}
	}
	return nil
}

// controlled is the hand-written edges of p, each leaving every map
// unchanged (docs/CLAUSE_DESIGN.md): the steps of a controller that reads
// the maps as they are, receives its own fields, and writes no instance;
// in next-state-func mode its post is the controller's next-state function
// alone, the maps as they were by the meaning of promotion.
// None is on a channel of the generated edges.
func controlled(p Promotion, maps []string, generated []Edge) ([]Edge, error) {
	used := map[string]bool{}
	for _, e := range generated {
		used[e.Event.Channel] = true
	}
	var out []Edge
	for _, e := range p.Edges {
		name := fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Channel)
		for _, s := range []string{e.Src, e.Dst} {
			if !slices.Contains(p.Modes, s) {
				return nil, fmt.Errorf("%s: no mode %s", name, s)
			}
		}
		if e.Event.Channel != Tau && used[e.Event.Channel] {
			return nil, fmt.Errorf("%s: %s is a channel of the generated edges; a hand-written edge is on a channel of its own", name, e.Event.Channel)
		}
		if err := clause.WellFormed(e.Guard); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		own, err := ownPost(e.Post, maps)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		allowed := map[string]bool{}
		for _, m := range maps {
			allowed[m] = true
		}
		for _, v := range p.Vars[e.Src] {
			allowed[v] = true
		}
		for _, fl := range e.Event.Fields {
			if fl.Send {
				return nil, fmt.Errorf("%s sends %s: the controller holds nothing to send", name, fl.Name)
			}
			allowed[fl.Name] = true
		}
		for _, v := range clause.FreeVars(e.Guard) {
			if v.Primed {
				return nil, fmt.Errorf("%s reads %s', a primed name: it reads the maps as they are", name, v.Name)
			}
			if !allowed[v.Name] {
				return nil, fmt.Errorf("%s reads %s, which is no map and no field of its event", name, v.Name)
			}
		}
		for _, v := range clause.FreeVars(own) {
			switch {
			case v.Primed && !slices.Contains(p.Vars[e.Dst], v.Name):
				return nil, fmt.Errorf("%s writes %s', which %s does not hold", name, v.Name, e.Dst)
			case !v.Primed && !allowed[v.Name]:
				return nil, fmt.Errorf("%s reads %s, which is no map, no variable of %s and no field of its event", name, v.Name, e.Src)
			}
		}
		e.Post = own
		if p.PostMode != PostModeNextStateFunc {
			e.Post = Conj(Unchanged(maps), own)
		}
		out = append(out, e)
	}
	return out, nil
}

// controllerVars reports, as an error, a controller variable of p that is
// of no mode, declared twice in one, or named like a map, an instance ID
// or a field of a local event.
func controllerVars(p Promotion, maps []string) error {
	ids := map[string]bool{}
	for _, f := range p.Families {
		ids[f.ID] = true
	}
	for _, s := range p.Syncs {
		for _, tg := range s.Targets {
			ids[tg.ID] = true
		}
	}
	fields := map[string]bool{}
	for _, f := range p.Families {
		for _, e := range f.Local.Edges {
			for _, fl := range e.Event.Fields {
				fields[fl.Name] = true
			}
		}
	}
	for mode, vars := range p.Vars {
		if !slices.Contains(p.Modes, mode) {
			return fmt.Errorf("controller variables of no mode %s", mode)
		}
		for i, v := range vars {
			switch {
			case slices.Contains(vars[:i], v):
				return fmt.Errorf("the controller variable %s is declared twice in %s", v, mode)
			case fields[v]:
				return fmt.Errorf("the controller variable %s of %s is named like a field of a local event, which a clause on a generated edge reads", v, mode)
			case slices.Contains(maps, v):
				return fmt.Errorf("the controller variable %s of %s is named like a map", v, mode)
			case ids[v]:
				return fmt.Errorf("the controller variable %s of %s is named like an instance ID", v, mode)
			}
		}
	}
	return nil
}

// startPost is the part of the post of the global start edge that gives
// the start mode's controller variables their values; the rest may only
// say that maps are empty (docs/CLAUSE_DESIGN.md): every map starts
// empty, the instances being at their start states. In next-state-func
// mode it is the whole post, the controller's next-state function.
func startPost(p Promotion, maps []string) (clause.And, error) {
	if p.PostMode == PostModeNextStateFunc {
		// The controller's next-state function, an atom returning its own
		// variables (docs/NEXT_STATE_FUNCTIONS.md, Promotion).
		return clause.Normalize(p.InitPost), nil
	}
	refuse := fmt.Errorf("the post of the global start edge says only @empty(m') of its maps, which start empty, and gives the start mode's own variables their values")
	var own []clause.Formula
	for _, c := range clause.Normalize(p.InitPost).Conjuncts {
		if b, ok := c.(clause.Builtin); ok && b.Op == clause.OpEmpty && len(b.Args) == 1 {
			if v, ok := b.Args[0].(clause.Free); ok && v.Primed && slices.Contains(maps, v.Name) {
				continue
			}
		}
		vars := clause.FreeVars(clause.And{Conjuncts: []clause.Formula{c}})
		if len(vars) == 0 {
			return clause.And{}, refuse
		}
		for _, v := range vars {
			if !v.Primed || !slices.Contains(p.Vars[p.Init], v.Name) {
				return clause.And{}, refuse
			}
		}
		own = append(own, c)
	}
	return clause.And{Conjuncts: own}, nil
}

// ownPost is the part of a hand-written edge's post about the controller's
// own variables: a conjunct priming a map may only be its frame, m' = m,
// since a controller writes no instance (docs/CLAUSE_DESIGN.md).
func ownPost(post clause.And, maps []string) (clause.And, error) {
	frames := clause.Normalize(Unchanged(maps)).Conjuncts
	var own []clause.Formula
	for _, c := range clause.Normalize(post).Conjuncts {
		one := clause.And{Conjuncts: []clause.Formula{c}}
		primesMap := slices.ContainsFunc(clause.FreeVars(one), func(v clause.Free) bool { return v.Primed && slices.Contains(maps, v.Name) })
		if !primesMap {
			own = append(own, c)
			continue
		}
		if !slices.ContainsFunc(frames, func(w clause.Formula) bool {
			return clause.AlphaEqual(one, clause.And{Conjuncts: []clause.Formula{w}})
		}) {
			return clause.And{}, fmt.Errorf("it has a post other than the frame of the maps: it leaves every map unchanged, a controller writing no instance")
		}
	}
	return clause.And{Conjuncts: own}, nil
}

// Level says how much a Warning matters (docs/PROMOTION.md, the warnings
// and info tables).
type Level int

const (
	// Warn is something that is likely a mistake.
	Warn Level = iota
	// Info is something that may well be meant.
	Info
	// Note says what a result means, and is no mistake.
	Note
)

func (l Level) String() string {
	switch l {
	case Info:
		return "info"
	case Note:
		return "note"
	}
	return "warning"
}

// String is w as a tool prints it: its level, where, then what.
func (w Warning) String() string {
	where := w.Map
	if w.Event != "" {
		if where != "" {
			where += " "
		}
		where += w.Event
	}
	if where == "" {
		return w.Level.String() + ": " + w.Text
	}
	return w.Level.String() + ": " + where + ": " + w.Text
}

// Warning is something Promote reports of what the author wrote: Level
// says how much it matters, Map and Event where, Text what.
type Warning struct {
	Level Level
	Map   string
	Event string
	Text  string
}

// dropped warns of the posts of f that Promote drops: the post of its
// local start edge and of a deletion say nothing, there being no instance
// for them to be about.
func dropped(f Family) []Warning {
	var ws []Warning
	if len(f.Local.InitPost.Conjuncts) > 0 {
		ws = append(ws, Warning{Map: f.Map, Event: Pseudo, Text: "the post of the start edge says nothing: the start state means that the instance does not exist"})
	}
	for _, e := range f.Local.Edges {
		if e.Dst == f.Local.Init && len(e.Post.Conjuncts) > 0 {
			ws = append(ws, Warning{Map: f.Map, Event: e.Event.Channel, Text: "the post of a deletion says nothing: the instance no longer exists"})
		}
	}
	return ws
}

// lifecycle reports, as an error, a local diagram that breaks the
// local-diagram contract (docs/PROMOTION.md): its start state means that
// the instance does not exist.
func lifecycle(f Family) error {
	if len(f.Local.Assumes) > 0 {
		return fmt.Errorf("a local diagram assumes nothing: an assumption is about the whole system")
	}
	s0 := f.Local.Init
	if len(f.Local.Vars[s0]) > 0 {
		return fmt.Errorf("the start state %s holds no state variables: it means that the instance does not exist", s0)
	}
	if len(f.Local.Ends) > 0 {
		return fmt.Errorf("a local diagram has no end edge: an edge into the start state %s deletes the instance", s0)
	}
	for _, e := range f.Local.Edges {
		if e.Src == s0 && e.Dst == s0 {
			return fmt.Errorf("%s is a self-loop on the start state %s, an event of an instance that is not there", e.Event.Channel, s0)
		}
	}
	return nil
}

// moveOf is the move of the instance bound to id taking the local edge i
// of f, e: a creation when e leaves f's start state, a deletion when it
// enters it.
func moveOf(f Family, id string, i int) move {
	e := f.Local.Edges[i]
	k := Stay
	switch {
	case e.Src == f.Local.Init:
		k = Creation
	case e.Dst == f.Local.Init:
		k = Deletion
	}
	return move{f: f, id: id, e: e, index: i, kind: k}
}

// MoveKind says what a move does to its instance.
type MoveKind int

const (
	// Stay takes a local edge of an instance that exists, which it leaves
	// existing.
	Stay MoveKind = iota
	// Creation creates an instance that does not exist, taking an edge out
	// of the local start state.
	Creation
	// Deletion deletes an instance, taking an edge into the local start
	// state.
	Deletion
)

// move is one instance's part in a step: the edge e of the family f, the
// index-th of f.Local.Edges, taken by the instance bound to id, as kind
// says.
type move struct {
	f     Family
	id    string
	e     Edge
	index int
	kind  MoveKind
}

// madeOf is the self-loop on mode of ev, guard and post that moves make:
// its Moves, and drawn where the local edges of its moves were, in the
// order of the moves, each position once (Merged); its hints are those of
// the local edges of its moves, each state variable v of the instance of
// the map m named m.v, the holes kept as the term binds them
// (docs/NEXT_STATE_FUNCTIONS.md, Hints under promotion). A sync of
// next-state functions, the one way to two hinted moves, is refused
// before (S6′ of #512).
func madeOf(mode string, ev Event, guard, post clause.And, moves []move) Edge {
	e := Edge{Src: mode, Dst: mode, Event: ev, Guard: guard, Post: post}
	for _, m := range moves {
		h := m.e.Hints.Renamed(func(v string) string { return m.f.Map + "." + v }, Same)
		e.Hints.Unchanged = append(e.Hints.Unchanged, h.Unchanged...)
		e.Hints.Copies = append(e.Hints.Copies, h.Copies...)
		e.Hints.Reads = append(e.Hints.Reads, h.Reads...)
	}
	for _, m := range moves {
		parallel := 0
		for _, l := range m.f.Local.Edges[:m.index] {
			if l.Src == m.e.Src && l.Dst == m.e.Dst {
				parallel++
			}
		}
		mv := Move{Map: m.f.Map, Edge: m.index, Src: m.e.Src, Dst: m.e.Dst, Parallel: parallel, Kind: m.kind}
		e.Drawn = Merged(e.Drawn, m.e.Drawn)
		if len(m.e.Drawn) == 1 {
			mv.Position = m.e.Drawn[0]
		}
		e.Moves = append(e.Moves, mv)
	}
	return e
}

// Move is one instance's part in an edge of a promoted diagram: the local
// edge Edge, an index into Local.Edges of the family of the map Map, from
// the local state Src to Dst, doing to its instance what Kind says.
// Parallel is how many local edges before it go from Src to Dst too: which
// of those it is, as a drawing tells them apart. Position is where the
// local edge was drawn, the zero Position for one drawn nowhere or at
// several positions, which a local diagram read from a file never is.
type Move struct {
	Map      string
	Edge     int
	Src, Dst string
	Parallel int
	Kind     MoveKind
	Position Position
}

func promoteAlone(p Promotion, m move, mode string, ch channelTypes) (Edge, error) {
	f, e := m.f, m.e
	if slices.ContainsFunc(e.Event.Fields, func(fl Field) bool { return fl.Name == f.ID }) {
		return Edge{}, fmt.Errorf("%s has a field named like the ID %s", e.Event.Channel, f.ID)
	}
	guard, post, err := step(p, []move{m}, map[string]bool{f.ID: true})
	if err != nil {
		return Edge{}, err
	}
	nextState := p.PostMode == PostModeNextStateFunc
	if nextState {
		if e.Event.Channel == Tau {
			// A next-state term writes the entry of the received ID; an
			// internal event receives none (docs/NEXT_STATE_FUNCTIONS.md,
			// Promotion): how a tau keeps its instance is open.
			return Edge{}, fmt.Errorf("the tau edge %s --> %s of %s: in next-state-func mode a promoted edge writes the entry of the instance its event's ID field names, and a tau names none; promoting a tau that keeps its instance is open (docs/NEXT_STATE_FUNCTIONS.md, Promotion); a promotion in CSDF-POST-MODE predicate promotes it", e.Src, e.Dst, f.Map)
		}
		if post, err = nextStateTerm(p, m); err != nil {
			return Edge{}, err
		}
	}
	if e.Event.Channel == Tau {
		// An internal event carries no fields (docs/SYNTAX.md); hiding binds
		// a received one by ∃ instead (Hide), so a local τ edge with fields
		// is not one a diagram can have.
		if len(e.Event.Fields) > 0 {
			return Edge{}, fmt.Errorf("a tau edge from %s has fields, which an internal event cannot carry", e.Src)
		}
		// An internal event has no argument: the instance is any that can
		// take it (docs/PROMOTION.md). The post binds its own instance, one
		// the guard holds of: ∃id. (g ∧ p), as Hide does.
		g, err := Bind(guard, f.ID, f.Key.String())
		if err != nil {
			return Edge{}, err
		}
		q, err := Bind(Conj(guard, post), f.ID, f.Key.String())
		if err != nil {
			return Edge{}, err
		}
		return madeOf(mode, Event{Channel: Tau}, g, Conj(q, Unchanged(p.Vars[mode])), []move{m}), nil
	}
	fields, pins, err := carried(m)
	if err != nil {
		return Edge{}, err
	}
	fields = append([]Field{{Name: f.ID}}, fields...)
	ev := Event{Channel: e.Event.Channel, Fields: fields}
	if err := ch.declareEvent(ev, map[string]types.Type{f.ID: f.Key}, []move{m}); err != nil {
		return Edge{}, err
	}
	if !nextState {
		post = Conj(post, Unchanged(p.Vars[mode]))
	}
	return madeOf(mode, ev, Conj(pins, guard), post, []move{m}), nil
}

// StateVarNames are the names of the state variables of the promoted
// diagram: the maps of p's families and the controller's variables of
// every mode, each once, sorted.
func (p Promotion) StateVarNames() []string {
	var names []string
	for _, f := range p.Families {
		names = append(names, f.Map)
	}
	for _, vars := range p.Vars {
		names = append(names, vars...)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// nextStateTerm is the post of the move m in next-state-func mode: the one
// term of what m does to its instance, wrapping the local next-state
// function with its local names, every other state variable as it was by
// the meaning of the term (docs/NEXT_STATE_FUNCTIONS.md, Promotion). A
// local variable named like a state variable of the global diagram is
// refused: the term would read the one name as both.
func nextStateTerm(p Promotion, m move) (clause.And, error) {
	f := m.f
	global := p.StateVarNames()
	locals := f.States().Locals(m.e.Src, m.e.Dst)
	for _, v := range locals {
		if slices.Contains(global, v) {
			return clause.And{}, fmt.Errorf("the local variable %s of %s is named like a state variable of the global diagram, which the next-state term would read as both", v, f.Map)
		}
	}
	t := clause.Promote{Op: clause.OpPromote, Body: m.e.Post, Map: clause.Free{Name: f.Map}, Key: clause.Free{Name: m.id}, Source: m.e.Src, Target: m.e.Dst, Locals: locals}
	switch m.kind {
	case Creation:
		t.Op, t.Source = clause.OpCreate, ""
	case Deletion:
		t.Op, t.Target, t.Body, t.Locals = clause.OpRemove, "", clause.And{}, nil
	}
	return clause.And{Conjuncts: []clause.Formula{t}}, nil
}

// carried are the fields of m's local event on the global event, and the
// guard that fixes those it sends. The global diagram holds maps, not the
// instance's variables, so every field is received there; a field m sends
// of its instance's variable v is fixed to m[x].v (@eq).
func carried(m move) ([]Field, clause.And, error) {
	vars := map[string]bool{}
	for _, v := range m.f.Local.Vars[m.e.Src] {
		vars[v] = true
	}
	bound := map[string]bool{}
	for _, fl := range m.e.Event.Fields {
		if !fl.Send {
			bound[fl.Name] = true
		}
	}
	var fields []Field
	var pins []clause.Formula
	for _, fl := range m.e.Event.Fields {
		fields = append(fields, Field{Name: fl.Name})
		switch {
		case fl.Send && !vars[fl.Name] && !bound[fl.Name]:
			// As in the local diagram's own expansion: a send names a value
			// the step has bound.
			return nil, clause.And{}, fmt.Errorf("%s sends %s, which is bound neither by its instance nor by the event", m.e.Event.Channel, fl.Name)
		case fl.Send && vars[fl.Name]:
			instance := clause.Index{Map: clause.Free{Name: m.f.Map}, Key: clause.Free{Name: m.id}}
			pins = append(pins, clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: fl.Name}, clause.Field{Of: instance, Name: fl.Name}}})
		case !fl.Send && vars[fl.Name]:
			return nil, clause.And{}, fmt.Errorf("%s receives %s, which its instance holds", m.e.Event.Channel, fl.Name)
		}
	}
	return fields, clause.And{Conjuncts: pins}, nil
}

func promoteSync(p Promotion, s Sync, mode string, ch channelTypes) ([]Edge, error) {
	if s.Event == Tau {
		return nil, fmt.Errorf("tau is internal and cannot be synchronised")
	}
	ids := map[string]bool{}
	for i, a := range s.Targets {
		if a.Event == "" {
			return nil, fmt.Errorf("%s(%s) names no local event", a.Map, a.ID)
		}
		if a.Event == Tau {
			return nil, fmt.Errorf("%s(%s) takes tau, which is internal and cannot be synchronised", a.Map, a.ID)
		}
		ids[a.ID] = true
		for _, b := range s.Targets[:i] {
			if a.Map == b.Map && a.ID == b.ID {
				return nil, fmt.Errorf("%s(%s) is named twice: one instance plays one role", a.Map, a.ID)
			}
			if a.Map == b.Map && a.Event == b.Event {
				return nil, fmt.Errorf("%s takes its local event %s twice", a.Map, a.Event)
			}
		}
	}
	if err := readsBound(p, s, mode); err != nil {
		return nil, err
	}
	var fields []Field
	for _, tg := range s.Targets {
		fields = append(fields, Field{Name: tg.ID})
	}
	// Every combination of the local edges the targets take.
	combos := [][]move{nil}
	for _, tg := range s.Targets {
		f, err := familyOf(p, tg.Map)
		if err != nil {
			return nil, err
		}
		var grown [][]move
		for i, e := range f.Local.Edges {
			if e.Event.Channel != tg.Event {
				continue
			}
			for _, c := range combos {
				grown = append(grown, append(slices.Clone(c), moveOf(f, tg.ID, i)))
			}
		}
		combos = grown
	}
	var distinct []clause.Formula
	for i, a := range s.Targets {
		for _, b := range s.Targets[:i] {
			if a.Map == b.Map {
				distinct = append(distinct, clause.Builtin{Op: clause.OpNe, Args: []clause.Term{clause.Free{Name: b.ID}, clause.Free{Name: a.ID}}})
			}
		}
	}
	var out []Edge
	for _, c := range combos {
		// The fields are merged by name (docs/CLAUSE_DESIGN.md): one name
		// is one field, which every move naming it agrees on.
		merged := slices.Clone(fields)
		var pins []clause.And
		for _, m := range c {
			fs, pin, err := carried(m)
			if err != nil {
				return nil, err
			}
			pins = append(pins, pin)
			for _, fl := range fs {
				if ids[fl.Name] {
					return nil, fmt.Errorf("%s has a field named like the ID %s", m.e.Event.Channel, fl.Name)
				}
				if !slices.Contains(merged, fl) {
					merged = append(merged, fl)
				}
			}
		}
		if err := noSentInputAmong(c, Event{Channel: s.Event, Fields: merged}); err != nil {
			return nil, err
		}
		guard, post, err := step(p, c, ids)
		if err != nil {
			return nil, err
		}
		keys := map[string]types.Type{}
		for _, tg := range s.Targets {
			f, _ := familyOf(p, tg.Map)
			keys[tg.ID] = f.Key
		}
		if err := ch.declareEvent(Event{Channel: s.Event, Fields: merged}, keys, c); err != nil {
			return nil, err
		}
		out = append(out, madeOf(mode, Event{Channel: s.Event, Fields: merged},
			Conj(append([]clause.And{{Conjuncts: distinct}, s.Guard, guard}, pins...)...),
			Conj(post, Unchanged(p.Vars[mode])), c))
	}
	return out, nil
}

// withGlobalInputs conjoins each input function of p onto every edge of
// out on its channel, generated or hand-written, as
// @inputs(F | the state variables of the edge's source | the fields at its
// positions) (docs/NEXT_STATE_FUNCTIONS.md, A global input function).
// Refused: a position listed twice, a channel no edge carries, a position
// that is not a received field of every edge on the channel, and a field a
// move of the edge sends, which an instance gives, not the environment.
func withGlobalInputs(p Promotion, out *Diagram) error {
	for _, in := range p.Inputs {
		var on []int
		var edges []InputEdge
		for i, e := range out.Edges {
			if e.Event.Channel != in.Channel {
				continue
			}
			var received []bool
			for _, f := range e.Event.Fields {
				received = append(received, !f.Send)
			}
			on = append(on, i)
			edges = append(edges, InputEdge{Name: fmt.Sprintf("%s --> %s : %s", e.Src, e.Dst, e.Event.Label()), Received: received})
		}
		if err := InputPositionsWellFormed("the promoted diagram", in.Channel, in.Line, in.Positions, edges); err != nil {
			return err
		}
		for _, i := range on {
			e := out.Edges[i]
			b := clause.Builtin{Op: clause.OpInputs, Function: in.Function, Inputs: len(out.Vars[e.Src])}
			for _, v := range out.Vars[e.Src] {
				b.Args = append(b.Args, clause.Free{Name: v})
			}
			for _, pos := range in.Positions {
				b.Args = append(b.Args, clause.Free{Name: e.Event.Fields[pos-1].Name})
			}
			sent, err := sentByMoves(p, e.Moves)
			if err != nil {
				return err
			}
			if err := NoInputOnSentField(e.Event, b, func(f string) bool { return sent[f] }); err != nil {
				return err
			}
			out.Edges[i].Guard = Conj(e.Guard, clause.And{Conjuncts: []clause.Formula{b}})
		}
	}
	return nil
}

// sentByMoves are the fields the local edges of moves send; a move of a
// map no family of p lives in is an error.
func sentByMoves(p Promotion, moves []Move) (map[string]bool, error) {
	sent := map[string]bool{}
	for _, m := range moves {
		fam, err := familyOf(p, m.Map)
		if err != nil {
			return nil, err
		}
		for _, f := range fam.Local.Edges[m.Edge].Event.Fields {
			if f.Send {
				sent[f.Name] = true
			}
		}
	}
	return sent, nil
}

// noSentInputAmong refuses an @inputs of a move of c giving a field
// another move of c sends, ev being the merged event: a sync merges the two
// into one received field, which the input function would restrict.
func noSentInputAmong(c []move, ev Event) error {
	for i, m := range c {
		sends := func(f string) bool {
			for j, o := range c {
				if j != i && slices.Contains(o.e.Event.Fields, Field{Send: true, Name: f}) {
					return true
				}
			}
			return false
		}
		if err := NoInputOnSentField(ev, m.e.Guard, sends); err != nil {
			return err
		}
	}
	return nil
}

// syncMovesIn says whether every family s takes part of moves in mode; a
// target of no family is an error.
func syncMovesIn(p Promotion, s Sync, mode string) (bool, error) {
	for _, tg := range s.Targets {
		f, err := familyOf(p, tg.Map)
		if err != nil {
			return false, err
		}
		if !f.movesIn(mode) {
			return false, nil
		}
	}
	return true, nil
}

func familyOf(p Promotion, m string) (Family, error) {
	for _, f := range p.Families {
		if f.Map == m {
			return f, nil
		}
	}
	return Family{}, fmt.Errorf("no family lives in %s", m)
}

// step is the guard and post of the moves taken together. Each move reads
// its instance in the map before the step; the moves of one map chain, each
// writing the map the next one starts from, the intermediate maps bound by
// ∃; a map no move writes is unchanged.
func step(p Promotion, moves []move, ids map[string]bool) (clause.And, clause.And, error) {
	avoid := map[string]bool{}
	for id := range ids {
		avoid[id] = true
	}
	for _, f := range p.Families {
		avoid[f.Map] = true
		for _, vars := range f.Local.Vars {
			for _, v := range vars {
				avoid[v] = true
			}
		}
	}
	var guards, posts []clause.Formula
	var bound []clause.Free // the intermediate maps, with the type of the map each stands for
	var boundType []string
	for _, f := range p.Families {
		var mine []move
		for _, m := range moves {
			if m.f.Map == f.Map {
				mine = append(mine, m)
			}
		}
		if len(mine) == 0 {
			posts = append(posts, Unchanged([]string{f.Map}))
			continue
		}
		before := clause.Term(clause.Free{Name: f.Map})
		for k, m := range mine {
			after := clause.Term(clause.Free{Name: f.Map, Primed: true})
			if k < len(mine)-1 {
				v := clause.Free{Name: clause.Fresh(avoid, f.Map)}
				avoid[v.Name] = true
				bound, boundType = append(bound, v), append(boundType, types.MapOf(f.Key, f.Val).String())
				after = v
			}
			g, q, err := moved(f, m, before, after)
			if err != nil {
				return clause.And{}, clause.And{}, err
			}
			guards, posts = append(guards, g), append(posts, q)
			before = after
		}
	}
	post := clause.Normalize(clause.And{Conjuncts: posts})
	for i := len(bound) - 1; i >= 0; i-- {
		// An intermediate map ranges over the type of the map it stands
		// for.
		e, err := clause.Close(post, bound[i], boundType[i])
		if err != nil {
			return clause.And{}, clause.And{}, err
		}
		post = clause.And{Conjuncts: []clause.Formula{e}}
	}
	return clause.Normalize(clause.And{Conjuncts: guards}), post, nil
}

// moved is the guard and post of one move, with the instance's local
// variables substituted: v is m[x].v in the map before the step (the moves
// of one step are of different instances, so every intermediate map agrees
// with m at x), v' is after[x].v. A local post the local diagram omits in
// next-state-func mode is the identity (Diagram.Identity): each variable
// of the target keeps its value in the entry.
func moved(f Family, m move, before, after clause.Term) (clause.And, clause.And, error) {
	x := clause.Free{Name: m.id}
	vars := map[string]bool{}
	for _, v := range f.Local.Vars[m.e.Src] {
		vars[v] = true
	}
	for _, v := range f.Local.Vars[m.e.Dst] {
		vars[v] = true
	}
	now := clause.Term(clause.Free{Name: f.Map})
	local := func(v clause.Free) bool { return vars[v.Name] }
	sub := func(c clause.And) clause.And {
		return clause.Normalize(clause.MapFormula(clause.Hinted(c, local), 0, func(t clause.Term, _ int) clause.Term {
			v, ok := t.(clause.Free)
			if !ok || !vars[v.Name] {
				return t
			}
			if v.Primed {
				return clause.Field{Of: clause.Index{Map: after, Key: x}, Name: v.Name}
			}
			return clause.Field{Of: clause.Index{Map: now, Key: x}, Name: v.Name}
		}))
	}
	facts := func(fs ...clause.Formula) clause.And { return clause.And{Conjuncts: fs} }
	frame := clause.Builtin{Op: clause.OpFrame, Args: []clause.Term{after, before, x}}
	at := func(m clause.Term, state string) clause.Formula {
		return clause.Builtin{Op: clause.OpAt, Args: []clause.Term{clause.Index{Map: m, Key: x}}, States: []string{state}}
	}
	post := m.e.Post
	kept, err := f.Local.Identity(m.e)
	if err != nil {
		return clause.And{}, clause.And{}, err
	}
	post = Conj(post, Unchanged(kept))
	switch m.kind {
	case Creation:
		return Conj(facts(clause.Builtin{Op: clause.OpNotIn, Args: []clause.Term{x, now}}), sub(m.e.Guard)),
			Conj(facts(frame, at(after, m.e.Dst)), sub(post)), nil
	case Deletion:
		return Conj(facts(at(now, m.e.Src)), sub(m.e.Guard)),
			facts(frame, clause.Builtin{Op: clause.OpNotIn, Args: []clause.Term{x, after}}), nil
	}
	return Conj(facts(at(now, m.e.Src)), sub(m.e.Guard)),
		Conj(facts(frame, at(after, m.e.Dst)), sub(post)), nil
}

// MapType is the type of the map of f over the IDs ids: every partial map
// from them to an instance at a state of f's local diagram other than its
// start state, which is absence, its variables at values of the types the
// local diagram declares, as env gives them.
func MapType(f Family, ids []Value, env Env) ([]Value, error) {
	var recs []Value
	for _, state := range f.Local.States {
		if state == f.Local.Init {
			continue
		}
		fields := []map[string]Value{{}}
		for _, v := range f.Local.Vars[state] {
			t, err := f.Local.VarType(v)
			if err != nil {
				return nil, fmt.Errorf("core.MapType: %s, at %s: %w", f.Map, state, err)
			}
			vals, err := env.Values(t.String())
			if err != nil {
				return nil, fmt.Errorf("core.MapType: %s: %w", f.Map, err)
			}
			var grown []map[string]Value
			for _, fs := range fields {
				for _, val := range vals {
					g := map[string]Value{v: val}
					for k, w := range fs {
						g[k] = w
					}
					grown = append(grown, g)
				}
			}
			fields = grown
		}
		for _, fs := range fields {
			recs = append(recs, Rec{State: state, Fields: fs})
		}
	}
	maps := []Map{{}}
	for _, id := range ids {
		var grown []Map
		for _, m := range maps {
			absent := Map{}
			for k, v := range m {
				absent[k] = v
			}
			grown = append(grown, absent)
			for _, r := range recs {
				g := Map{Key(id): r}
				for k, v := range m {
					g[k] = v
				}
				grown = append(grown, g)
			}
		}
		maps = grown
	}
	out := make([]Value, len(maps))
	for i, m := range maps {
		out[i] = m
	}
	return out, nil
}

// readsBound reports, as an error, a clause of the sync s that reads what s
// does not give it: a name that is no map, no target's ID and no field of a
// target's local event, or an entry of a map keyed by anything but the ID
// of one of that map's targets (docs/CLAUSE_DESIGN.md, Control state).
func readsBound(p Promotion, s Sync, mode string) error {
	allowed := map[string]bool{}
	for _, v := range p.Vars[mode] {
		allowed[v] = true
	}
	keys := map[string]map[string]bool{}
	for _, f := range p.Families {
		allowed[f.Map] = true
		keys[f.Map] = map[string]bool{}
	}
	for _, tg := range s.Targets {
		allowed[tg.ID] = true
		if keys[tg.Map] != nil {
			keys[tg.Map][tg.ID] = true
		}
		if f, err := familyOf(p, tg.Map); err == nil {
			for _, e := range f.Local.Edges {
				if e.Event.Channel == tg.Event {
					for _, fl := range e.Event.Fields {
						allowed[fl.Name] = true
					}
				}
			}
		}
	}
	var err error
	var walk func(t clause.Term)
	walk = func(t clause.Term) {
		switch t := t.(type) {
		case clause.Index:
			m, okm := t.Map.(clause.Free)
			k, okk := t.Key.(clause.Free)
			if okm && keys[m.Name] != nil && (!okk || !keys[m.Name][k.Name]) && err == nil {
				err = fmt.Errorf("its clause reads %s[%s], an instance it does not bind", m.Name, keyName(t.Key))
			}
			walk(t.Map)
			walk(t.Key)
		case clause.Field:
			walk(t.Of)
		case clause.App:
			for _, a := range t.Args {
				walk(a)
			}
		}
	}
	clause.EachTerm(s.Guard, walk)
	if err != nil {
		return err
	}
	for _, v := range clause.FreeVars(s.Guard) {
		if !allowed[v.Name] {
			return fmt.Errorf("its clause reads %s, which is no map, no target and no field", v.Name)
		}
	}
	return nil
}

func keyName(t clause.Term) string {
	if f, ok := t.(clause.Free); ok {
		return f.Name
	}
	return fmt.Sprintf("%v", t)
}
