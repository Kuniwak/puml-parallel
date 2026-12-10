package core

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Show writes f, a clause of role lifted from a diagram recording the
// language recorded (nil for none), as a display shows it: its top-level
// conjuncts, each with the formulas of f it reads, those of a nested and in
// their place (clause.Flat), in their order.
type Show func(f clause.And, role Role, recorded *Language) ([]Conjunct, error)

// Written is the Spell writing back what show shows, conjunct after
// conjunct.
func Written(show Show) Spell {
	return func(f clause.And, role Role, recorded *Language) (clause.And, error) {
		conjuncts, err := show(f, role, recorded)
		if err != nil {
			return clause.And{}, err
		}
		var out clause.And
		for _, c := range conjuncts {
			out.Conjuncts = append(out.Conjuncts, c.Shown.Conjuncts...)
		}
		return out, nil
	}
}

// Spelling is the Show showing each conjunct of a clause, those of a nested
// and in their place, as spell writes it back, a clause of none without
// asking spell; a spell writing back other
// than one conjunct for each is an error.
func Spelling(spell Spell) Show {
	return func(f clause.And, role Role, recorded *Language) ([]Conjunct, error) {
		fs := clause.Flat(f)
		if len(fs) == 0 {
			return nil, nil
		}
		written, err := spell(clause.And{Conjuncts: fs}, role, recorded)
		if err != nil {
			return nil, err
		}
		if len(written.Conjuncts) != len(fs) {
			return nil, fmt.Errorf("core.Spelling: the spell wrote %d conjuncts back for %d", len(written.Conjuncts), len(fs))
		}
		out := make([]Conjunct, len(fs))
		for i, r := range fs {
			out[i] = Conjunct{Read: clause.And{Conjuncts: []clause.Formula{r}}, Shown: clause.And{Conjuncts: []clause.Formula{written.Conjuncts[i]}}}
		}
		return out, nil
	}
}

// ShowingLifted is lift recording the conjuncts it lifts, and the Show
// showing each run of conjuncts of a clause that one of them reads as that
// conjunct was shown, in a diagram recording the same language and in the
// same role, and each of the rest as spell writes it back: so a display
// shows a conjunct of its source as its glue wrote it, and a conjunct the
// tools made, as of composition or promotion, as the glue renders it
// (docs/NO_BUILTIN_SYNTAX.md, Display). A conjunct lifted twice is shown
// as it was first. The rest are shown as Spelling shows them.
func ShowingLifted(lift Lift, spell Spell) (Lift, Show) {
	shown := map[string]clause.And{}
	most := 0
	lifting := func(f clause.And, role Role, recorded *Language) (Lifted, error) {
		out, err := lift(f, role, recorded)
		if err != nil {
			return out, err
		}
		for _, c := range out.Conjuncts {
			read := clause.Flat(c.Read)
			k := shownKey(read, role, recorded)
			if _, ok := shown[k]; !ok {
				shown[k] = c.Shown
			}
			most = max(most, len(read))
		}
		return out, nil
	}
	showing := func(f clause.And, role Role, recorded *Language) ([]Conjunct, error) {
		var out []Conjunct
		var rest []clause.Formula
		flush := func() error {
			if len(rest) == 0 {
				return nil
			}
			spelled, err := Spelling(spell)(clause.And{Conjuncts: rest}, role, recorded)
			if err != nil {
				return err
			}
			out = append(out, spelled...)
			rest = nil
			return nil
		}
		fs := clause.Flat(f)
		for i := 0; i < len(fs); {
			n, as := longestShown(shown, fs[i:], most, role, recorded)
			if n == 0 {
				rest = append(rest, fs[i])
				i++
				continue
			}
			if err := flush(); err != nil {
				return nil, err
			}
			out = append(out, Conjunct{Read: clause.And{Conjuncts: fs[i : i+n]}, Shown: as})
			i += n
		}
		if err := flush(); err != nil {
			return nil, err
		}
		return out, nil
	}
	return lifting, showing
}

// longestShown is how many of the first conjuncts of fs, at most most, the
// longest run shown reads, and how it was shown; 0 when none is.
func longestShown(shown map[string]clause.And, fs []clause.Formula, most int, role Role, recorded *Language) (int, clause.And) {
	for n := min(most, len(fs)); n > 0; n-- {
		if as, ok := shown[shownKey(fs[:n], role, recorded)]; ok {
			return n, as
		}
	}
	return 0, clause.And{}
}

// shownKey names the conjuncts read in role, of a diagram recording the
// language recorded, by their whole structure.
func shownKey(read []clause.Formula, role Role, recorded *Language) string {
	var l Language
	if recorded != nil {
		l = *recorded
	}
	return fmt.Sprintf("%#v %q %t %#v", read, role, recorded == nil, l)
}
