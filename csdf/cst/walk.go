package cst

// RepresentationsSyntax is a CSDF-REPRESENTATIONS line: the representations
// the clauses of the diagram are written in, by Names, in order.
type RepresentationsSyntax struct {
	Pos
	Names []string
}

// Representations is the names tree declares by its CSDF-REPRESENTATIONS
// line, nil when it declares none.
func Representations(tree *SyntaxTree) []string {
	if r := declaration(tree); r != nil {
		return r.Names
	}
	return nil
}

// declaration is the CSDF-REPRESENTATIONS line of tree, nil when none.
func declaration(tree *SyntaxTree) *RepresentationsSyntax {
	var found *RepresentationsSyntax
	_ = Walk(tree.Body, func(e Element) error {
		if r, ok := e.(*RepresentationsSyntax); ok && found == nil {
			found = r
		}
		return nil
	})
	return found
}

// Walk calls f on each element of body, those in state blocks and the
// lines of notes too, in the order written, and stops at the first error f
// returns.
func Walk(body []Element, f func(Element) error) error {
	for _, e := range body {
		if err := f(e); err != nil {
			return err
		}
		var inner []Element
		switch e := e.(type) {
		case *StateSyntax:
			inner = e.Body
		case *NoteSyntax:
			inner = e.Lines
		}
		if err := Walk(inner, f); err != nil {
			return err
		}
	}
	return nil
}

// ElementsOf are the elements of body of the kind E, those in state blocks
// and notes too, in the order Walk visits them.
func ElementsOf[E Element](body []Element) []E {
	var out []E
	_ = Walk(body, func(el Element) error {
		if e, ok := el.(E); ok {
			out = append(out, e)
		}
		return nil
	})
	return out
}
