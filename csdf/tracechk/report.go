package tracechk

import (
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/logic"
	"github.com/Kuniwak/puml-parallel/v14/csdf/obligation"
)

// WriteMarkdown writes the result as a Markdown section. A rejection says
// where no run performs the trace, or which refusal no state can make. An
// acceptance lists the runs performing the trace and the obligation that
// some of them is feasible, then each refusal and its obligation. Under
// ReadingMust it lists too, for every event of the trace and every path
// performing the prefix before it, the obligation that the state reached is
// unstable or can perform the event; it is headed REQUIREMENT FAILS when a
// path with no clause reaches a state refusing the next event, and REFUSAL
// POSSIBLE when every guard is true when only paths with clauses do. Each
// acceptance ends with a prompt asking a reader to decide the obligations.
//
// Under ExpectAbsent, which a Mode holds with ReadingMay only, a rejection is
// reported as ABSENT. An acceptance present whatever the clauses is reported
// as PRESENT; any other states the condition under which the trace with its
// refusals is absent after all, and its prompt asks a reader to decide it.
func WriteMarkdown(w io.Writer, d *core.Diagram, r Result, mode Mode) error {
	expect := mode.Expect()
	verdicts := verdictsOf(expect)
	var sb strings.Builder
	var err error
	switch {
	case r.Unperformed != nil:
		writeUnperformed(&sb, r, verdicts.rejected)
	case r.Unrefused != nil:
		writeUnrefused(&sb, r, verdicts.rejected)
	default:
		err = writeAcceptance(&sb, d, r, expect)
	}
	if err != nil {
		return fmt.Errorf("tracechk.WriteMarkdown: %w", err)
	}
	_, err = io.WriteString(w, sb.String())
	if err != nil {
		return fmt.Errorf("tracechk.WriteMarkdown: %w", err)
	}
	return nil
}

// verdicts are the headings of a report on a trace the check rejected and
// on one it accepted with every refusal shown.
type verdicts struct{ rejected, accepted string }

func verdictsOf(expect Expect) verdicts {
	switch expect {
	case ExpectPresent:
		return verdicts{rejected: "REJECTED", accepted: "ACCEPTED"}
	case ExpectAbsent:
		return verdicts{rejected: "ABSENT", accepted: "PRESENT"}
	default:
		panic(fmt.Sprintf("tracechk: unknown expectation %d", expect))
	}
}

func writeUnperformed(sb *strings.Builder, r Result, verdict string) {
	u := r.Unperformed
	fmt.Fprintf(sb, "# %s: %s\n\n", r.Trace.Name, verdict)
	fmt.Fprintf(sb, "After %s (%d of %d events) the diagram may be in %s.\n",
		prefixText(r.Trace.Events[:u.Index]), u.Index, len(r.Trace.Events), joinStates(u.States))
	fmt.Fprintf(sb, "None of them has an edge for `%s`, so no run of the diagram performs the trace\neven when every guard is true: this is not a trace of the diagram. A false\nguard only removes runs, so it is none whatever the clauses.\n\n", u.Event)
	fmt.Fprintf(sb, "- visible events enabled at these states: %s\n\n", joinEvents(u.Enabled))
}

func writeUnrefused(sb *strings.Builder, r Result, verdict string) {
	u := r.Unrefused
	fmt.Fprintf(sb, "# %s: %s\n\n", r.Trace.Name, verdict)
	fmt.Fprintf(sb, "After %s (%d of %d events) the diagram may be in %s.\n",
		prefixText(r.Trace.Events[:u.Refusal.After]), u.Refusal.After, len(r.Trace.Events), joinStates(u.States))
	if len(u.Stable) == 0 {
		sb.WriteString("None of them is stable.\n")
	}
	fmt.Fprintf(sb, "Each has a `tau` edge or an edge for some of %s with no guard\nand no post, so the diagram cannot refuse them there, whatever its clauses.\n\n", joinEvents(u.Refusal.Events))
	sb.WriteString("An edge with no guard and no post is taken as enabled, and a false guard\nonly removes states the diagram may be in.\n\n")
}

func writeAcceptance(sb *strings.Builder, d *core.Diagram, r Result, expect Expect) error {
	heading := verdictsOf(expect).accepted + " when every guard is true"
	if !allShown(r) {
		heading = "REFUSAL NOT SHOWN when every guard is true"
	}
	if refusesSomewhere(r) {
		heading = "REFUSAL POSSIBLE when every guard is true"
		failing, err := refusesWhateverClauses(d, r)
		if err != nil {
			return err
		}
		if failing {
			heading = "REQUIREMENT FAILS"
		}
	}
	certain := false
	if expect == ExpectAbsent {
		var err error
		certain, err = presentWhateverClauses(d, r)
		if err != nil {
			return err
		}
		if certain {
			heading = verdictsOf(expect).accepted
		}
	}
	fmt.Fprintf(sb, "# %s: %s\n\n", r.Trace.Name, heading)
	var writeBody func(*strings.Builder, *core.Diagram, Result) error
	var prompt string
	switch r.Reading {
	case ReadingMust:
		writeBody, prompt = writeSteps, mustPrompt
	case ReadingMay:
		writeBody, prompt = writeRuns, mayPrompt
	default:
		panic(fmt.Sprintf("tracechk: unknown reading %d", r.Reading))
	}
	if err := writeBody(sb, d, r); err != nil {
		return err
	}
	for i, rs := range r.Refused {
		if err := writeRefusal(sb, d, r.Trace, i+1, rs); err != nil {
			return err
		}
	}
	switch expect {
	case ExpectPresent:
	case ExpectAbsent:
		if certain {
			sb.WriteString("## Absence\n\nThe trace with its refusals is expected to be absent from the diagram, and\nevery obligation above holds whatever the clauses: it is present.\n\n")
			return nil
		}
		if err := writeAbsence(sb, d, r); err != nil {
			return err
		}
		prompt = absentPrompt
	default:
		panic(fmt.Sprintf("tracechk: unknown expectation %d", expect))
	}
	sb.WriteString(prompt)
	return nil
}

// writeAbsence states, for a trace accepted under ReadingMay, when it is
// absent from the diagram with its refusals after all: when the obligation
// of its runs or of some refusal fails.
func writeAbsence(sb *strings.Builder, d *core.Diagram, r Result) error {
	sb.WriteString(`## Absence

The trace with its refusals is expected to be absent from the diagram. It is
absent iff some obligation above fails:

`)
	ob, err := someFeasible(d, r.Runs)
	if err != nil {
		return err
	}
	disjuncts := []logic.Formula{logic.Not(ob)}
	for _, rs := range r.Refused {
		ob, err := refusalObligation(d, rs)
		if err != nil {
			return err
		}
		disjuncts = append(disjuncts, logic.Not(ob))
	}
	fmt.Fprintf(sb, "Absent iff: %s\n\n", notation.Spell(logic.Or(disjuncts...)))
	return nil
}

const absentPrompt = `## Prompt

Decide whether the trace with its refusals is absent from the diagram,
reading each atom as the statement its text makes of its holes. Answer
ABSENT, naming an obligation above that fails and why no valuation
satisfies it, or PRESENT, giving valuations that satisfy every obligation
above. A guard is not true because it is written down. PRESENT settles
that the trace with its refusals is one of the diagram; ABSENT settles
that it is not only for the listed paths, since paths going round a
` + "`tau`" + ` cycle are not listed.

`

// writeSteps states, under ReadingMust, the runs performing the trace and,
// for every event of the trace and every path performing the prefix before
// it, the obligation that the state reached is unstable or can perform the
// event.
func writeSteps(sb *strings.Builder, d *core.Diagram, r Result) error {
	if err := writeRuns(sb, d, r); err != nil {
		return err
	}
	sb.WriteString(`The diagram is also required never to refuse the next event of the trace by
internal choice: after every prefix, every stable state it may be in can
perform the next event. Each path below reaches a state the diagram may be in
after a prefix; its obligation is that, if the clauses along it hold, the
state has an enabled ` + "`tau`" + ` edge or an enabled edge for the next event. This
tool does not evaluate the atoms of the clauses. A path never revisits a state
within one run of ` + "`tau`" + ` edges, so paths going round a ` + "`tau`" + ` cycle, and
their obligations, are not listed.

`)
	for _, step := range r.Steps {
		fmt.Fprintf(sb, "## Event %d: `%s` after %s\n\n", step.Index+1, step.Event, prefixText(r.Trace.Events[:step.Index]))
		for j, p := range step.Paths {
			fmt.Fprintf(sb, "### Path %d.%d: reaches %s\n\n", step.Index+1, j+1, p.Dst)
			if err := writePathTable(sb, d, p.Path); err != nil {
				return err
			}
			if p.Refuses() {
				fmt.Fprintf(sb, "%s is stable and has no edge for `%s`, so the diagram may refuse `%s` there\nby internal choice, and the requirement fails, unless the path is infeasible.\n\n", p.Dst, step.Event, step.Event)
			}
			if err := writeObligation(sb, d, p); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeRuns states, under ReadingMay, every run performing the trace and the
// obligation that the clauses along some of them can all hold.
func writeRuns(sb *strings.Builder, d *core.Diagram, r Result) error {
	sb.WriteString(`Some run of the diagram performs the trace when every guard is taken as true.
Whether one does in fact depends on the clauses below, whose atoms this tool
does not evaluate. A path never revisits a state within one run of ` + "`tau`" + `
edges, so runs going round a ` + "`tau`" + ` cycle are not listed.

`)
	fmt.Fprintf(sb, "- trace: %s\n\n", joinEvents(r.Trace.Events))
	sb.WriteString("## Runs\n\nThe trace is one of the diagram iff some run below is feasible, that is, iff\nthe clauses along it can all hold.\n\n")
	for i, path := range r.Runs {
		fmt.Fprintf(sb, "### Run %d\n\n", i+1)
		if err := writePathTable(sb, d, path); err != nil {
			return err
		}
	}
	ob, err := someFeasible(d, r.Runs)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "Obligation: %s\n\n", notation.Spell(ob))
	return nil
}

const mustPrompt = `## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and valuations that satisfy its premise
but not its conclusion, or, for the runs or a refusal, why no valuation
satisfies it. A guard is not true because it is written down: the
requirement holds only if the clauses make every obligation hold. For the
obligations of the paths, FAILS settles that the requirement fails; HOLDS
settles that it holds only for the listed paths, since paths going round a
` + "`tau`" + ` cycle are not listed. For the runs and each refusal it is the other
way round: HOLDS settles them, FAILS only for the listed paths.

`

const mayPrompt = `## Prompt

Decide whether every obligation above holds, reading each atom as the
statement its text makes of its holes. Answer HOLDS, or FAILS naming the
first obligation that does not hold and why no valuation satisfies it. A
guard is not true because it is written down: the trace is a trace of the
diagram only if its obligation holds, and each refusal is one of the diagram
only if its obligation holds. HOLDS settles that the trace and each refusal
are; FAILS settles that one is not only for the listed paths, since paths
going round a ` + "`tau`" + ` cycle are not listed.

`

// writeRefusal states, for the n-th refusal of t, the paths to the states
// that may refuse its events, the edges out of each that must be disabled
// for it to, and the obligation that along some path the clauses can all
// hold with those edges disabled.
func writeRefusal(sb *strings.Builder, d *core.Diagram, t Trace, n int, rs RefusalStep) error {
	fmt.Fprintf(sb, "## Refusal %d: %s after %s", n, joinEvents(rs.Refusal.Events), prefixText(t.Events[:rs.Refusal.After]))
	if rs.Shown() {
		sb.WriteString("\n\n")
	} else {
		sb.WriteString(": NOT SHOWN\n\nWith every guard true, and a `tau` edge making its state unstable whatever\nits guard, no state the diagram may be in refuses them.\n\n")
	}
	sb.WriteString(`Each path below reaches a state the diagram may be in after the prefix. The
state refuses them iff every edge listed out of it, each with a guard or a
post, is disabled; this tool does not decide whether one is. The refusal is
one of the diagram iff along some path the clauses can all hold with those
edges disabled.

`)
	for j, p := range rs.Paths {
		fmt.Fprintf(sb, "### Path R%d.%d: reaches %s\n\n", n, j+1, p.Dst)
		if err := writePathTable(sb, d, p.Path); err != nil {
			return err
		}
		if len(p.Blockers) > 0 {
			sb.WriteString("| edge out of the reached state, which must be disabled | transition | guard | post |\n")
			sb.WriteString("|-------------------------------------------------------|------------|-------|------|\n")
			for _, e := range p.Blockers {
				row, err := edgeCells(e)
				if err != nil {
					return err
				}
				fmt.Fprintf(sb, "| `%s` | %s |\n", e.Event.Label(), row)
			}
			sb.WriteString("\n")
		}
	}
	ob, err := refusalObligation(d, rs)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "Obligation: %s\n\n", notation.Spell(ob))
	return nil
}

// RefusalFormula is the formula that the diagram, along p, reaches a state
// that refuses the events of its refusal:
//
//	∃ v@0 k#1 v@1 … . clauses along p ∧ ¬enabled(b_1) ∧ ¬enabled(b_2) ∧ …
//
// over the blockers b_j of p, each enabled(b_j) (obligation.Enabled) read
// at the values after the last step of p. A tau edge is a blocker, so the
// state is stable exactly when every tau edge out of it is disabled. With no
// blocker it is the feasibility of p.
func RefusalFormula(d *core.Diagram, p RefusalPath) (logic.Formula, error) {
	r := run{}
	along, err := r.pathClauses(d, p.Path)
	if err != nil {
		return nil, fmt.Errorf("tracechk.RefusalFormula: %w", err)
	}
	conjuncts := []logic.Formula{along}
	for _, b := range p.Blockers {
		enabled, err := enabled(d, b)
		if err != nil {
			return nil, fmt.Errorf("tracechk.RefusalFormula: %w", err)
		}
		before, err := r.before(d, b, len(p.Path))
		if err != nil {
			return nil, fmt.Errorf("tracechk.RefusalFormula: %w", err)
		}
		conjuncts = append(conjuncts, logic.Not(logic.Rename(enabled, before)))
	}
	f, err := r.some(logic.Simplify(logic.And(conjuncts...)))
	if err != nil {
		return nil, fmt.Errorf("tracechk.RefusalFormula: %w", err)
	}
	return f, nil
}

// presence is that the diagram performs the trace of r, accepted under
// ReadingMay, and makes each of its refusals: the conjunction of the
// obligation of its runs and of each refusal.
func presence(d *core.Diagram, r Result) (logic.Formula, error) {
	ob, err := someFeasible(d, r.Runs)
	if err != nil {
		return nil, err
	}
	conjuncts := []logic.Formula{ob}
	for _, rs := range r.Refused {
		ob, err := refusalObligation(d, rs)
		if err != nil {
			return nil, err
		}
		conjuncts = append(conjuncts, ob)
	}
	return logic.Simplify(logic.And(conjuncts...)), nil
}

// presentWhateverClauses says whether r is a trace accepted under
// ReadingMay whose presence simplifies to true, so that the diagram performs
// it and makes each of its refusals whatever the clauses.
func presentWhateverClauses(d *core.Diagram, r Result) (bool, error) {
	if r.Reading != ReadingMay || !r.Accepted() {
		return false, nil
	}
	f, err := presence(d, r)
	if err != nil {
		return false, err
	}
	return logic.IsTrue(f), nil
}

// refusesWhateverClauses says whether r, checked under ReadingMust, has a
// path to a state refusing the next event along which the clauses hold
// whatever they are, so that the requirement fails whatever the clauses.
func refusesWhateverClauses(d *core.Diagram, r Result) (bool, error) {
	for _, s := range r.Steps {
		for _, p := range s.Paths {
			if !p.Refuses() {
				continue
			}
			f, err := feasible(d, p.Path)
			if err != nil {
				return false, err
			}
			if logic.IsTrue(logic.Simplify(f)) {
				return true, nil
			}
		}
	}
	return false, nil
}

// refusalObligation is that the diagram makes the refusal of rs along some
// of its paths.
func refusalObligation(d *core.Diagram, rs RefusalStep) (logic.Formula, error) {
	disjuncts := make([]logic.Formula, 0, len(rs.Paths))
	for _, p := range rs.Paths {
		f, err := RefusalFormula(d, p)
		if err != nil {
			return nil, err
		}
		disjuncts = append(disjuncts, f)
	}
	return logic.Or(disjuncts...), nil
}

// feasible is the formula that the clauses along path can all hold: their
// conjunction, every value of the path bound existentially.
func feasible(d *core.Diagram, path Path) (logic.Formula, error) {
	r := run{}
	along, err := r.pathClauses(d, path)
	if err != nil {
		return nil, err
	}
	return r.some(along)
}

// someFeasible is the formula that some of paths is feasible.
func someFeasible(d *core.Diagram, paths []Path) (logic.Formula, error) {
	disjuncts := make([]logic.Formula, 0, len(paths))
	for _, path := range paths {
		f, err := feasible(d, path)
		if err != nil {
			return nil, err
		}
		disjuncts = append(disjuncts, f)
	}
	return logic.Or(disjuncts...), nil
}

// writePathTable tabulates the start edge as step 0 and each edge of the
// path as the following steps, then names the values each step reaches: the
// variable v of the state after step i is v@i, and a field k step i
// receives is k#i.
func writePathTable(sb *strings.Builder, d *core.Diagram, path Path) error {
	sb.WriteString("| step | event | transition | guard | post |\n")
	sb.WriteString("|-----:|-------|------------|-------|------|\n")
	post, err := cell(d.InitPost)
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "| 0 | (start) | `%s --> %s`%s |  | %s |\n", core.Pseudo, d.Init, line(d.InitLine), post)
	for i, e := range path {
		row, err := edgeCells(e)
		if err != nil {
			return err
		}
		fmt.Fprintf(sb, "| %d | `%s` | %s |\n", i+1, e.Event.Label(), row)
	}
	sb.WriteString("\n")

	fmt.Fprintf(sb, "- after step 0: %s (%s)\n", d.Init, valuesOf(d, d.Init, 0))
	for i, e := range path {
		if terminates(e) {
			continue
		}
		fmt.Fprintf(sb, "- after step %d: %s (%s)\n", i+1, e.Dst, valuesOf(d, e.Dst, i+1))
	}
	sb.WriteString("\n")
	return nil
}

// edgeCells are the transition, guard and post cells of e.
func edgeCells(e core.Edge) (string, error) {
	guard, err := cell(e.Guard)
	if err != nil {
		return "", err
	}
	post, err := cell(e.Post)
	if err != nil {
		return "", err
	}
	dst := e.Dst
	if terminates(e) {
		dst = core.Pseudo
	}
	return fmt.Sprintf("`%s --> %s`%s | %s | %s", e.Src, dst, line(e.Line), guard, post), nil
}

// terminates says whether e is an end edge, which Graph reads as ✓ into
// core.Omega: a report writes it as drawn, Src --> [*], names no state after
// it, and it has no clause, so it adds none to a path.
func terminates(e core.Edge) bool { return e.Dst == core.Omega }

// enabled is when e is enabled (obligation.Enabled): always, for an end
// edge, which has no guard (terminates).
func enabled(d *core.Diagram, e core.Edge) (logic.Formula, error) {
	if terminates(e) {
		return logic.True, nil
	}
	return obligation.Enabled(*d, e)
}

// writeObligation states, for one prefix path, that the values it reaches
// are unstable or enable the next event.
func writeObligation(sb *strings.Builder, d *core.Diagram, p PrefixPath) error {
	n := len(p.Path)
	if len(p.Taus) > 0 || len(p.Next) > 0 {
		sb.WriteString("| edge out of the reached state | transition | guard | post |\n")
		sb.WriteString("|-------------------------------|------------|-------|------|\n")
		for _, group := range []struct {
			kind  string
			edges []core.Edge
		}{{"tau", p.Taus}, {"next", p.Next}} {
			for _, e := range group.edges {
				row, err := edgeCells(e)
				if err != nil {
					return err
				}
				fmt.Fprintf(sb, "| %s | %s |\n", group.kind, row)
			}
		}
		sb.WriteString("\n")
	}

	r := run{}
	var conclusion []logic.Formula
	for _, e := range append(append([]core.Edge{}, p.Taus...), p.Next...) {
		enabled, err := enabled(d, e)
		if err != nil {
			return err
		}
		before, err := r.before(d, e, n)
		if err != nil {
			return err
		}
		conclusion = append(conclusion, logic.Rename(enabled, before))
	}
	along, err := r.pathClauses(d, p.Path)
	if err != nil {
		return err
	}
	ob, err := r.every(logic.Simplify(logic.Implies(along, logic.Or(conclusion...))))
	if err != nil {
		return err
	}
	fmt.Fprintf(sb, "Obligation: %s\n\n", notation.Spell(ob))
	return nil
}

// notation spells the formulas of a report, a space after each quantifier.
var notation = func() logic.Notation {
	n, err := logic.NewNotation(logic.Connectives{
		And: " ∧ ", Or: " ∨ ", Not: "¬", Implies: " → ",
		Exists: "∃ ", Forall: "∀ ", True: "true", False: "false",
	})
	if err != nil {
		panic(fmt.Sprintf("tracechk: the notation of a report is ill made: %v", err))
	}
	return n
}()

// run holds the type of each value along a run a report names: those
// obligation.After and obligation.Received name, which every variable of an
// obligation is.
type run map[logic.Var]string

// at is the value of the state variable v of d after step i.
func (r run) at(d *core.Diagram, v string, i int) (logic.Var, error) {
	t, err := d.VarType(v)
	if err != nil {
		return "", err
	}
	return r.add(obligation.After(v, i, t)), nil
}

// received is the value the j-th field of e receives at step i.
func (r run) received(d *core.Diagram, e core.Event, j, i int) (logic.Var, error) {
	t, err := d.FieldType(e, j)
	if err != nil {
		return "", err
	}
	return r.add(obligation.Received(e.Fields[j].Name, i, t)), nil
}

func (r run) add(v obligation.Value) logic.Var {
	r[v.Var] = v.Type
	return v.Var
}

// some binds the free variables of f existentially, and every universally,
// each of its type.
func (r run) some(f logic.Formula) (logic.Formula, error) {
	return r.bind(f, logic.ExistsTyped)
}

func (r run) every(f logic.Formula) (logic.Formula, error) {
	return r.bind(f, logic.ForallTyped)
}

func (r run) bind(f logic.Formula, q func([]logic.Var, []string, logic.Formula) logic.Formula) (logic.Formula, error) {
	vars := logic.FreeVars(f)
	if len(vars) == 0 {
		return f, nil
	}
	types := make([]string, len(vars))
	for i, v := range vars {
		typ, ok := r[v]
		if !ok {
			return nil, fmt.Errorf("tracechk: %s is no value of the run", v)
		}
		types[i] = typ
	}
	return q(vars, types, f), nil
}

// before maps the variables of the source of e to their values after step n,
// those e is taken from.
func (r run) before(d *core.Diagram, e core.Edge, n int) (map[logic.Var]logic.Var, error) {
	m := map[logic.Var]logic.Var{}
	for _, v := range d.Vars[e.Src] {
		x, err := r.at(d, v, n)
		if err != nil {
			return nil, err
		}
		m[logic.Var(v)] = x
	}
	return m, nil
}

// startClause is the post of the start edge over the values after step 0.
func (r run) startClause(d *core.Diagram) (logic.Formula, error) {
	f, err := obligation.Formula(d.InitPost)
	if err != nil {
		return nil, fmt.Errorf("the start post: %w", err)
	}
	m := map[logic.Var]logic.Var{}
	for _, v := range d.Vars[d.Init] {
		x, err := r.at(d, v, 0)
		if err != nil {
			return nil, fmt.Errorf("the start post: %w", err)
		}
		m[obligation.Var(clause.Free{Name: v, Primed: true})] = x
	}
	return logic.Rename(f, m), nil
}

// pathClauses is the conjunction of the clauses along a path, from the
// start post: the guard and post of step i read the values after step i-1,
// the fields it receives and the values after it.
func (r run) pathClauses(d *core.Diagram, path Path) (logic.Formula, error) {
	start, err := r.startClause(d)
	if err != nil {
		return nil, err
	}
	conjuncts := []logic.Formula{start}
	for i, e := range path {
		if terminates(e) {
			continue
		}
		step, err := obligation.Step(*d, e)
		if err != nil {
			return nil, err
		}
		m, err := r.before(d, e, i)
		if err != nil {
			return nil, err
		}
		for _, v := range d.Vars[e.Dst] {
			x, err := r.at(d, v, i+1)
			if err != nil {
				return nil, err
			}
			m[obligation.Var(clause.Free{Name: v, Primed: true})] = x
		}
		for j, f := range e.Event.Fields {
			if f.Send {
				continue
			}
			x, err := r.received(d, e.Event, j, i+1)
			if err != nil {
				return nil, err
			}
			m[logic.Var(f.Name)] = x
		}
		conjuncts = append(conjuncts, logic.Rename(step, m))
	}
	return logic.Simplify(logic.And(conjuncts...)), nil
}

func prefixText(events []string) string {
	if len(events) == 0 {
		return "the empty prefix"
	}
	return joinEvents(events)
}

// cell renders a clause in a Markdown table cell, where a bar would end it.
func cell(f clause.And) (string, error) {
	if len(f.Conjuncts) == 0 {
		return "true", nil
	}
	s, err := clause.Print(f)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(s, "|", "\\|"), nil
}

// valuesOf names the values of the variables of the state s after step i.
func valuesOf(d *core.Diagram, s string, i int) string {
	vars := d.Vars[s]
	if len(vars) == 0 {
		return "no variables"
	}
	names := make([]string, len(vars))
	for j, v := range vars {
		names[j] = string(obligation.AfterVar(v, i))
	}
	return strings.Join(names, ", ")
}

func joinEvents(events []string) string {
	if len(events) == 0 {
		return "(none)"
	}
	ss := make([]string, len(events))
	for i, e := range events {
		ss[i] = "`" + e + "`"
	}
	return strings.Join(ss, ", ")
}

func joinStates(states []string) string {
	return strings.Join(states, ", ")
}

// line is where an edge was read, " (L<n>)", or nothing for one no reader
// read.
func line(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" (L%d)", n)
}
