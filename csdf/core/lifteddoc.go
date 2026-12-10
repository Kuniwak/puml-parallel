package core

// LiftedDoc is a Lifted as JSON holds it: its clause and its conjuncts,
// each a list of FormulaDoc.
type LiftedDoc struct {
	Clause    []FormulaDoc  `json:"clause"`
	Conjuncts []ConjunctDoc `json:"conjuncts"`
}

// ConjunctDoc is a Conjunct as a LiftedDoc holds it.
type ConjunctDoc struct {
	Read  []FormulaDoc `json:"read"`
	Shown []FormulaDoc `json:"shown"`
}

// LiftedDocOf is the LiftedDoc of l.
func LiftedDocOf(l Lifted) (LiftedDoc, error) {
	clauseDoc, err := FormulaDocOf(l.Clause)
	if err != nil {
		return LiftedDoc{}, err
	}
	out := LiftedDoc{Clause: clauseDoc}
	for _, c := range l.Conjuncts {
		read, err := FormulaDocOf(c.Read)
		if err != nil {
			return LiftedDoc{}, err
		}
		shown, err := FormulaDocOf(c.Shown)
		if err != nil {
			return LiftedDoc{}, err
		}
		out.Conjuncts = append(out.Conjuncts, ConjunctDoc{Read: read, Shown: shown})
	}
	return out, nil
}

// LiftedOfDoc is the Lifted of doc.
func LiftedOfDoc(doc LiftedDoc) (Lifted, error) {
	c, err := FormulaOfDocs(doc.Clause)
	if err != nil {
		return Lifted{}, err
	}
	out := Lifted{Clause: c}
	for _, cd := range doc.Conjuncts {
		read, err := FormulaOfDocs(cd.Read)
		if err != nil {
			return Lifted{}, err
		}
		shown, err := FormulaOfDocs(cd.Shown)
		if err != nil {
			return Lifted{}, err
		}
		out.Conjuncts = append(out.Conjuncts, Conjunct{Read: read, Shown: shown})
	}
	return out, nil
}
