// Package csp is the runtime of the Go programs csdfimpl generates: CSP
// events among parties, each of which offers a choice of events and blocks
// until one of them happens.
//
// An event happens when every party whose alphabet holds its channel offers
// it at once, with values for its fields that every offer admits: a field an
// offer fixes (Is) is the value it sends, and the fixed values must agree; a
// field no offer fixes has no value, so no event happens on it. Every
// party's guard must hold of the values. Matching is done by one arbiter, so
// an event is committed to all its parties at once and every other offer of
// theirs is withdrawn: this is the CSP synchronisation of any number of
// parties, with external choice among events of any number of parties.
package csp

import (
	"reflect"
	"sync"
)

// Tau is the channel of the internal event, which its party takes alone,
// whatever the alphabets.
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

// Network is the parties events happen among.
type Network struct {
	mu      sync.Mutex
	parties []*Party
}

// NewNetwork is a network with no party.
func NewNetwork() *Network { return &Network{} }

// Party joins n with the channels of alphabet: an event on one of them
// happens only when this party takes part in it.
func (n *Network) Party(alphabet ...string) *Party {
	n.mu.Lock()
	defer n.mu.Unlock()
	p := &Party{net: n, alphabet: map[string]bool{}}
	for _, c := range alphabet {
		p.alphabet[c] = true
	}
	n.parties = append(n.parties, p)
	return p
}

// Party is one of the processes of a network.
type Party struct {
	net      *Network
	alphabet map[string]bool
	offers   []Offer
	waiting  bool
	result   chan outcome
}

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

// commit makes the offer o, the i-th of p, happen with offers of every other
// party of its channel that is waiting, if their values agree and their
// guards hold; it says whether it did.
func (n *Network) commit(p *Party, i int, o Offer) bool {
	var others []*Party
	for _, q := range n.parties {
		if q != p && o.Channel != Tau && q.alphabet[o.Channel] {
			if !q.waiting {
				return false
			}
			others = append(others, q)
		}
	}
	chosen := make([]int, len(others))
	var search func(k int) bool
	search = func(k int) bool {
		if k == len(others) {
			values, ok := agree(o, others, chosen)
			if !ok {
				return false
			}
			p.result <- outcome{index: i, values: values}
			for j, q := range others {
				q.waiting = false
				q.offers = nil
				q.result <- outcome{index: chosen[j], values: values}
			}
			return true
		}
		for j, qo := range others[k].offers {
			if qo.Channel != o.Channel || len(qo.Fields) != len(o.Fields) {
				continue
			}
			chosen[k] = j
			if search(k + 1) {
				return true
			}
		}
		return false
	}
	return search(0)
}

// agree is the values of the fields the offer o and the offers chosen of
// others fix, if every field is fixed, the fixed values agree and every
// guard holds of them.
func agree(o Offer, others []*Party, chosen []int) ([]any, bool) {
	all := []Offer{o}
	for k, q := range others {
		all = append(all, q.offers[chosen[k]])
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
