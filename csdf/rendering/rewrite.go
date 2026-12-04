package rendering

import (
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
	f, held, err := liftVersion(g, version, f, role, recorded != nil, recorded != nil)
	if err != nil {
		return "", false, err
	}
	if !deprecated && !(migrating && held) {
		return "", false, nil
	}
	marked, _, err := markClause(g, f, role)
	if err != nil {
		return "", false, err
	}
	if err := carriedAs(g, f, marked, role, recorded); err != nil {
		return "", false, err
	}
	text, err = clause.Print(marked)
	if err != nil {
		return "", false, err
	}
	return text, true, nil
}

// carriedAs is carried of f read in a diagram recording the language
// recorded: one recording none keeps its atoms as written, so f is
// compared as read in g's language.
func carriedAs(g Glue, f, marked clause.And, role core.Role, recorded *core.Language) error {
	if recorded == nil {
		l := g.Language()
		var err error
		if f, _, err = liftClause(g, f, role, &l); err != nil {
			return err
		}
	}
	return carried(g, f, marked, role)
}

// carried refuses marked, f spelled through g, when g does not read it back
// as f.
func carried(g Glue, f, marked clause.And, role core.Role) error {
	l := g.Language()
	back, _, err := liftClause(g, marked, role, &l)
	if err != nil {
		return err
	}
	if clause.AlphaEqual(back, f) {
		return nil
	}
	want, err := clause.Print(f)
	if err != nil {
		return err
	}
	got, err := clause.Print(back)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("the %s glue reads its markers of %q back as %q: a construct holding an atom of another language is carried only by a glue of that language: give the glue of the language of its atoms", l.Name, want, got)
	}
	return nil
}
