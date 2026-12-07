// Package csp is the runtime of the Go programs csdfimpl generates: CSP
// events among parties, each of which offers a choice of events and blocks
// until one of them happens.
//
// The parties are the leaves of a process tree, of interface parallels
// and hidings, as a composition tree (docs/COMPOSITION_TREE.md) composes
// diagrams. An event on a channel synchronises, at a parallel whose set
// holds the channel, every side, and at one whose set does not, one side
// of the parallel; at a hiding of the channel it happens there, with no
// party above. An event happens when the parties so chosen all offer it at
// once, with values for its fields that every offer admits: a field an
// offer fixes (Is) is the value it sends, and the fixed values must agree;
// a field no offer fixes takes, at a hiding that gives the values of its
// type (Domain), one of them, as the hiding chooses it in CSP, and elsewhere
// has no value, so no event happens on it. Every
// party's guard must hold of the values. Matching is done by one arbiter,
// so an event is committed to all its parties at once and every other offer
// of theirs is withdrawn: this is the CSP synchronisation of any number of
// parties, with external choice among events of any number of parties.
package csp

import (
	"maps"
	"reflect"
	"slices"
	"sync"
)

// Tau is the channel of the internal event, which its party takes alone.
const Tau = "tau"

// Tick is the channel of termination, ✓: every parallel synchronises on it,
// whatever its set, so a process terminates once all its parties do, and no
// hiding hides it. A party returns once it has taken it.
const Tick = "✓"

// Field is a field of an offer: one it sends, of the value Is gives, or one
// it receives, Any.
type Field struct {
	fixed bool
	value any
	// deps and derive are of a field From others.
	deps   []int
	derive func(values []any) (any, bool)
}

// Is is a field sending v.
func Is(v any) Field { return Field{fixed: true, value: v} }

// From is a field sending the value derive computes of the values of the
// fields deps, once the event has them: a field received that the guard of
// its offer equates to a value of the others, which CSP has the process
// send. derive is false when there is no such value, as when it reads an
// entry a map has not, and the event does not happen.
func From(deps []int, derive func(values []any) (any, bool)) Field {
	return Field{deps: deps, derive: derive}
}

// Any is a field received: the offer takes the value another fixes.
var Any = Field{}

// Offer is an event a party is ready to take part in: on Channel, with
// Fields, and only for values of the fields of which Guard holds; a nil
// Guard holds of every value.
type Offer struct {
	Channel string
	Fields  []Field
	Guard   func(values []any) bool
}

// Process is a node of a process tree: a party, a parallel or a hiding.
type Process interface{ node() *node }

type node struct {
	parent   *node
	party    *Party
	sync     map[string]bool
	hidden   map[string]bool
	domains  []Domain
	children []*node
}

func setOf(chs []string) map[string]bool {
	out := map[string]bool{}
	for _, c := range chs {
		out[c] = true
	}
	return out
}

// Parallel is the interface parallel of procs synchronising on the channels
// of sync (CSP P [| sync |] Q, folded over more than two).
func Parallel(sync []string, procs ...Process) Process {
	n := &node{sync: setOf(sync)}
	for _, p := range procs {
		n.children = append(n.children, p.node())
	}
	return n
}

// Hide is proc with the channels chs hidden (CSP P \ chs): an event on one of
// them happens within proc alone. A field of a hidden event that no offer
// fixes takes a value of the domain given of it that every guard admits.
func Hide(chs []string, proc Process, domains ...Domain) Process {
	hidden := setOf(chs)
	delete(hidden, Tick)
	return &node{hidden: hidden, domains: domains, children: []*node{proc.node()}}
}

// Domain is the values of the field Field, from 0, of the hidden channel
// Channel, of which a hiding chooses one when no offer fixes it.
type Domain struct {
	Channel string
	Field   int
	Values  func() []any
}

// Values is the function of the values f gives, as values of any type.
func Values[T any](f func() []T) func() []any {
	return func() []any {
		var out []any
		for _, v := range f() {
			out = append(out, v)
		}
		return out
	}
}

func (n *node) node() *node { return n }

// Network is the parties of a process tree, which events happen among.
type Network struct {
	mu      sync.Mutex
	root    *node
	parties []*Party
	// running is how many parties run their own code, not waiting in a
	// choice nor done after ✓.
	running int
}

// NewNetwork is the network of the process tree root. A party is in one
// network, once.
func NewNetwork(root Process) *Network {
	n := &Network{root: root.node()}
	var join func(nd *node)
	join = func(nd *node) {
		if nd.party != nil {
			if nd.party.net != nil {
				panic("csp.NewNetwork: a party twice")
			}
			nd.party.net = n
			n.parties = append(n.parties, nd.party)
			nd.party.running = true
			n.running++
		}
		for _, c := range nd.children {
			c.parent = nd
			join(c)
		}
	}
	join(n.root)
	return n
}

// Party is one of the processes of a network, a leaf of its tree.
type Party struct {
	net     *Network
	leaf    *node
	offers  []Offer
	waiting bool
	result  chan outcome
	running bool
	// refused, when the party chooses unless refused, is told that no
	// party runs any more while it waits.
	refused chan struct{}
}

// NewParty is a party of no network yet.
func NewParty() *Party {
	p := &Party{}
	p.leaf = &node{party: p}
	return p
}

func (p *Party) node() *node { return p.leaf }

type outcome struct {
	index  int
	values []any
}

// Choose blocks until one of offers happens, and is its index and the
// values of its fields.
func (p *Party) Choose(offers ...Offer) (int, []any) {
	return p.ChooseOr(nil, offers...)
}

// ChooseOr is Choose, but withdraws offers once cancel is closed, if none
// of them has happened yet, and is then -1: the environment changing its
// mind, as it may.
func (p *Party) ChooseOr(cancel <-chan struct{}, offers ...Offer) (int, []any) {
	return p.choose(cancel, nil, offers)
}

// ChooseUnlessRefused is Choose, but withdraws offers and is -1 once none
// of them can happen any more: when p waits and every other party of the
// network waits too, or is done after ✓, so that no party runs code that
// could offer one. A party taking tau endlessly runs, and so does one
// blocked outside a choice, as on input, or waiting in ChooseOr, which its
// cancel may end: offers they could still take part in are never refused.
func (p *Party) ChooseUnlessRefused(offers ...Offer) (int, []any) {
	return p.choose(nil, make(chan struct{}, 1), offers)
}

func (p *Party) choose(cancel <-chan struct{}, refused chan struct{}, offers []Offer) (int, []any) {
	n := p.net
	n.mu.Lock()
	p.result = make(chan outcome, 1)
	if !n.commitAny(p, offers) {
		p.offers = offers
		p.waiting = true
		p.refused = refused
		// A party that can be cancelled may withdraw and run on its own, so
		// it waits running.
		n.setRunning(p, cancel != nil)
		n.tellIfRefused()
	}
	n.mu.Unlock()
	select {
	case r := <-p.result:
		return r.index, r.values
	case <-cancel:
	case <-refused:
	}
	n.mu.Lock()
	withdrawn := p.waiting
	p.waiting, p.offers, p.refused = false, nil, nil
	if withdrawn {
		n.setRunning(p, true)
	}
	n.mu.Unlock()
	if withdrawn {
		return -1, nil
	}
	r := <-p.result
	return r.index, r.values
}

// setRunning says whether p runs its own code.
func (n *Network) setRunning(p *Party, running bool) {
	if p.running == running {
		return
	}
	p.running = running
	if running {
		n.running++
	} else {
		n.running--
	}
}

// tellIfRefused tells every party waiting unless refused that its offers
// are, once no party runs.
func (n *Network) tellIfRefused() {
	if n.running > 0 {
		return
	}
	for _, q := range n.parties {
		if q.waiting && q.refused != nil {
			select {
			case q.refused <- struct{}{}:
			default:
			}
		}
	}
}

// commitAny makes the first of offers of p that can happen now happen, and
// says whether one did.
func (n *Network) commitAny(p *Party, offers []Offer) bool {
	for i, o := range offers {
		if n.commit(p, i, o) {
			return true
		}
	}
	return false
}

// choice is the offer index of a party.
type choice struct {
	party *Party
	index int
}

// commit makes the offer o, the i-th of p, happen with offers of the other
// parties the tree synchronises it with that are waiting, if their values
// agree and their guards hold; it says whether it did.
func (n *Network) commit(p *Party, i int, o Offer) bool {
	at := closing(p.leaf, o.Channel)
	domains := map[int]func() []any{}
	if h := at.parent; h != nil && h.hidden[o.Channel] {
		for _, d := range h.domains {
			if d.Channel == o.Channel {
				domains[d.Field] = d.Values
			}
		}
	}
	for _, combo := range n.candidates(at, o.Channel, p, i, o) {
		values, ok := agree(o, combo, domains)
		if !ok {
			continue
		}
		for _, ch := range combo {
			if ch.party != p {
				ch.party.waiting = false
				ch.party.offers = nil
				ch.party.refused = nil
			}
			// A party runs on after the event, but is done after ✓.
			n.setRunning(ch.party, o.Channel != Tick)
			ch.party.result <- outcome{index: ch.index, values: values}
		}
		return true
	}
	return false
}

// closing is the node an event on c of the party at leaf happens at: the
// leaf for tau, the nearest hiding of c above it, else the root.
func closing(leaf *node, c string) *node {
	if c == Tau {
		return leaf
	}
	n := leaf
	for n.parent != nil {
		n = n.parent
		if n.hidden[c] {
			return n.children[0]
		}
	}
	return n
}

// candidates are the sets of offers on c of the parties under nd that the
// tree lets happen together as one event, each holding the offer o, the
// i-th of p, which is not waiting yet.
func (n *Network) candidates(nd *node, c string, p *Party, i int, o Offer) [][]choice {
	var all [][]choice
	var walk func(nd *node) [][]choice
	walk = func(nd *node) [][]choice {
		switch {
		case nd.party == p:
			return [][]choice{{{party: p, index: i}}}
		case nd.party != nil:
			if !nd.party.waiting {
				return nil
			}
			var out [][]choice
			for j, qo := range nd.party.offers {
				if qo.Channel == c && len(qo.Fields) == len(o.Fields) {
					out = append(out, []choice{{party: nd.party, index: j}})
				}
			}
			return out
		case nd.hidden != nil:
			if nd.hidden[c] {
				return nil
			}
			return walk(nd.children[0])
		case nd.sync[c] || c == Tick:
			out := [][]choice{nil}
			for _, child := range nd.children {
				sides := walk(child)
				var next [][]choice
				for _, prefix := range out {
					for _, side := range sides {
						next = append(next, append(append([]choice{}, prefix...), side...))
					}
				}
				out = next
			}
			return out
		default:
			var out [][]choice
			for _, child := range nd.children {
				out = append(out, walk(child)...)
			}
			return out
		}
	}
	for _, combo := range walk(nd) {
		for _, ch := range combo {
			if ch.party == p {
				all = append(all, combo)
				break
			}
		}
	}
	return all
}

// agree is the values of the fields the offer o and the offers chosen of
// others fix, or, of a field none fixes, one of its domain chosen, if every
// field has a value, the fixed values agree and every guard holds of them.
func agree(o Offer, combo []choice, domains map[int]func() []any) ([]any, bool) {
	all := []Offer{o}
	for _, ch := range combo {
		if ch.party.waiting {
			all = append(all, ch.party.offers[ch.index])
		}
	}
	values := make([]any, len(o.Fields))
	fixed := make([]bool, len(o.Fields))
	fix := func(f int, v any) bool {
		if fixed[f] {
			return Equal(values[f], v)
		}
		values[f], fixed[f] = v, true
		return true
	}
	for f := range o.Fields {
		for _, a := range all {
			if a.Fields[f].fixed && !fix(f, a.Fields[f].value) {
				return nil, false
			}
		}
	}
	return settle(all, values, fixed, domains)
}

// settle is values, with the fields From others derived and those that
// still have none chosen of their domains, if the guards of all hold of
// them; values and fixed are left as they are. It tries every value of
// each domain in turn, all of them in the worst case, and holds the
// network meanwhile, so a domain is a type of few values.
func settle(all []Offer, values []any, fixed []bool, domains map[int]func() []any) ([]any, bool) {
	values, fixed = slices.Clone(values), slices.Clone(fixed)
	fix := func(f int, v any) bool {
		if fixed[f] {
			return Equal(values[f], v)
		}
		values[f], fixed[f] = v, true
		return true
	}
	if !derive(all, values, fixed, fix) {
		return nil, false
	}
	if f := slices.Index(fixed, false); f >= 0 {
		if domains[f] == nil {
			return nil, false
		}
		for _, v := range domains[f]() {
			values[f], fixed[f] = v, true
			if out, ok := settle(all, values, fixed, domains); ok {
				return out, true
			}
		}
		return nil, false
	}
	for _, a := range all {
		if a.Guard != nil && !a.Guard(values) {
			return nil, false
		}
	}
	return values, true
}

// derive fixes the fields From others of the offers all, each once the
// fields it depends on are fixed, until no more is: false when one has no
// value or one that disagrees.
func derive(all []Offer, values []any, fixed []bool, fix func(int, any) bool) bool {
	done := map[[2]int]bool{}
	for progress := true; progress; {
		progress = false
		for i, a := range all {
			for f, fd := range a.Fields {
				if fd.derive == nil || done[[2]int{i, f}] || slices.ContainsFunc(fd.deps, func(d int) bool { return !fixed[d] }) {
					continue
				}
				done[[2]int{i, f}], progress = true, true
				v, ok := fd.derive(values)
				if !ok || !fix(f, v) {
					return false
				}
			}
		}
	}
	return true
}

// Equal says whether a and b are one value: deeply equal, as maps and
// records are compared by what they hold. Events agree on a field by it.
func Equal[T any](a, b T) bool { return reflect.DeepEqual(a, b) }

// Has says whether the map m has the key k. A clause reading an entry m has
// not is false.
func Has[K comparable, V any](m map[K]V, k K) bool {
	_, ok := m[k]
	return ok
}

// With is a map like m but with k mapped to v; m is left as it is, since
// the states of a process share their maps.
func With[K comparable, V any](m map[K]V, k K, v V) map[K]V {
	n := maps.Clone(m)
	if n == nil {
		n = map[K]V{}
	}
	n[k] = v
	return n
}

// Without is a map like m but without k; m is left as it is.
func Without[K comparable, V any](m map[K]V, k K) map[K]V {
	n := maps.Clone(m)
	if n == nil {
		n = map[K]V{}
	}
	delete(n, k)
	return n
}

// StateKey is the key of an instance of a promoted diagram that holds its
// state: an instance is a map of the variables of its state, by their
// names, and of its state by this key, which no name is.
const StateKey = "@at"

// At says whether the instance inst is at one of states.
func At(inst map[string]any, states ...string) bool {
	for _, s := range states {
		if inst[StateKey] == s {
			return true
		}
	}
	return false
}
