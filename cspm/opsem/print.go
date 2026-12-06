package opsem

import (
	"fmt"
	"strings"
)

// print writes t in CSPm, with the parentheses its operators need and no
// more; Ω is written ✓, which CSPm does not write.
func print(t term) string {
	switch t := t.(type) {
	case stopTerm:
		return "STOP"
	case skipTerm:
		return "SKIP"
	case omegaTerm:
		return "✓"
	case callTerm:
		return t.name
	case prefixTerm:
		return t.event + " -> " + operand(t.proc, levelPrefix)
	case parTerm:
		switch t.kind {
		case parInterleave:
			return operand(t.l, t.level()) + " ||| " + operand(t.r, t.level()-1)
		case parGeneralised:
			return operand(t.l, t.level()-1) + " [| " + t.sync.text + " |] " + operand(t.r, t.level()-1)
		}
		return operand(t.l, t.level()-1) + " [" + t.a.text + " || " + t.b.text + "] " + operand(t.r, t.level()-1)
	case hideTerm:
		return operand(t.proc, levelHide) + " \\ " + t.set.text
	case renameTerm:
		pairs := make([]string, len(t.pairs))
		for i, p := range t.pairs {
			pairs[i] = p.From.Name + " <- " + p.To.Name
		}
		return operand(t.proc, levelRename) + "[[" + strings.Join(pairs, ", ") + "]]"
	case binaryTerm:
		return operand(t.l, t.level()) + " " + string(t.op) + " " + operand(t.r, t.level()-1)
	}
	panic(fmt.Sprintf("opsem.print: a term of the type %T", t))
}

// operand writes t as an operand of an operator that takes one binding no
// looser than max, parenthesised if it binds looser.
func operand(t term, max int) string {
	if t.level() > max {
		return "(" + print(t) + ")"
	}
	return print(t)
}
