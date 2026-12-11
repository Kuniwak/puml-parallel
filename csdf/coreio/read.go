// Package coreio reads and writes csdf/core diagrams in the .puml syntax
// (docs/SYNTAX.md), their clauses in the csdf/clause syntax.
package coreio

import (
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// ReadAuthored reads a diagram an author wrote in source, read from file
// as given, "-" for standard input: its syntax tree (csdf.Parse), lowered
// by LowerAuthored.
func ReadAuthored(file string, source io.Reader) (*core.Diagram, error) {
	tree, err := csdf.Parse(file, source)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadAuthored: %w", err)
	}
	d, err := LowerAuthored(file, tree)
	if err != nil {
		return nil, fmt.Errorf("coreio.ReadAuthored: %w", err)
	}
	return d, nil
}

// Read reads a diagram a tool wrote, such as Write's, in source, read from
// file as given, "-" for standard input: its syntax tree (csdf.Parse),
// lowered by Lower.
func Read(file string, source io.Reader) (*core.Diagram, error) {
	tree, err := csdf.Parse(file, source)
	if err != nil {
		return nil, fmt.Errorf("coreio.Read: %w", err)
	}
	d, err := Lower(file, tree, NoLift)
	if err != nil {
		return nil, fmt.Errorf("coreio.Read: %w", err)
	}
	return d, nil
}

// Lower is the diagram tree says, what the tools evaluate, for a diagram a
// tool wrote: the plain diagram csdf.Plain reads of it, its clauses turned
// into formulas by clause.FormulaOf, so they may hold ∃ binding any name,
// each clause's markers read by lift (docs/NO_BUILTIN_SYNTAX.md) before the
// names it reads are checked, so that a marker binding a name binds it. A
// tree holding promotion directives is refused (csdf.PromotionHintError): a
// core.Diagram has no place for them.
//
// A diagram recording the post mode next-state-func is refused: a tool
// reading through Lower reads every post as a predicate: Lower is
// LowerAccepting of core.PredicatePostModes.
//
// file is the file tree was read from, as given, "-" for standard input.
func Lower(file string, tree *cst.SyntaxTree, lift Lift) (*core.Diagram, error) {
	d, err := lowerTree(file, tree, clause.FormulaOf, lift, core.PredicatePostModes, nil)
	if err != nil {
		return nil, fmt.Errorf("coreio.Lower: %w", err)
	}
	return d, nil
}

// LowerResolving is LowerAccepting, the post mode of a diagram recording
// none given by an option, nil for none (core.ResolvePostMode).
func LowerResolving(file string, tree *cst.SyntaxTree, lift Lift, accept core.PostModes, given *core.PostMode) (*core.Diagram, error) {
	d, err := lowerTree(file, tree, clause.FormulaOf, lift, accept, given)
	if err != nil {
		return nil, fmt.Errorf("coreio.LowerResolving: %w", err)
	}
	return d, nil
}

// LowerAccepting is Lower for a reader declaring the post modes it accepts:
// a diagram recording another is refused, and the diagram's PostMode says
// how its posts read.
func LowerAccepting(file string, tree *cst.SyntaxTree, lift Lift, accept core.PostModes) (*core.Diagram, error) {
	d, err := lowerTree(file, tree, clause.FormulaOf, lift, accept, nil)
	if err != nil {
		return nil, fmt.Errorf("coreio.LowerAccepting: %w", err)
	}
	return d, nil
}

// Lift is core.Lift, by which a reader reads a clause's markers.
type Lift = core.Lift

// NoLift reads no marker: every atom stays as it is written.
var NoLift = core.LiftReading(func(f clause.And, _ core.Role, _ *core.Language) (clause.And, error) { return f, nil })

// LowerAuthored is Lower for a diagram an author wrote: its clauses are
// turned into formulas by clause.AuthoredFormulaOf, and each ∃ binds a name
// apart from those of the diagram (core.Diagram.BindersApart).
func LowerAuthored(file string, tree *cst.SyntaxTree) (*core.Diagram, error) {
	d, err := LowerAuthoredResolving(file, tree, NoLift, core.PredicatePostModes, nil)
	if err != nil {
		return nil, fmt.Errorf("coreio.LowerAuthored: %w", err)
	}
	return d, nil
}

// LowerAuthoredResolving is LowerAuthored with each clause's markers read
// by lift, for a reader accepting the post modes accept, the post mode of
// a diagram recording none given by an option, nil for none
// (core.ResolvePostMode), as LowerResolving is Lower's.
func LowerAuthoredResolving(file string, tree *cst.SyntaxTree, lift Lift, accept core.PostModes, given *core.PostMode) (*core.Diagram, error) {
	d, err := lowerTree(file, tree, clause.AuthoredFormulaOf, lift, accept, given)
	if err != nil {
		return nil, fmt.Errorf("coreio.LowerAuthoredResolving: %w", err)
	}
	if err := d.BindersApart(); err != nil {
		return nil, fmt.Errorf("coreio.LowerAuthoredResolving: %w", err)
	}
	return d, nil
}

// refusal says why a reader accepting accept refuses a post mode.
func refusal(accept core.PostModes) string {
	if !accept.Accepts(core.PostModeNextStateFunc) {
		return "this tool reads every post as a predicate"
	}
	return "this tool reads every post as a next-state function"
}

// formulaOf turns the syntax tree of a clause of a role into its formula.
type formulaOf func(clause.Syntax, core.Role) (clause.And, error)

// lifted is the formulaOf turning a clause into a formula by formula, its
// markers read by lift in a diagram recording the language recorded.
func lifted(formula func(clause.Syntax) (clause.And, error), lift Lift, recorded *core.Language) formulaOf {
	return func(s clause.Syntax, role core.Role) (clause.And, error) {
		f, err := formula(s)
		if err != nil {
			return clause.And{}, err
		}
		l, err := lift(f, role, recorded)
		return l.Clause, err
	}
}

// lowerTree is the diagram tree, read from file, says, each clause turned
// into a formula by of, its markers read by lift; a diagram recording a
// post mode not in accept is refused; given is the post mode an option gives, nil for
// none (core.ResolvePostMode).
func lowerTree(file string, tree *cst.SyntaxTree, of func(clause.Syntax) (clause.And, error), lift Lift, accept core.PostModes, given *core.PostMode) (*core.Diagram, error) {
	src, err := csdf.Plain(tree)
	if err != nil {
		return nil, err
	}
	mode, err := core.ResolvePostMode(src.PostMode, given)
	if err != nil {
		return nil, err
	}
	if !accept.Accepts(mode) {
		if src.PostMode == "" {
			return nil, fmt.Errorf("the diagram records no CSDF-POST-MODE, so it is in the post mode %s, which this tool does not read yet: %s; a diagram in predicate posts says so by %q, which csdflint -rewrite writes", mode, refusal(accept), cst.PostModeLine("", core.PostModePredicate.String()))
		}
		return nil, csdf.NewParseError(src.PostModeLine, 1, fmt.Errorf("the CSDF-POST-MODE %s at line %d is not supported yet: %s", mode, src.PostModeLine, refusal(accept)))
	}
	var language *core.Language
	if src.Language != nil {
		language = &core.Language{Name: src.Language.Name, Version: src.Language.Version}
	}
	formula := lifted(of, lift, language)
	if src.PostMode == "" {
		formula = refusingInputs(formula)
	}
	initPost, err := formulaAt(src.StartEdge.Post, src.StartEdge.Line, core.RolePost, formula)
	if err != nil {
		return nil, err
	}
	d := &core.Diagram{
		Name:      src.Name,
		Vars:      map[string][]string{},
		Init:      string(src.StartEdge.Dst),
		InitPost:  initPost,
		InitDrawn: core.DrawnAt(file, src.StartEdge.Line),
		Language:  language,

		PostMode: mode,
	}
	for _, s := range csdf.SortedStates(src.States) {
		d.States = append(d.States, string(s.ID))
		if s.State.Name != string(s.ID) {
			if d.Labels == nil {
				d.Labels = map[string]string{}
			}
			d.Labels[string(s.ID)] = s.State.Name
		}
		for _, v := range s.State.Vars {
			d.Vars[string(s.ID)] = append(d.Vars[string(s.ID)], string(v.Name))
			if v.Type == "" {
				continue
			}
			t, err := types.Parse(v.Type)
			if err != nil {
				return nil, fmt.Errorf("line %d: the variable %s of %s: %w", s.State.Line, v.Name, s.ID, err)
			}
			if d.Types == nil {
				d.Types = map[string]types.Type{}
			}
			if err := core.DeclareType(d.Types, string(v.Name), t); err != nil {
				return nil, fmt.Errorf("line %d: %w", s.State.Line, err)
			}
		}
	}
	for _, c := range src.Channels {
		if _, ok := d.Channels[c.Name]; ok {
			return nil, fmt.Errorf("line %d: the channel %s is declared twice", c.Line, c.Name)
		}
		if d.Channels == nil {
			d.Channels = map[string][]types.Type{}
		}
		d.Channels[c.Name] = c.Fields
	}
	for _, e := range src.Edges {
		edge, err := edgeOf(file, e, formula)
		if err != nil {
			return nil, err
		}
		for _, f := range edge.Event.Received() {
			if core.ReceivesOver(f, d.Vars[edge.Src], d.Vars[edge.Dst]) {
				return nil, fmt.Errorf("line %d: the edge %s -> %s receives %s, which names a state variable of %s or %s, over which it would bind", e.Line, edge.Src, edge.Dst, f, edge.Src, edge.Dst)
			}
		}
		edge.Guard = withInputs(edge, d.Vars[edge.Src], src.Inputs)
		d.Edges = append(d.Edges, edge)
	}
	for _, a := range src.Assumptions {
		d.Assumes = append(d.Assumes, core.Assumption{ID: a.ID, Text: string(a.Text)})
	}
	for _, e := range src.EndEdges {
		d.Ends = append(d.Ends, core.End{Src: string(e.Src), Drawn: core.DrawnAt(file, e.Line)})
	}
	d.Observes = observationOf(src.Observes)
	if d.Families, err = familiesOf(src.Families, d.Types); err != nil {
		return nil, err
	}
	if mode == core.PostModeNextStateFunc {
		if err := Elaborate(d, hintedOf(src)); err != nil {
			return nil, err
		}
	} else if err := hintedOf(src).InPredicates(); err != nil {
		return nil, err
	}
	if err := d.WellFormed(); err != nil {
		return nil, err
	}
	if err := core.TypesDeclared(d); err != nil {
		return nil, err
	}
	return d, nil
}

// hintedOf are the hint lines bound to the edges of src, in the order
// lowerTree lowers them.
func hintedOf(src *csdf.Diagram) Hinted {
	h := Hinted{Init: src.StartEdge.Hints}
	for _, e := range src.Edges {
		h.Edges = append(h.Edges, e.Hints)
	}
	return h
}

// formulaAt is the formula of c, the clause written on line as the which of
// that line, true when c is not written. A refusal is tagged with the line.
func formulaAt(c *cst.ClauseSyntax, line int, which core.Role, formula formulaOf) (clause.And, error) {
	if c == nil {
		return clause.And{}, nil
	}
	f, err := formula(c.Syntax, which)
	if err != nil {
		return clause.And{}, csdf.NewParseError(line, 0, fmt.Errorf("line %d, the %s: %q: %w", line, which, c.Text, err))
	}
	return f, nil
}

// refusingInputs is formula refusing an @inputs (noInputs).
func refusingInputs(formula formulaOf) formulaOf {
	return func(s clause.Syntax, role core.Role) (clause.And, error) {
		f, err := formula(s, role)
		if err != nil {
			return clause.And{}, err
		}
		return f, noInputs(f)
	}
}

// noInputs refuses an @inputs in f, a clause of a CSDF recording no post
// mode, which an author wrote: the tools write it from a CSDF-INPUTS line,
// and record the post mode in the CSDF they write
// (docs/NEXT_STATE_FUNCTIONS.md).
func noInputs(f clause.And) error {
	for _, c := range clause.InputFunctions(f) {
		return fmt.Errorf("@inputs is written by the tools, from a CSDF-INPUTS line; declare the input function of %s by \"' CSDF-INPUTS <channel> = %s; <position>, …\"", c.Function, c.Function)
	}
	return nil
}

// withInputs is the guard of e conjoined with the input function the line
// in declares of e's channel, if any, given vars, the state variables of
// e's source in declaration order (docs/NEXT_STATE_FUNCTIONS.md, A
// channel's input function).
func withInputs(e core.Edge, vars []string, ins map[string]csdf.Inputs) clause.And {
	if in, ok := ins[e.Event.Channel]; ok {
		args := make([]clause.Term, 0, len(vars)+len(in.Positions))
		for _, v := range vars {
			args = append(args, clause.Free{Name: v})
		}
		for _, p := range in.Positions {
			args = append(args, clause.Free{Name: e.Event.Fields[p-1].Name})
		}
		b := clause.Builtin{Op: clause.OpInputs, Function: in.Function, Inputs: len(vars), Args: args}
		return clause.And{Conjuncts: append(slices.Clone(e.Guard.Conjuncts), b)}
	}
	return e.Guard
}

// edgeOf lowers e, read from file, each clause turned into a formula by
// formula.
func edgeOf(file string, e csdf.Edge, formula formulaOf) (core.Edge, error) {
	guard, err := formulaAt(e.Guard, e.Line, core.RoleGuard, formula)
	if err != nil {
		return core.Edge{}, err
	}
	post, err := formulaAt(e.Post, e.Line, core.RolePost, formula)
	if err != nil {
		return core.Edge{}, err
	}
	return core.Edge{
		Src:   string(e.Src),
		Dst:   string(e.Dst),
		Event: eventOf(e.Event),
		Guard: guard,
		Post:  post,
		Drawn: core.DrawnAt(file, e.Line),
	}, nil
}

func eventOf(e csdf.Event) core.Event {
	out := core.Event{Channel: e.Channel()}
	for _, f := range e.Fields() {
		out.Fields = append(out.Fields, core.Field{Send: f.Dir == csdf.Sent, Name: f.Name})
	}
	return out
}

// observationOf is the observation the CSDF-OBSERVE lines os declare, nil
// when there is none.
func observationOf(os []csdf.Observe) *core.Observation {
	if len(os) == 0 {
		return nil
	}
	out := &core.Observation{}
	for _, o := range os {
		d := core.Observable{Name: o.Name}
		if o.IsView() {
			d.States = []string{}
			for _, s := range o.States {
				d.States = append(d.States, string(s))
			}
		}
		out.Observables = append(out.Observables, d)
	}
	return out
}

// familiesOf are the families the <<family>> blocks fs write, in the order
// their maps first come, each map declared of the type its titles give
// by declared: a family has its blocks, by state, and the local diagram
// one of them writes.
func familiesOf(fs []csdf.Family, declared map[string]types.Type) ([]core.FamilyStates, error) {
	var out []core.FamilyStates
	for _, f := range fs {
		t, ok := pumlline.ParsePromoteTitle(f.Title)
		if !ok {
			return nil, fmt.Errorf("line %d: expected a <<family>> title of the form \"<map> : (<ID> : <Key>) ⇸ <Type>\", got %q", f.Line, f.Title)
		}
		key, err := types.Parse(t.Key)
		if err != nil {
			return nil, fmt.Errorf("line %d: the <<family>> block %s: the type of the IDs: %w", f.Line, f.Alias, err)
		}
		val, err := types.Parse(t.Val)
		if err != nil {
			return nil, fmt.Errorf("line %d: the <<family>> block %s: the type of an instance: %w", f.Line, f.Alias, err)
		}
		if m := types.MapOf(key, val); !declared[t.Map].Equal(m) {
			return nil, fmt.Errorf("line %d: the <<family>> block %s is of the map %s of the type %s, which no state declares", f.Line, f.Alias, t.Map, m)
		}
		i := slices.IndexFunc(out, func(x core.FamilyStates) bool { return x.Map == t.Map })
		if i < 0 {
			out = append(out, core.FamilyStates{Map: t.Map, Key: t.ID, KeyType: key, Blocks: map[string]string{}})
			i = len(out) - 1
		} else if out[i].Key != t.ID {
			return nil, fmt.Errorf("line %d: the blocks of %s write its ID as %s and as %s", f.Line, t.Map, out[i].Key, t.ID)
		}
		if _, ok := out[i].Blocks[string(f.State)]; ok {
			return nil, fmt.Errorf("line %d: a second <<family>> block of %s in %s", f.Line, t.Map, f.State)
		}
		out[i].Blocks[string(f.State)] = f.Alias
		if f.Local == nil {
			continue
		}
		if out[i].States != nil {
			return nil, fmt.Errorf("line %d: a second <<family>> block of %s with a body; one block writes its local diagram", f.Line, t.Map)
		}
		if err := readLocal(&out[i], f.Local); err != nil {
			return nil, fmt.Errorf("line %d: the <<family>> block %s: %w", f.Line, f.Alias, err)
		}
	}
	for _, f := range out {
		if f.States == nil {
			return nil, fmt.Errorf("no <<family>> block of %s writes its local diagram", f.Map)
		}
	}
	return out, nil
}

// readLocal reads into f the local diagram a <<family>> block writes: its
// states in order, their labels, variables and types, the state its start
// edge enters, which is absence, and its observation.
func readLocal(f *core.FamilyStates, local *csdf.Diagram) error {
	if local.StartEdge.Dst == "" {
		return fmt.Errorf("no start edge enters the state that is absence")
	}
	f.Init, f.Vars, f.Observes = string(local.StartEdge.Dst), map[string][]string{}, observationOf(local.Observes)
	for _, s := range csdf.SortedStates(local.States) {
		id := string(s.ID)
		f.States = append(f.States, id)
		if s.State.Name != id {
			if f.Labels == nil {
				f.Labels = map[string]string{}
			}
			f.Labels[id] = s.State.Name
		}
		for _, v := range s.State.Vars {
			f.Vars[id] = append(f.Vars[id], string(v.Name))
			t, err := types.Parse(v.Type)
			if err != nil {
				return fmt.Errorf("the variable %s of %s: %w", v.Name, id, err)
			}
			if f.Types == nil {
				f.Types = map[string]types.Type{}
			}
			if err := core.DeclareType(f.Types, string(v.Name), t); err != nil {
				return err
			}
		}
	}
	if !slices.Contains(f.States, f.Init) {
		return fmt.Errorf("the start edge enters %s, no local state", f.Init)
	}
	return nil
}
