package core

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// ShowingLifted is lift recording the conjuncts it lifts, and spell
// writing back each run of conjuncts of a clause that one of them reads as
// that conjunct was shown, in a diagram recording the same language and in
// the same role, and the rest as spell writes them: so a display shows a
// conjunct of its source as its glue wrote it, and a conjunct the tools
// made, as of composition or promotion, as the glue renders it
// (docs/NO_BUILTIN_SYNTAX.md, Display). A conjunct lifted twice is shown
// as it was first.
func ShowingLifted(lift Lift, spell Spell) (Lift, Spell) {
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
	spelling := func(f clause.And, role Role, recorded *Language) (clause.And, error) {
		var out, rest clause.And
		flush := func() error {
			if len(rest.Conjuncts) == 0 {
				return nil
			}
			written, err := spell(rest, role, recorded)
			if err != nil {
				return err
			}
			out.Conjuncts = append(out.Conjuncts, written.Conjuncts...)
			rest = clause.And{}
			return nil
		}
		fs := clause.Flat(f)
		for i := 0; i < len(fs); {
			n, as := longestShown(shown, fs[i:], most, role, recorded)
			if n == 0 {
				rest.Conjuncts = append(rest.Conjuncts, fs[i])
				i++
				continue
			}
			if err := flush(); err != nil {
				return clause.And{}, err
			}
			out.Conjuncts = append(out.Conjuncts, as.Conjuncts...)
			i += n
		}
		if err := flush(); err != nil {
			return clause.And{}, err
		}
		return out, nil
	}
	return lifting, spelling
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
