package lint

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// PostLeavesVariableFreeRule reports a post that never names a state
// variable of its target after the step. A post is a formula over v and v'
// (docs/CLAUSE_DESIGN.md); a v' it does not name is constrained by nothing,
// so after the step v may be any value of its type. That is legal, and it
// is how a nondeterministic choice is written, but it is more often a
// forgotten @eq(v', v).
//
// A variable counts as named when its primed name occurs anywhere in a term
// the post reads (core.UnnamedAfter): in an atom's hole, in a builtin (@eq,
// @frame, @update, @at, …), as a key or an argument of a function. An
// intended choice is said by
// binding it, `@exists(x : T) (@eq(v', x))` over the declared type T of v,
// which names v' and so silences the rule; the suggestion binds a name
// apart from those the edge reads (core.Diagram.BindersApart). An atom
// naming v' silences it too, but an atom is an environment function csdfirbmc
// refuses to leave undecided, so it is never suggested. The start edge is checked as every other edge, against the
// variables of the start state. Findings are HINTs.
//
// In the post mode next-state-func a post is a function returning the
// states after the step, each a value of every variable
// (docs/NEXT_STATE_FUNCTIONS.md), so it leaves none free; but a post
// naming no function keeps nothing by default, so an edge whose target has
// variables and whose post is empty is an ERROR.
//
// Spell writes a post back as the diagram spells it, for the message to
// quote (core.Spell): core.AsWritten for a diagram recording no language.
type PostLeavesVariableFreeRule struct {
	Spell core.Spell
}

func (PostLeavesVariableFreeRule) ID() string { return "post-leaves-variable-free" }

func (PostLeavesVariableFreeRule) Description() string {
	return "A post that never names a variable of its target after the step lets it take any value, often a forgotten @eq(v', v)."
}

func (r PostLeavesVariableFreeRule) Check(in *Input) []Finding {
	d := in.Diagram
	if d == nil {
		return nil
	}
	if d.PostMode == core.PostModeNextStateFunc {
		return r.checkNextStateFuncs(in.File, d)
	}

	var findings []Finding
	if free := core.UnnamedAfter(d.InitPost, d.Vars[d.Init]); len(free) > 0 {
		findings = append(findings, r.finding(in.File, d, d.InitLine, d.InitLine, d.InitPost, free, func(post string) string {
			return fmt.Sprintf(
				"The start edge to state `%s` has the post `%s`, which does not name %s, so %s may start as any value of its type. Give it a start value in the post, such as `@eq(%[5]s, …)`; if any start value is intended, say so by binding it, such as `%[6]s`.",
				d.Init, post, quoted(primed(free), ", "), quoted(free, ", "), primed(free)[0], choice(d, free[0], d.FreshStartBinder("x")),
			)
		}))
	}
	for _, edge := range d.Edges {
		free := core.UnnamedAfter(edge.Post, d.Vars[edge.Dst])
		if len(free) == 0 {
			continue
		}
		findings = append(findings, r.finding(in.File, d, edge.Line, edge.Line, edge.Post, free, func(post string) string {
			return fmt.Sprintf(
				"The edge `%s` -> `%s` on `%s` has the post `%s`, which does not name %s, so after the step %s may be any value of its type. If it should not change, keep it in the post, such as `@eq(%[7]s, %[8]s)`; if the choice is intended, say so by binding it, such as `%[9]s`.",
				edge.Src, edge.Dst, edge.Event.Label(), post, quoted(primed(free), ", "), quoted(free, ", "), primed(free)[0], free[0],
				choice(d, free[0], d.FreshBinder(edge, "x")),
			)
		}))
	}
	return findings
}

// checkNextStateFuncs is Check of d in the post mode next-state-func: an
// ERROR for each edge, the start edge included, whose target has variables
// and whose post names no next-state function.
func (r PostLeavesVariableFreeRule) checkNextStateFuncs(file string, d *core.Diagram) []Finding {
	var findings []Finding
	missing := func(line, edgeLine int, post clause.And, vars []string, message string) {
		if len(post.Conjuncts) > 0 || len(vars) == 0 {
			return
		}
		findings = append(findings, Finding{File: file, StartLine: line, EndLine: line, EdgeLine: edgeLine, RuleID: r.ID(), Severity: SeverityError, Message: message})
	}
	missing(d.InitLine, d.InitLine, d.InitPost, d.Vars[d.Init], fmt.Sprintf(
		"The start edge to state `%s` names no next-state function, so it gives no value to %s at the start: in the post mode next-state-func a post keeps nothing by default (docs/NEXT_STATE_FUNCTIONS.md). Name the function that returns the start states in the post.",
		d.Init, quoted(d.Vars[d.Init], ", "),
	))
	for _, edge := range d.Edges {
		missing(edge.Line, edge.Line, edge.Post, d.Vars[edge.Dst], fmt.Sprintf(
			"The edge `%s` -> `%s` on `%s` names no next-state function, so it gives no value to %s after the step: in the post mode next-state-func a post keeps nothing by default (docs/NEXT_STATE_FUNCTIONS.md). Name the function that returns the states after the step in the post.",
			edge.Src, edge.Dst, edge.Event.Label(), quoted(d.Vars[edge.Dst], ", "),
		))
	}
	return findings
}

// finding is the HINT on line, of the edge at edgeLine, for a post of d
// that leaves free free, its message made by message from the post as d
// spells it, or the ERROR saying the post does not print.
func (r PostLeavesVariableFreeRule) finding(file string, d *core.Diagram, line, edgeLine int, post clause.And, free []string, message func(post string) string) Finding {
	f := Finding{File: file, StartLine: line, EndLine: line, EdgeLine: edgeLine, RuleID: r.ID(), Severity: SeverityHint}
	printed, err := r.write(d, post)
	if err != nil {
		f.Severity = SeverityError
		f.Message = fmt.Sprintf(
			"The post on this line leaves %s free but cannot be printed: %s. A diagram the reader read always prints, so this is a bug of csdflint; please report it.",
			quoted(free, ", "), err,
		)
		return f
	}
	f.Message = message(printed)
	return f
}

// choice is the post that says v takes any value of its declared type,
// @exists(x : T) (@eq(v', x)), binding x, a name the reader accepts there.
func choice(d *core.Diagram, v, x string) string {
	typ := "<type>"
	if t, err := d.VarType(v); err == nil {
		typ = t.String()
	}
	return fmt.Sprintf("@exists(%s : %s) (@eq(%s', %s))", x, typ, v, x)
}

// primed are names, each primed.
func primed(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = n + "'"
	}
	return out
}

// quoted is names each in backquotes, joined by sep.
func quoted(names []string, sep string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = "`" + n + "`"
	}
	return strings.Join(q, sep)
}

// write is the post as d spells it (Spell), printed.
func (r PostLeavesVariableFreeRule) write(d *core.Diagram, post clause.And) (string, error) {
	spelled, err := r.Spell(post, core.RolePost, d.Language)
	if err != nil {
		return "", err
	}
	return clause.Print(spelled)
}
