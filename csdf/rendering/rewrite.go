package rendering

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// RewriteClause is f, a clause of role as written, spelled through g: its
// builtins and ∃ as g's markers, its atoms as they read, printed; ok is
// false, and f left as it is, when deprecated is false and the clause
// holds no marker to render again (migrating) either. Its markers are
// lifted in the marker version version, in a diagram recording the
// language recorded, nil for none.
//
// A marker g does not read back as what it spells, such as a ∃ whose body
// holds an atom of another language, is an error: only a glue of that
// language carries it.
func RewriteClause(g Glue, version string, f clause.And, role core.Role, recorded *core.Language, deprecated, migrating bool) (text string, ok bool, err error) {
	f, held, err := liftRewritten(g, version, f, role, recorded)
	if err != nil {
		return "", false, err
	}
	if !deprecated && !(migrating && held) {
		return "", false, nil
	}
	written, err := WriteClause(g, f, role)
	if err != nil {
		return "", false, err
	}
	text, err = clause.Print(written)
	if err != nil {
		return "", false, err
	}
	return text, true, nil
}

// carried refuses marked, f spelled through g, when g does not read it back
// as f.
func carried(g Glue, f, marked clause.And, role core.Role) error {
	l := g.Language()
	back, _, err := liftClause(g, marked, role, &l)
	if err != nil {
		return err
	}
	if clause.AlphaEqual(back, f) || clause.AlphaEqual(back, written(f)) {
		return nil
	}
	// f of a diagram recording no language keeps a conjunction of no
	// marker as one atom, which marked, recording g's language, reads as
	// its conjuncts.
	if read, _, err := liftClause(g, f, role, &l); err == nil && clause.AlphaEqual(back, read) {
		return nil
	}
	got, err := clause.Print(back)
	if err != nil {
		return err
	}
	want, err := clause.Print(f)
	if errors.Is(err, clause.ErrGlueSpelled) {
		// f holds a construct only a glue spells, such as an any_value,
		// which back, being no alpha-equal reading, does not hold as f
		// does: named as the glue renders it.
		if want, err = clause.Print(marked); err != nil {
			return err
		}
		return fmt.Errorf("the %s glue reads its markers of %q back as %q: a construct holding an atom of another language is carried only by a glue of that language: give the glue of the language of its atoms", l.Name, want, got)
	}
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("the %s glue reads its markers of %q back as %q: a construct holding an atom of another language is carried only by a glue of that language: give the glue of the language of its atoms", l.Name, want, got)
	}
	return nil
}

// written is f with each next-state term as its glue reads it back.
func written(f clause.And) clause.And {
	out := clause.And{}
	for _, c := range f.Conjuncts {
		if p, ok := c.(clause.Promote); ok {
			c = p.Written()
		}
		out.Conjuncts = append(out.Conjuncts, c)
	}
	return out
}
