// Package opsem is the operational semantics of the CSPm fragment package
// cspm reads: the firing rules of Roscoe's The Theory and Practice of
// Concurrency, by which a process is explored into a labelled transition
// system whose states are the process terms it passes through
// (docs/CSPM.md).
package opsem

import "github.com/Kuniwak/puml-parallel/v14/cspm"

// term is a process term, a state of the LTS: one of the types below.
// Parentheses are left out; print puts back those the operators need.
type term interface{ level() int }

// The binding levels of the operators, as FDR binds them: the lower the
// tighter (docs/CSPM.md). An atom binds tightest.
const (
	levelAtom     = 0
	levelRename   = 1
	levelPrefix   = 13
	levelParallel = 19
	levelHide     = 21
)

// binaryLevels are the binding levels of the binary operators.
var binaryLevels = map[cspm.Op]int{
	cspm.OpSequential:     14,
	cspm.OpExternalChoice: 17,
	cspm.OpInternalChoice: 18,
	cspm.OpInterleave:     20,
}

// set is a set of events: as it is written, and its events.
type set struct {
	text   string
	events map[string]bool
}

type stopTerm struct{}

type skipTerm struct{}

// omegaTerm is Ω, the process that has terminated, written ✓.
type omegaTerm struct{}

// callTerm is a reference to the definition of a process.
type callTerm struct{ name string }

type prefixTerm struct {
	event string
	proc  term
}

// binaryTerm is "l op r" for an operator that associates to the left.
type binaryTerm struct {
	op   cspm.Op
	l, r term
}

// parKind is which parallel operator a parTerm is.
type parKind int

const (
	parInterleave parKind = iota
	parGeneralised
	parAlphabetised
)

// parTerm is "l ||| r", "l [| sync |] r" or "l [a || b] r".
type parTerm struct {
	kind parKind
	l, r term
	sync set
	a, b set
}

func (t parTerm) level() int {
	if t.kind == parInterleave {
		return binaryLevels[cspm.OpInterleave]
	}
	return levelParallel
}

// hideTerm is "proc \ set".
type hideTerm struct {
	proc term
	set  set
}

func (hideTerm) level() int { return levelHide }

// renameTerm is "proc[[from <- to, ...]]".
type renameTerm struct {
	proc  term
	pairs []cspm.RenamePair
}

func (renameTerm) level() int { return levelRename }

func (t binaryTerm) level() int { return binaryLevels[t.op] }
func (stopTerm) level() int     { return levelAtom }
func (skipTerm) level() int     { return levelAtom }
func (omegaTerm) level() int    { return levelAtom }
func (callTerm) level() int     { return levelAtom }
func (prefixTerm) level() int   { return levelPrefix }
