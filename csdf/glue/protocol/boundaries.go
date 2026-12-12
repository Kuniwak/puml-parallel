package protocol

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Tree is the truth structure of a guard atom the boundaries request
// answers (docs/GLUE_PROTOCOL.md, Boundaries): exactly one of Or, And, Not
// and Leaf is set.
type Tree struct {
	Or   []Tree `json:"or,omitempty"`
	And  []Tree `json:"and,omitempty"`
	Not  *Tree  `json:"not,omitempty"`
	Leaf *Leaf  `json:"leaf,omitempty"`
}

// Leaf is a condition of a Tree. Points are the values on and just off its
// boundary as the glue wrote them, null when it cannot tell.
type Leaf struct {
	Points json.RawMessage `json:"points"`
}

// valid says why t is not a tree, or nil.
func (t Tree) valid() error {
	set := 0
	for _, s := range []bool{t.Or != nil, t.And != nil, t.Not != nil, t.Leaf != nil} {
		if s {
			set++
		}
	}
	switch {
	case set != 1:
		return errors.New("a tree is one of or, and, not and leaf")
	case t.Or != nil && len(t.Or) == 0:
		return errors.New("a tree is not an or of no operands")
	case t.And != nil && len(t.And) == 0:
		return errors.New("a tree is not an and of no operands")
	}
	for _, sub := range append(append([]Tree{}, t.Or...), t.And...) {
		if err := sub.valid(); err != nil {
			return err
		}
	}
	if t.Not != nil {
		return t.Not.valid()
	}
	return nil
}

// Boundaries returns the truth structure of atom as a guard, or nil when the
// glue does not read it, which a caller takes as one leaf; an error is a
// glue whose hello does not list boundaries, or that answered with one.
func (c *Client) Boundaries(atom clause.AtomWire) (*Tree, error) {
	if !c.Supports(OpBoundaries) {
		return nil, fmt.Errorf("protocol.Client.Boundaries: %s does not answer boundaries", c.named())
	}
	var answer struct {
		Tree  *Tree   `json:"tree"`
		Error *string `json:"error"`
	}
	if err := c.request(map[string]any{"op": OpBoundaries, "role": "guard", "atom": atom}, &answer); err != nil {
		return nil, fmt.Errorf("protocol.Client.Boundaries: %w", err)
	}
	if answer.Error != nil {
		return nil, fmt.Errorf("protocol.Client.Boundaries: an error: %s", *answer.Error)
	}
	if answer.Tree != nil {
		if err := answer.Tree.valid(); err != nil {
			return nil, fmt.Errorf("protocol.Client.Boundaries: %w", err)
		}
	}
	return answer.Tree, nil
}
