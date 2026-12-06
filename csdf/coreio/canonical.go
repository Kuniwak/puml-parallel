package coreio

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Canonical is d with its states ordered by ID and its edges by source,
// event, destination, guard and post, and its end edges by source and
// guard, as Write writes them: the order the
// tools before csdf/core printed in, so that what a tool prints depends on
// the diagram and not on how it was built. Order means nothing to a
// diagram, so this changes only how it reads.
func Canonical(d *core.Diagram) (*core.Diagram, error) {
	type keyed struct {
		e   core.Edge
		key [5]string
	}
	edges := make([]keyed, len(d.Edges))
	for i, e := range d.Edges {
		guard, err := clause.Print(e.Guard)
		if err != nil {
			return nil, fmt.Errorf("coreio.Canonical: %w", err)
		}
		post, err := clause.Print(e.Post)
		if err != nil {
			return nil, fmt.Errorf("coreio.Canonical: %w", err)
		}
		edges[i] = keyed{e, [5]string{e.Src, event(e.Event), e.Dst, guard, post}}
	}
	slices.SortStableFunc(edges, func(a, b keyed) int {
		for i := range a.key {
			if c := cmp.Compare(a.key[i], b.key[i]); c != 0 {
				return c
			}
		}
		return 0
	})
	ends, err := canonicalEnds(d.Ends)
	if err != nil {
		return nil, fmt.Errorf("coreio.Canonical: %w", err)
	}
	out := *d
	out.Ends = ends
	out.States = slices.Sorted(slices.Values(d.States))
	out.Edges = make([]core.Edge, len(edges))
	for i, k := range edges {
		out.Edges[i] = k.e
	}
	return &out, nil
}

// canonicalEnds is ends ordered by source, then guard.
func canonicalEnds(ends []core.End) ([]core.End, error) {
	if ends == nil {
		return nil, nil
	}
	type keyed struct {
		e          core.End
		src, guard string
	}
	keys := make([]keyed, len(ends))
	for i, e := range ends {
		guard, err := clause.Print(e.Guard)
		if err != nil {
			return nil, err
		}
		keys[i] = keyed{e, e.Src, guard}
	}
	slices.SortStableFunc(keys, func(a, b keyed) int {
		return cmp.Or(cmp.Compare(a.src, b.src), cmp.Compare(a.guard, b.guard))
	})
	out := make([]core.End, len(keys))
	for i, k := range keys {
		out[i] = k.e
	}
	return out, nil
}

// WriteCanonical writes d in its canonical order, as Write writes
// Canonical(d).
func WriteCanonical(d *core.Diagram) (string, error) {
	canonical, err := Canonical(d)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonical: %w", err)
	}
	text, err := Write(canonical)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonical: %w", err)
	}
	return text, nil
}

// WriteCanonicalBytes writes the diagram in raw, a .puml text or a .png with
// its source embedded, in its canonical order: a global diagram as written
// (WritePromotion), reading none of the files it includes, any other as
// WriteCanonical writes it.
func WriteCanonicalBytes(raw []byte) (string, error) {
	src, err := pngsrc.Extract(raw)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: reading PlantUML source: %w", err)
	}
	tree, err := csdf.Parse("", src)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
	}
	if csdf.HoldsDirectives(tree.Body) {
		w, err := ReadPromotionAsWritten(src)
		if err != nil {
			return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
		}
		return WritePromotion(w)
	}
	d, err := Lower(tree, NoLift)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
	}
	return WriteCanonical(d)
}
