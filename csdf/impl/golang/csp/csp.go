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
// a field no offer fixes has no value, so no event happens on it. Every
// party's guard must hold of the values. Matching is done by one arbiter,
// so an event is committed to all its parties at once and every other offer
// of theirs is withdrawn: this is the CSP synchronisation of any number of
// parties, with external choice among events of any number of parties.
package csp

import (
	"maps"
	"reflect"
	"sync"
)

// Tau is the channel of the internal event, which its party takes alone.
const Tau = "tau"

// Field is a field of an offer: one it sends, of the value Is gives, or one
// it receives, Any.
type Field struct {
	fixed bool
	value any
}

// Is is a field sending v.
func Is(v any) Field { return Field{fixed: true, value: v} }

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
// them happens within proc alone.
func Hide(chs []string, proc Process) Process {
	return &node{hidden: setOf(chs), children: []*node{proc.node()}}
}

func (n *node) node() *node { return n }

// Network is the parties of a process tree, which events happen among.
type Network struct {
	mu      sync.Mutex
	root    *node
	parties []*Party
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
	n := p.net
	n.mu.Lock()
	p.result = make(chan outcome, 1)
	if !n.commitAny(p, offers) {
		p.offers = offers
		p.waiting = true
	}
	n.mu.Unlock()
	r := <-p.result
	return r.index, r.values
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
	for _, combo := range n.candidates(closing(p.leaf, o.Channel), o.Channel, p, i, o) {
		values, ok := agree(o, combo)
		if !ok {
			continue
		}
		for _, ch := range combo {
			if ch.party != p {
				ch.party.waiting = false
				ch.party.offers = nil
			}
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
		case nd.sync[c]:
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
// others fix, if every field is fixed, the fixed values agree and every
// guard holds of them.
func agree(o Offer, combo []choice) ([]any, bool) {
	all := []Offer{o}
	for _, ch := range combo {
		if ch.party.waiting {
			all = append(all, ch.party.offers[ch.index])
		}
	}
	values := make([]any, len(o.Fields))
	for f := range o.Fields {
		fixed := false
		for _, a := range all {
			if !a.Fields[f].fixed {
				continue
			}
			if fixed && !Equal(values[f], a.Fields[f].value) {
				return nil, false
			}
			values[f], fixed = a.Fields[f].value, true
		}
		if !fixed {
			return nil, false
		}
	}
	for _, a := range all {
		if a.Guard != nil && !a.Guard(values) {
			return nil, false
		}
	}
	return values, true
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
