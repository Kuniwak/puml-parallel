package coreio

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/pngsrc"
)

// Canonical is d with its states ordered by ID and its edges by source,
// event, destination, guard and post, and its end edges by source, as
// Write writes them: the order the tools before csdf/core printed in, so
// that what a tool prints depends on the diagram and not on how it was
// built. Order means nothing to a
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
	out := *d
	out.Ends = canonicalEnds(d.Ends)
	out.States = slices.Sorted(slices.Values(d.States))
	out.Edges = make([]core.Edge, len(edges))
	for i, k := range edges {
		out.Edges[i] = k.e
	}
	return &out, nil
}

// canonicalEnds is ends ordered by source.
func canonicalEnds(ends []core.End) []core.End {
	if ends == nil {
		return nil
	}
	out := slices.Clone(ends)
	slices.SortStableFunc(out, func(a, b core.End) int { return cmp.Compare(a.Src, b.Src) })
	return out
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
// WriteCanonical writes it. file is the file raw was read from, as given,
// "-" for standard input.
func WriteCanonicalBytes(file string, source io.Reader) (string, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
	}
	src, err := pngsrc.Extract(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: reading PlantUML source: %w", err)
	}
	tree, err := csdf.Parse(file, strings.NewReader(src))
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
	}
	if csdf.HoldsDirectives(tree.Body) {
		w, err := ReadPromotionAsWritten(file, strings.NewReader(src))
		if err != nil {
			return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
		}
		return WritePromotion(w)
	}
	d, err := Lower(file, tree, NoLift)
	if err != nil {
		return "", fmt.Errorf("coreio.WriteCanonicalBytes: %w", err)
	}
	return WriteCanonical(d)
}
