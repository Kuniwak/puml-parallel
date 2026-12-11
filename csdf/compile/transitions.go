package compile

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/builtins"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/inprocess"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/goboundaries"
)

// ShapeError is a part of a diagram of a shape the transitions written
// as code do not take yet (docs/COMPILED_MODEL.md, Implementation order,
// step 1.5 of #515): emit refuses the diagram rather than interpret it.
// Where names the part, "the start edge", "the edge N" or "the diagram",
// Drawn the positions it was drawn at, none when it has none, and Shape
// what of it is of no shape written yet; Awaits is the step the shape is
// written by, "" when none.
type ShapeError struct {
	Where  string
	Drawn  []core.Position
	Shape  string
	Awaits string
}

func (e *ShapeError) Error() string {
	msg := fmt.Sprintf("%s: %s is of a shape the transitions written as code do not take yet", place{e.Where, e.Drawn}, e.Shape)
	if e.Awaits != "" {
		msg += "; it is written by " + e.Awaits
	}
	return msg
}

// place is where a part of a diagram is: "the start edge", "the edge N",
// and the positions it was drawn at, none when it has none.
type place struct {
	where string
	drawn []core.Position
}

// String is p as an error names it: its where, and the positions it was
// drawn at as a report notes them (core.DrawnNote).
func (p place) String() string { return p.where + core.DrawnNote(p.drawn) }

// refuse is the ShapeError of the shape at p, written by awaits, "" for
// none.
func (p place) refuse(shape, awaits string) error {
	return &ShapeError{Where: p.where, Drawn: p.drawn, Shape: shape, Awaits: awaits}
}

// errorf is an error of a diagram at p, not of its shape.
func (p place) errorf(format string, args ...any) error {
	return fmt.Errorf("%s: %s", p, fmt.Sprintf(format, args...))
}

// awaitsApply is the step the shapes of next-state functions are written
// by (docs/COMPILED_MODEL.md, The IR read): the IR of #531 gives them, but
// neither the walk nor the code written evaluates apply until S4 of #512.
const awaitsApply = "S4 of #512 (evaluating apply)"

// transitionsCode is what the transitions of a diagram are written as:
// the source of the generated model's file of the diagram, and whether it
// calls the definitions and the builtins, names an independence and
// writes a truth structure of a guard.
type transitionsCode struct {
	source         []byte
	usesDefs       bool
	usesBuiltins   bool
	usesCore       bool
	usesGuardTrees bool
}

// stepScope is what a term of a step reads: each name before the step by
// its Go expression, and each variable of the target after it.
type stepScope struct {
	before map[string]string
	after  map[string]string
}

// transitionsWriter writes the transitions of a diagram as Go: atoms the
// guards and posts of the atoms written in the definitions by their keys
// (GeneratedAtoms), and environment the functions of the environment.
type transitionsWriter struct {
	d            *core.Diagram
	atoms        GeneratedAtoms
	environment  []string
	b            strings.Builder
	usesDefs     bool
	usesBuiltins bool
	usesCore     bool
	usesTrees    bool
	named        int // the reads so far, which name them
}

// writeTransitions is the diagram d written as code (emitted.Diagram),
// its labels as the walk gives them of checks, the atoms of the
// definitions called by the names atoms gives them, those of the
// functions of environment asked of the environment. A part of a shape
// not written yet is refused by a ShapeError.
func writeTransitions(d *core.Diagram, checks protocol.Checks, atoms GeneratedAtoms, environment []string) (transitionsCode, error) {
	if err := checkDiagramShape(d); err != nil {
		return transitionsCode{}, err
	}
	w := &transitionsWriter{d: d, atoms: atoms, environment: environment}
	var steps strings.Builder
	initChosen, err := w.step(&steps, "initial", place{where: "the start edge", drawn: d.InitDrawn}, nil, nil, core.Edge{Dst: d.Init, Post: d.InitPost})
	if err != nil {
		return transitionsCode{}, err
	}
	type written struct {
		fields           []model.Field
		received, chosen []model.Typed
		given            string
		trees            string
	}
	var edges []written
	received := map[[2]string][]model.Typed{}
	for i, e := range d.Edges {
		at := place{where: fmt.Sprintf("the edge %d", i), drawn: e.Drawn}
		fields, recv, err := w.fields(at, e)
		if err != nil {
			return transitionsCode{}, err
		}
		key := [2]string{e.Src, e.Event.Channel}
		if prev, ok := received[key]; ok && !slices.Equal(prev, recv) {
			return transitionsCode{}, at.refuse(fmt.Sprintf("an edge of the channel %s out of %s receiving other fields than another", e.Event.Channel, e.Src), "")
		}
		received[key] = recv
		chosen, err := w.step(&steps, fmt.Sprintf("edge%d", i), at, w.d.Vars[e.Src], fields, e)
		if err != nil {
			return transitionsCode{}, err
		}
		trees, err := w.guard(&steps, fmt.Sprintf("guard%d", i), at, w.d.Vars[e.Src], fields, e)
		if err != nil {
			return transitionsCode{}, err
		}
		given, err := w.given(&steps, fmt.Sprintf("edge%d", i), at, w.d.Vars[e.Src], fields, e)
		if err != nil {
			return transitionsCode{}, err
		}
		edges = append(edges, written{fields, recv, chosen, given, trees})
	}
	walked, err := explore.LoadDiagram(d)
	if err != nil {
		return transitionsCode{}, err
	}
	independent, err := d.Independent()
	if err != nil {
		return transitionsCode{}, err
	}
	symmetry, err := d.Symmetry()
	if err != nil {
		return transitionsCode{}, err
	}
	removed, err := d.Removed()
	if err != nil {
		return transitionsCode{}, err
	}
	labels := explore.Edges(walked, checks)
	var literals strings.Builder
	for i, e := range d.Edges {
		given := ""
		if edges[i].given != "" {
			given = "Given: " + edges[i].given + ", "
		}
		fmt.Fprintf(&literals, "\t\t\t{Src: %q, Dst: %q, Channel: %q, Described: %q, Fields: %s, Received: %s, Chosen: %s, %sStep: edge%d, Guard: guard%d, Trees: %s,\n\t\t\t\tLabel: %s},\n",
			e.Src, e.Dst, e.Event.Channel, e.Described(), model.GoFields(edges[i].fields), model.GoTyped(edges[i].received), model.GoTyped(edges[i].chosen), given, i, i, edges[i].trees, model.GoEdge(labels[i]))
	}
	var ends []string
	for _, e := range d.Ends {
		ends = append(ends, e.Src)
	}
	vars, err := w.goVars()
	if err != nil {
		return transitionsCode{}, err
	}
	w.b.WriteString("func diagram() emitted.Diagram {\n\treturn emitted.Diagram{\n")
	fmt.Fprintf(&w.b, "\t\tStates: %s,\n\t\tVars: %s,\n\t\tChannels: %s,\n\t\tInit: %q,\n\t\tInitChosen: %s,\n\t\tInitial: initial,\n",
		model.GoNames(d.States), vars, w.goChannels(), d.Init, model.GoTyped(initChosen))
	fmt.Fprintf(&w.b, "\t\tEdges: []emitted.Edge{\n%s\t\t},\n\t\tEnds: %s,\n\t\tRemoved: %s,\n", literals.String(), model.GoNames(ends), model.GoRemoved(removed))
	if len(d.Families) > 0 {
		fmt.Fprintf(&w.b, "\t\tSeen: %s,\n", model.GoSeen(walked.Seen()))
		fmt.Fprintf(&w.b, "\t\tObserved: %s,\n", goObserved(walked.Observed()))
		w.usesBuiltins = true
	}
	if independent != nil {
		fmt.Fprintf(&w.b, "\t\tIndependent: %s,\n", model.GoIndependence(independent))
		w.usesCore = true
	}
	if symmetry != nil {
		fmt.Fprintf(&w.b, "\t\tSymmetry: %s,\n", model.GoSymmetry(*symmetry))
		w.usesCore = true
	}
	w.b.WriteString("\t}\n}\n")
	w.b.WriteString(steps.String())
	return transitionsCode{source: []byte(w.b.String()), usesDefs: w.usesDefs, usesBuiltins: w.usesBuiltins, usesCore: w.usesCore, usesGuardTrees: w.usesTrees}, nil
}

// checkDiagramShape refuses a diagram of a shape not written yet as a
// whole: posts read as next-state functions.
func checkDiagramShape(d *core.Diagram) error {
	at := place{where: "the diagram"}
	if d.PostMode == core.PostModeNextStateFunc {
		return at.refuse("a post read as a next-state function (CSDF-POST-MODE next-state-func)", awaitsApply)
	}
	return nil
}

// fields are the fields of e's event, at at, and those it receives with
// their types; a field it sends naming no variable of its source is
// refused.
func (w *transitionsWriter) fields(at place, e core.Edge) ([]model.Field, []model.Typed, error) {
	types := w.d.Channels[e.Event.Channel]
	var fields []model.Field
	var received []model.Typed
	for i, f := range e.Event.Fields {
		fields = append(fields, model.Field{Name: f.Name, Send: f.Send})
		if f.Send {
			if !slices.Contains(w.d.Vars[e.Src], f.Name) {
				return nil, nil, at.refuse(fmt.Sprintf("the sent field %s, which names no variable of %s", f.Name, e.Src), "")
			}
			continue
		}
		if i >= len(types) {
			return nil, nil, at.errorf("it receives %s, of no type of the channel %s", f.Name, e.Event.Channel)
		}
		received = append(received, model.Typed{Name: f.Name, Type: types[i].String()})
	}
	return fields, received, nil
}

// typed are the variables names with their types; a variable of no type
// is refused at at.
func (w *transitionsWriter) typed(at place, names []string) ([]model.Typed, error) {
	var out []model.Typed
	for _, n := range names {
		t, ok := w.d.Types[n]
		if !ok {
			return nil, at.errorf("the variable %s has no type", n)
		}
		out = append(out, model.Typed{Name: n, Type: t.String()})
	}
	return out, nil
}

// assignment is what a conjunct of a post gives the variables after the
// step: call, the Go expression of the tuples of their values, of an atom
// of the definitions, and per value of a tuple, in order, the place in the
// target of its variable, targets, each once, as clause.Wire names each
// term once; or, of an equality, value, the Go expression of the one value
// of the one variable at its place, at. A tuple's value of a variable
// another conjunct gave before is joined on: the tuple is kept only when
// they agree, as the walk joins its options (csdf/bmc/explore). A tuple of
// other than one value for each target the atom's call refuses, by the
// spec.ValueError of inprocess.Allowed.
type assignment struct {
	call    string
	targets []int
	value   string
	at      int
	pre     []read
}

// lines is Go source written a line at a time, each at its depth.
type lines struct {
	b     *strings.Builder
	depth int
}

func (l *lines) line(format string, args ...any) {
	l.b.WriteString(strings.Repeat("\t", l.depth))
	fmt.Fprintf(l.b, format, args...)
	l.b.WriteString("\n")
}

// test writes c as a test: fail when it does not hold, after returning an
// error of its call.
func (l *lines) test(c condition, fail string) {
	l.reads(c.pre, fail)
	if !c.errs {
		l.line("if !(%s) {", c.expr)
		l.line("\t%s", fail)
		l.line("}")
		return
	}
	l.line("if ok, err := %s; err != nil {", c.expr)
	l.line("\treturn nil, err")
	l.line("} else if !ok {")
	l.line("\t%s", fail)
	l.line("}")
}

// reads writes each of pre read into its name: fail when it is missing,
// after returning an error of its call.
func (l *lines) reads(pre []read, fail string) {
	for _, r := range pre {
		l.line("%s, ok, err := %s", r.name, r.call)
		l.line("if err != nil {")
		l.line("\treturn nil, err")
		l.line("}")
		l.line("if !ok {")
		l.line("\t%s", fail)
		l.line("}")
	}
}

// step writes the Step of e, at at, as the Go function name, its source
// holding vars and its event fields, and gives the variables of e's
// target its post leaves open, with their types: the guard's conjuncts
// in order, then a loop over the tuples of each post's atom giving
// variables none gave before, in order, and over the tuples chosen, each
// other conjunct of the post a test of the values after.
func (w *transitionsWriter) step(b *strings.Builder, name string, at place, vars []string, fields []model.Field, e core.Edge) ([]model.Typed, error) {
	dst := w.d.Vars[e.Dst]
	sc := scopeOf(vars, fields, dst)
	guard, err := w.guardConditions(sc, at, e)
	if err != nil {
		return nil, err
	}
	given := map[int]string{}
	frames, slots, rest, err := w.frames(clause.Flat(e.Post), sc, dst, at)
	if err != nil {
		return nil, err
	}
	for i, f := range frames {
		given[f.at] = fmt.Sprintf("frame%d", i)
	}
	var pre []read
	var assignments []assignment
	var joins []map[string]string
	var filters []condition
	for _, c := range rest {
		a, ok, err := w.assignment(c, sc, dst, slots, given, at)
		if err != nil {
			return nil, err
		}
		if ok {
			pre = append(pre, a.pre...)
			if a.call == "" {
				given[a.at] = a.value
			}
			agree := map[string]string{}
			for j, k := range a.targets {
				v := fmt.Sprintf("tuple%d[%d]", len(assignments), j)
				if g, done := given[k]; done {
					agree[v] = g
					continue
				}
				given[k] = v
			}
			assignments = append(assignments, a)
			joins = append(joins, agree)
			continue
		}
		cond, err := w.condition(c, sc, true, at)
		if err != nil {
			return nil, err
		}
		filters = append(filters, cond)
	}
	var chosen []model.Typed
	after := make([]string, len(dst))
	for k, v := range dst {
		if g, ok := given[k]; ok {
			after[k] = g
			continue
		}
		after[k] = fmt.Sprintf("choice[%d]", len(chosen))
		typed, err := w.typed(at, []string{v})
		if err != nil {
			return nil, err
		}
		chosen = append(chosen, typed...)
	}
	for i, sl := range slots {
		id := len(dst) + i
		if _, ok := given[id]; ok {
			continue
		}
		given[id] = fmt.Sprintf("choice[%d]", len(chosen))
		chosen = append(chosen, model.Typed{Name: fmt.Sprintf("%s[…].%s", sl.x, sl.name), Type: sl.typ})
	}
	var early, late []int
	for i, f := range frames {
		for j, r := range f.records {
			if r == nil {
				continue
			}
			var es []string
			for _, id := range r.slots {
				es = append(es, fmt.Sprintf("value.Entry{Key: value.String(%q), Val: %s}", slots[id-len(dst)].name, given[id]))
			}
			f.entries[j] = fmt.Sprintf("value.Rec(%q, value.Map(%s))", r.state, strings.Join(es, ", "))
		}
		if f.holdsFields() {
			late = append(late, i)
		} else {
			early = append(early, i)
		}
	}
	l := &lines{b: b}
	b.WriteString("\n")
	l.line("func %s(c emitted.Calls, vars, fields []*value.Value, chosen [][]*value.Value) ([][]*value.Value, error) {", name)
	l.depth++
	for _, cond := range guard {
		l.line("c.Conjunct()")
		l.test(cond, "return nil, nil")
	}
	l.line("c.Held()")
	l.reads(pre, "return nil, nil")
	for _, i := range early {
		w.frame(l, i, frames[i])
	}
	l.line("var out [][]*value.Value")
	loops := 0
	for i, a := range assignments {
		if a.call == "" {
			continue
		}
		l.line("tuples%d, err := %s", i, a.call)
		l.line("if err != nil {")
		l.line("\treturn nil, err")
		l.line("}")
	}
	for i, a := range assignments {
		if a.call == "" {
			continue
		}
		l.line("for _, tuple%d := range tuples%d {", i, i)
		l.depth++
		loops++
		for _, v := range slices.Sorted(maps.Keys(joins[i])) {
			l.line("if !value.Equal(%s, %s) {", v, joins[i][v])
			l.line("\tcontinue")
			l.line("}")
		}
	}
	if len(chosen) > 0 {
		l.line("for _, choice := range chosen {")
	} else {
		l.line("for range chosen {")
	}
	l.depth++
	for _, i := range late {
		w.frame(l, i, frames[i])
	}
	l.line("after := []*value.Value{%s}", strings.Join(after, ", "))
	l.line("c.Checked()")
	for _, cond := range filters {
		l.test(cond, "continue")
	}
	l.line("out = append(out, after)")
	for range loops + 1 {
		l.depth--
		l.line("}")
	}
	l.line("return out, nil")
	l.depth--
	l.line("}")
	return chosen, nil
}

// frame writes the frame i, f, as frameI (builtins.Frame).
func (w *transitionsWriter) frame(l *lines, i int, f frame) {
	w.usesBuiltins = true
	l.line("frame%d, err := builtins.Frame(%s, %s, %s)", i, f.base, goValues(f.keys), goValues(f.entries))
	l.line("if err != nil {")
	l.line("\treturn nil, err")
	l.line("}")
}

// scopeOf is the scope of a step from a source holding vars, of an event
// of fields, to a target holding dst.
func scopeOf(vars []string, fields []model.Field, dst []string) stepScope {
	sc := stepScope{before: map[string]string{}, after: map[string]string{}}
	for i, v := range vars {
		sc.before[v] = fmt.Sprintf("vars[%d]", i)
	}
	for j, f := range fields {
		sc.before[f.Name] = fmt.Sprintf("fields[%d]", j)
	}
	for k, v := range dst {
		sc.after[v] = fmt.Sprintf("after[%d]", k)
	}
	return sc
}

// given writes the valuations of each input function of e's guard, at
// at, its source holding vars and its event fields, as the Go function
// name followed by its place, and is the Go literal of the emitted.Given
// of each, in order, giving the places among the received fields of
// those it gives; "" of none.
func (w *transitionsWriter) given(b *strings.Builder, name string, at place, vars []string, fields []model.Field, e core.Edge) (string, error) {
	inputs := clause.InputFunctions(e.Guard)
	if len(inputs) == 0 {
		return "", nil
	}
	sc := scopeOf(vars, fields, nil)
	var received []string
	for _, f := range fields {
		if !f.Send {
			received = append(received, f.Name)
		}
	}
	var given []string
	for _, in := range inputs {
		_, outs, err := in.InputsAndFields()
		if err != nil {
			return "", at.errorf("%v", err)
		}
		for _, t := range outs {
			if f, ok := t.(clause.Free); ok {
				given = append(given, f.Name)
			}
		}
	}
	var parts []string
	for k, in := range inputs {
		ins, outs, err := in.InputsAndFields()
		if err != nil {
			return "", at.errorf("%v", err)
		}
		var places []string
		for _, t := range outs {
			f, ok := t.(clause.Free)
			j := slices.Index(received, f.Name)
			if !ok || f.Primed || j < 0 {
				return "", at.errorf("the input function %s gives a term other than a field the event receives", in.Function)
			}
			places = append(places, strconv.Itoa(j))
		}
		var pre []read
		terms, err := w.terms(ins, sc, &pre, at)
		if err != nil {
			return "", err
		}
		var before []condition
		if len(pre) > 0 {
			if before, err = w.asked(e.Guard, given, sc, at); err != nil {
				return "", err
			}
		}
		fn, err := w.inputFunction(in.Function)
		if err != nil {
			return "", err
		}
		valuations := fmt.Sprintf("%sInputs%d", name, k)
		l := &lines{b: b}
		b.WriteString("\n")
		l.line("func %s(c emitted.Calls, vars, fields []*value.Value) ([][]*value.Value, error) {", valuations)
		l.depth++
		for _, cond := range before {
			l.test(cond, "return nil, nil")
		}
		l.reads(pre, "return nil, emitted.ErrMissing")
		l.line("return c.Valuations(%s, %s)", fn, goValues(terms))
		l.depth--
		l.line("}")
		parts = append(parts, fmt.Sprintf("{Fields: []int{%s}, Valuations: %s}", strings.Join(places, ", "), valuations))
	}
	return "[]emitted.Given{" + strings.Join(parts, ", ") + "}", nil
}

// asked are the conjuncts of guard an input function reading what may be
// missing is asked after: each but @inputs reading none of the fields
// given, those input functions give. A missing read in the inputs of an
// input function violates its precondition, the result unspecified; the
// walk asks in an order of its own.
func (w *transitionsWriter) asked(guard clause.And, given []string, sc stepScope, at place) ([]condition, error) {
	var out []condition
	for _, c := range clause.Flat(guard) {
		if b, ok := c.(clause.Builtin); ok && b.Op == clause.OpInputs {
			continue
		}
		if slices.ContainsFunc(clause.FreeVars(c), func(f clause.Free) bool { return !f.Primed && slices.Contains(given, f.Name) }) {
			continue
		}
		cond, err := w.condition(c, sc, false, at)
		if err != nil {
			return nil, err
		}
		out = append(out, cond)
	}
	return out, nil
}

// inputFunction is the qualified name of the function of the definitions
// of the input function fn, which the definitions are then imported for.
func (w *transitionsWriter) inputFunction(fn string) (string, error) {
	name, ok := w.atoms.Inputs[fn]
	if !ok {
		return "", fmt.Errorf("compile: internal error: no function of the input function %s", fn)
	}
	w.usesDefs = true
	return "defs." + name, nil
}

// frame is a map of the target a post gives by @frame(m', base, keys...)
// (builtins.Frame): at, its place in the target, and the Go expressions of
// its base, of its keys and of the entry of each, an instance or nil for
// none.
type frame struct {
	at      int
	base    string
	keys    []string
	entries []string
	records []*record
}

// record is an instance a frame puts at a state holding variables: the
// state and, per variable in order, its slot, its place, after the
// variables of the target, among the values a step gives.
type record struct {
	state string
	slots []int
}

// slot is a field of an instance after the step a frame opens: the map
// x, the key as written, the field's name and its type.
type slot struct {
	x    string
	key  clause.Term
	name string
	typ  string
}

// holdsFields says whether f puts an instance at a state holding
// variables, whose values the step gives: it is joined once they are.
func (f frame) holdsFields() bool {
	return slices.ContainsFunc(f.records, func(r *record) bool { return r != nil })
}

// frames are the maps of the target, dst, the conjuncts cs give by
// @frame, each key it opens put at a state by @at or removed by @notin;
// the fields of the instances put at a state holding variables, which
// the step gives (slot); and the conjuncts left. A map of a family given
// otherwise, an atom's, is refused.
func (w *transitionsWriter) frames(cs []clause.Formula, sc stepScope, dst []string, at place) ([]frame, []slot, []clause.Formula, error) {
	type opened struct {
		x    string
		keys []clause.Term
		set  []bool
		fr   frame
	}
	var found []*opened
	var slots []slot
	var rest []clause.Formula
	byMap := map[string]*opened{}
	for _, c := range cs {
		b, ok := c.(clause.Builtin)
		if !ok || b.Op != clause.OpFrame {
			continue
		}
		x, isVar := b.Args[0].(clause.Free)
		k := slices.Index(dst, x.Name)
		if !isVar || !x.Primed || k < 0 || slices.ContainsFunc(b.Args[1:], readsPrimed) {
			continue
		}
		if _, dup := byMap[x.Name]; dup {
			return nil, nil, nil, at.refuse(fmt.Sprintf("two @frame of %s'", x.Name), "")
		}
		base, err := w.term(b.Args[1], sc, nil, at)
		if err != nil {
			return nil, nil, nil, err
		}
		keys, err := w.terms(b.Args[2:], sc, nil, at)
		if err != nil {
			return nil, nil, nil, err
		}
		o := &opened{x: x.Name, keys: b.Args[2:], set: make([]bool, len(keys)), fr: frame{at: k, base: base, keys: keys, entries: make([]string, len(keys)), records: make([]*record, len(keys))}}
		byMap[x.Name] = o
		found = append(found, o)
	}
	// A key of @at or @notin is matched to one @frame opens as written:
	// keys written differently are other keys, even of one value.
	keyOf := func(o *opened, t clause.Term) int {
		return slices.IndexFunc(o.keys, func(k clause.Term) bool { return reflect.DeepEqual(k, t) })
	}
	for _, c := range cs {
		b, ok := c.(clause.Builtin)
		if ok && b.Op == clause.OpFrame {
			if x, isVar := b.Args[0].(clause.Free); isVar && byMap[x.Name] != nil && x.Primed {
				continue
			}
		}
		if ok && b.Op == clause.OpAt {
			if ix, isIndex := b.Args[0].(clause.Index); isIndex {
				if x, isVar := ix.Map.(clause.Free); isVar && x.Primed && byMap[x.Name] != nil {
					o := byMap[x.Name]
					j := keyOf(o, ix.Key)
					if j < 0 || o.set[j] {
						return nil, nil, nil, at.refuse(fmt.Sprintf("an instance of %s' put at a state other than once at each key its @frame opens", x.Name), "")
					}
					if len(b.States) != 1 {
						return nil, nil, nil, at.refuse("an instance put at one of several states", "")
					}
					st := b.States[0]
					fam, err := w.instanceState(x.Name, st, at)
					if err != nil {
						return nil, nil, nil, err
					}
					o.set[j] = true
					o.fr.entries[j] = fmt.Sprintf("value.Rec(%q, value.Map())", st)
					if vars := fam.Vars[st]; len(vars) > 0 {
						r := &record{state: st}
						for _, v := range vars {
							t, ok := fam.Types[v]
							if !ok {
								return nil, nil, nil, at.errorf("the variable %s of an instance of %s has no type", v, x.Name)
							}
							r.slots = append(r.slots, len(dst)+len(slots))
							slots = append(slots, slot{x: x.Name, key: ix.Key, name: v, typ: t.String()})
						}
						o.fr.records[j] = r
					}
					continue
				}
			}
		}
		if ok && b.Op == clause.OpNotIn {
			if x, isVar := b.Args[1].(clause.Free); isVar && x.Primed && byMap[x.Name] != nil {
				o := byMap[x.Name]
				j := keyOf(o, b.Args[0])
				if j >= 0 && !o.set[j] {
					o.set[j] = true
					o.fr.entries[j] = "nil"
					continue
				}
			}
		}
		rest = append(rest, c)
	}
	var out []frame
	for _, o := range found {
		if slices.Contains(o.set, false) {
			return nil, nil, nil, at.refuse(fmt.Sprintf("an entry of %s' its @frame opens, neither put at a state by @at nor removed by @notin", o.x), "")
		}
		out = append(out, o.fr)
	}
	return out, slots, rest, nil
}

// InstanceStateError is a post, at Where drawn at Drawn, putting an
// instance of the map Map at State: NoFamily, Map is the map of no
// family; otherwise State is no state an instance of its family may be
// at, or its start state, which is absence.
type InstanceStateError struct {
	Where    string
	Drawn    []core.Position
	Map      string
	State    string
	NoFamily bool
}

func (e *InstanceStateError) Error() string {
	at := place{e.Where, e.Drawn}
	if e.NoFamily {
		return fmt.Sprintf("%s: the post puts %s'[…] at %s, but %s is the map of no family", at, e.Map, e.State, e.Map)
	}
	return fmt.Sprintf("%s: the post puts %s'[…] at %s, which is no state an instance of %s may be at", at, e.Map, e.State, e.Map)
}

// instanceState is the family of the map x an instance is put at st of,
// refusing a state st no instance of it is at and the start state, which
// is absence.
func (w *transitionsWriter) instanceState(x, st string, at place) (core.FamilyStates, error) {
	i := slices.IndexFunc(w.d.Families, func(f core.FamilyStates) bool { return f.Map == x })
	if i < 0 {
		return core.FamilyStates{}, &InstanceStateError{Where: at.where, Drawn: at.drawn, Map: x, State: st, NoFamily: true}
	}
	f := w.d.Families[i]
	if !slices.Contains(f.States, st) || st == f.Init {
		return core.FamilyStates{}, &InstanceStateError{Where: at.where, Drawn: at.drawn, Map: x, State: st}
	}
	return f, nil
}

// condition is a conjunct as Go: expr, a bool, or, errs, a (bool, error)
// of a call; and leaves, of an atom of the definitions in a guard, the
// ([]bool, error) of the call of the values of its leaves (Leaves of
// GeneratedAtoms), "" for a conjunct that is one leaf.
type condition struct {
	expr   string
	errs   bool
	pre    []read
	leaves string
	tree   *goboundaries.Tree
}

// read is what a condition reads that may be missing, an entry of a map,
// m[k], read before it into name by call, a Go call giving the value,
// whether it is there and an error: a condition reading what is missing
// fails.
type read struct{ name, call string }

// condition is the conjunct c of a guard, or, post, of a post, as a test
// of the values sc names: an atom of the definitions called, a function
// of the environment decided, a post's atom asked whether the values
// after the step are among its tuples, and @eq and @ne compared.
func (w *transitionsWriter) condition(c clause.Formula, sc stepScope, post bool, at place) (condition, error) {
	var pre []read
	cond, err := w.conditionOf(c, sc, post, &pre, at)
	cond.pre = pre
	return cond, err
}

// conditionOf is condition but for what it reads that may be missing,
// which it puts in rs.
func (w *transitionsWriter) conditionOf(c clause.Formula, sc stepScope, post bool, rs *[]read, at place) (condition, error) {
	switch c := c.(type) {
	case clause.Atom:
		wire, args, err := clause.Wire(c)
		if err != nil {
			return condition{}, err
		}
		fn, err := clause.FunctionOf(c)
		if err != nil {
			return condition{}, err
		}
		primed := slices.Contains(wire.Primed, true)
		if primed && !post {
			return condition{}, at.refuse("a guard reading a value after the step", "")
		}
		if slices.Contains(w.environment, fn.Name) {
			if primed {
				return condition{}, at.refuse("a function of the environment of a value after the step", "")
			}
			terms, err := w.terms(args, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			return condition{expr: fmt.Sprintf("c.Decide(%s)", strings.Join(append([]string{strconv.Quote(fn.Name)}, terms...), ", ")), errs: true}, nil
		}
		key := inprocess.Key(wire)
		if !primed {
			terms, err := w.terms(args, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			guard, err := w.function(w.atoms.Guards, key)
			if err != nil {
				return condition{}, err
			}
			leaves, err := w.function(w.atoms.Leaves, key)
			if err != nil {
				return condition{}, err
			}
			return condition{expr: fmt.Sprintf("%s(%s)", guard, w.seen(terms)), errs: true, leaves: fmt.Sprintf("%s(%s)", leaves, w.seen(terms)), tree: goboundaries.Of(wire, "guard")}, nil
		}
		return condition{}, fmt.Errorf("compile: internal error: %s: a post's atom of the definitions not written as an assignment", at.where)
	case clause.Builtin:
		switch c.Op {
		case clause.OpEq, clause.OpNe:
			if !post && slices.ContainsFunc(c.Args, readsPrimed) {
				return condition{}, at.refuse("a guard reading a value after the step", "")
			}
			terms, err := w.terms(c.Args, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			expr := fmt.Sprintf("value.Equal(%s, %s)", terms[0], terms[1])
			if c.Op == clause.OpNe {
				expr = "!" + expr
			}
			return condition{expr: expr}, nil
		case clause.OpInputs:
			ins, outs, err := c.InputsAndFields()
			if err != nil {
				return condition{}, at.errorf("%v", err)
			}
			inTerms, err := w.terms(ins, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			outTerms, err := w.terms(outs, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			fn, err := w.inputFunction(c.Function)
			if err != nil {
				return condition{}, err
			}
			return condition{expr: fmt.Sprintf("c.Gives(%s, %s, %s)", fn, goValues(inTerms), goValues(outTerms)), errs: true}, nil
		}
		if f, ok := builtins.Functions[c.Op]; ok {
			if !post && slices.ContainsFunc(c.Args, readsPrimed) {
				return condition{}, at.refuse("a guard reading a value after the step", "")
			}
			terms, err := w.terms(c.Args, sc, rs, at)
			if err != nil {
				return condition{}, err
			}
			for _, st := range c.States {
				terms = append(terms, strconv.Quote(st))
			}
			w.usesBuiltins = true
			return condition{expr: fmt.Sprintf("builtins.%s(%s)", f.Name, strings.Join(terms, ", ")), errs: true}, nil
		}
		return condition{}, at.refuse("@"+string(c.Op), "")
	}
	return condition{}, shapeOf(c, at)
}

// assignment is the conjunct c of a post as what it gives the variables
// of the target, dst, none of which given gives yet, ok false when it
// gives none so: a post's atom of the definitions giving each value
// after the step it reads, or an @eq of a variable after the step and a
// term of the values before it.
func (w *transitionsWriter) assignment(c clause.Formula, sc stepScope, dst []string, slots []slot, given map[int]string, at place) (assignment, bool, error) {
	free := func(t clause.Term) (int, bool, error) {
		k, ok, err := w.target(t, dst, slots, at)
		if !ok || err != nil {
			return 0, false, err
		}
		_, done := given[k]
		return k, !done, nil
	}
	switch c := c.(type) {
	case clause.Atom:
		wire, args, err := clause.Wire(c)
		if err != nil {
			return assignment{}, false, err
		}
		fn, err := clause.FunctionOf(c)
		if err != nil {
			return assignment{}, false, err
		}
		if !slices.Contains(wire.Primed, true) || slices.Contains(w.environment, fn.Name) {
			return assignment{}, false, nil
		}
		before, primed := splitPrimed(wire, args)
		var targets []int
		for _, t := range primed {
			k, ok, err := w.target(t, dst, slots, at)
			if err != nil {
				return assignment{}, false, err
			}
			if !ok {
				return assignment{}, false, at.refuse("a post's atom of a value after the step other than a variable of the target or a field of an instance its @frame opens", "")
			}
			if k < len(dst) && slices.ContainsFunc(w.d.Families, func(fam core.FamilyStates) bool { return fam.Map == dst[k] }) {
				return assignment{}, false, at.refuse("a post's atom giving the map of a family", "")
			}
			targets = append(targets, k)
		}
		var pre []read
		ins, err := w.terms(before, sc, &pre, at)
		if err != nil {
			return assignment{}, false, err
		}
		post, err := w.function(w.atoms.Posts, inprocess.Key(wire))
		if err != nil {
			return assignment{}, false, err
		}
		return assignment{call: fmt.Sprintf("%s(%s)", post, w.seen(ins)), targets: targets, pre: pre}, true, nil
	case clause.Builtin:
		if c.Op == clause.OpEmpty && len(c.Args) == 1 {
			k, ok, err := free(c.Args[0])
			if err != nil {
				return assignment{}, false, err
			}
			if ok {
				return assignment{value: "value.Map()", at: k}, true, nil
			}
		}
		if c.Op != clause.OpEq || len(c.Args) != 2 {
			return assignment{}, false, nil
		}
		for i, t := range c.Args {
			other := c.Args[1-i]
			k, ok, err := free(t)
			if err != nil {
				return assignment{}, false, err
			}
			if !ok || readsPrimed(other) {
				continue
			}
			var pre []read
			v, err := w.term(other, sc, &pre, at)
			if err != nil {
				return assignment{}, false, err
			}
			return assignment{value: v, at: k, pre: pre}, true, nil
		}
	}
	return assignment{}, false, nil
}

// target is the place of what t names after the step among the values a
// step gives: a variable of the target, dst, or a field of an instance a
// frame opens, one of slots, after the variables; ok false when it names
// neither. A field the state the instance is put at does not hold is an
// error, as of the walk.
func (w *transitionsWriter) target(t clause.Term, dst []string, slots []slot, at place) (int, bool, error) {
	switch t := t.(type) {
	case clause.Free:
		k := slices.Index(dst, t.Name)
		return k, t.Primed && k >= 0, nil
	case clause.Field:
		ix, ok := t.Of.(clause.Index)
		if !ok {
			return 0, false, nil
		}
		x, ok := ix.Map.(clause.Free)
		if !ok || !x.Primed {
			return 0, false, nil
		}
		var held []string
		for i, sl := range slots {
			if sl.x != x.Name || !reflect.DeepEqual(sl.key, ix.Key) {
				continue
			}
			if sl.name == t.Name {
				return len(dst) + i, true, nil
			}
			held = append(held, sl.name)
		}
		if held != nil {
			return 0, false, at.errorf("the post gives %s'[…].%s, but the instance it puts at a state holds only %s", x.Name, t.Name, strings.Join(held, ", "))
		}
	}
	return 0, false, nil
}

// readsPrimed says whether t reads a value after the step.
func readsPrimed(t clause.Term) bool {
	return slices.ContainsFunc(clause.FreeVarsOfTerms([]clause.Term{t}), func(f clause.Free) bool { return f.Primed })
}

// splitPrimed are the arguments of the atom wire, args, read before the
// step and those after it, each in order.
func splitPrimed(wire clause.AtomWire, args []clause.Term) (before, after []clause.Term) {
	for i, p := range wire.Primed {
		if p {
			after = append(after, args[i])
		} else {
			before = append(before, args[i])
		}
	}
	return before, after
}

// function is the qualified name of the function of the definitions of
// the atom of key in fns, which the definitions are then imported for.
func (w *transitionsWriter) function(fns map[string]string, key string) (string, error) {
	fn, ok := fns[key]
	if !ok {
		return "", fmt.Errorf("compile: internal error: no function of the atom %s", key)
	}
	w.usesDefs = true
	return "defs." + fn, nil
}

// terms are ts as Go (term).
func (w *transitionsWriter) terms(ts []clause.Term, sc stepScope, rs *[]read, at place) ([]string, error) {
	out := make([]string, len(ts))
	for i, t := range ts {
		var err error
		if out[i], err = w.term(t, sc, rs, at); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// term is t as Go of the values sc names: a name, before the step or
// after it, or a literal written as the Go calls that build it.
// What it reads that may be missing, an entry m[k] or a field t.f, it
// puts in rs, read before the code t is written in; one is refused where
// rs is nil.
func (w *transitionsWriter) term(t clause.Term, sc stepScope, rs *[]read, at place) (string, error) {
	switch t := t.(type) {
	case clause.Free:
		names, name, what := sc.before, t.Name, "neither a variable of the source nor a field of the event"
		if t.Primed {
			names, name, what = sc.after, t.Name+"'", "no variable of the target"
		}
		expr, ok := names[t.Name]
		if !ok {
			return "", at.errorf("it reads %s, which is %s", name, what)
		}
		return expr, nil
	case clause.Lit:
		v, err := value.FromLiteral(t)
		if err != nil {
			return "", err
		}
		return value.GoExpr(v), nil
	case clause.Bound:
		return "", at.refuse("a variable an ∃ binds", "")
	case clause.Index:
		if rs == nil {
			return "", at.refuse("the entry of a map, m[k], read other than by a test, a value of a post or the inputs of an input function", "")
		}
		m, err := w.term(t.Map, sc, rs, at)
		if err != nil {
			return "", err
		}
		k, err := w.term(t.Key, sc, rs, at)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("entry%d", w.named)
		w.named++
		w.usesBuiltins = true
		*rs = append(*rs, read{name: name, call: fmt.Sprintf("builtins.Lookup(%s, %s)", m, k)})
		return name, nil
	case clause.Field:
		if rs == nil {
			return "", at.refuse("the field of a record, t.f, read other than by a test, a value of a post or the inputs of an input function", "")
		}
		r, err := w.term(t.Of, sc, rs, at)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("field%d", w.named)
		w.named++
		*rs = append(*rs, read{name: name, call: fmt.Sprintf("c.Field(%s, %q)", r, t.Name)})
		return name, nil
	case clause.App:
		return "", at.refuse("a function of the environment applied, f(t)", "")
	}
	return "", at.refuse(fmt.Sprintf("the term %T", t), "")
}

// shapeOf is the refusal of the conjunct c, of a shape no test is written
// of.
func shapeOf(c clause.Formula, at place) error {
	switch c.(type) {
	case clause.Exists:
		return at.refuse("∃", "")
	case clause.AnyValue:
		return at.refuse("any_value", "")
	case clause.Apply:
		return at.refuse("@apply, a next-state function", awaitsApply)
	}
	return at.refuse(fmt.Sprintf("the conjunct %T", c), "")
}

// seen is the Go slice of the values exprs as the definitions see them:
// through Calls.Seen of a diagram of promotion.
func (w *transitionsWriter) seen(exprs []string) string {
	if len(w.d.Families) == 0 {
		return goValues(exprs)
	}
	return "c.Seen(" + goValues(exprs) + ")"
}

// goObserved is the Go literal of observed, by local state.
func goObserved(observed map[string]builtins.Observed) string {
	var parts []string
	for _, st := range slices.Sorted(maps.Keys(observed)) {
		var states []string
		for _, s := range slices.Sorted(maps.Keys(observed[st])) {
			states = append(states, fmt.Sprintf("%q: %s", s, model.GoNames(observed[st][s])))
		}
		parts = append(parts, fmt.Sprintf("%q: {%s}", st, strings.Join(states, ", ")))
	}
	return "map[string]builtins.Observed{" + strings.Join(parts, ", ") + "}"
}

// goValues is the Go slice of the values exprs.
func goValues(exprs []string) string {
	return "[]*value.Value{" + strings.Join(exprs, ", ") + "}"
}

// goVars is the Go literal of the variables of each state with their
// types.
func (w *transitionsWriter) goVars() (string, error) {
	var parts []string
	for _, s := range slices.Sorted(maps.Keys(w.d.Vars)) {
		typed, err := w.typed(place{where: "the state " + s}, w.d.Vars[s]) // the IR records no position of a state
		if err != nil {
			return "", err
		}
		parts = append(parts, fmt.Sprintf("%q: %s", s, model.GoTyped(typed)))
	}
	return "map[string][]model.Typed{" + strings.Join(parts, ", ") + "}", nil
}

// goChannels is the Go literal of the type of each field of each channel.
func (w *transitionsWriter) goChannels() string {
	var parts []string
	for _, ch := range slices.Sorted(maps.Keys(w.d.Channels)) {
		var types []string
		for _, t := range w.d.Channels[ch] {
			types = append(types, t.String())
		}
		parts = append(parts, fmt.Sprintf("%q: %s", ch, model.GoNames(types)))
	}
	return "map[string][]string{" + strings.Join(parts, ", ") + "}"
}

// guardConditions are the conjuncts of e's guard, at at, as conditions of
// sc, in order.
func (w *transitionsWriter) guardConditions(sc stepScope, at place, e core.Edge) ([]condition, error) {
	var guard []condition
	for _, c := range clause.Flat(e.Guard) {
		cond, err := w.condition(c, sc, false, at)
		if err != nil {
			return nil, err
		}
		guard = append(guard, cond)
	}
	return guard, nil
}

// guard writes the Guard of e (emitted.Guard), at at, as the Go function
// name, its source holding vars and its event fields: per conjunct of its
// guard in order, the values of its leaves, an atom of the definitions'
// by its leaves (GeneratedAtoms.Leaves), any other conjunct one leaf. It
// evaluates the conjuncts as the step does, stopping at the first false
// or at a conjunct reading what is missing, which is Failed
// (guardtree.ConjunctStatus), the conjuncts after it NotEvaluated. It gives the Go expression of the
// truth structures of the conjuncts, whose leaves those are (goTrees).
func (w *transitionsWriter) guard(b *strings.Builder, name string, at place, vars []string, fields []model.Field, e core.Edge) (string, error) {
	conds, err := w.guardConditions(scopeOf(vars, fields, nil), at, e)
	if err != nil {
		return "", err
	}
	l := &lines{b: b}
	b.WriteString("\n")
	l.line("func %s(c emitted.Calls, vars, fields []*value.Value) ([]guardtree.Conjunct, error) {", name)
	l.depth++
	l.line("out := make([]guardtree.Conjunct, %d)", len(conds))
	l.line("for i := range out {")
	l.line("\tout[i].Status = guardtree.NotEvaluated")
	l.line("}")
	w.usesTrees = true
	for i, cond := range conds {
		l.reads(cond.pre, fmt.Sprintf("out[%d] = guardtree.Conjunct{Status: guardtree.Failed}\n\treturn out, nil", i))
		switch {
		case cond.leaves != "":
			l.line("held%d, leaves%d, err := %s", i, i, cond.leaves)
			l.line("if err != nil {")
			l.line("\treturn nil, err")
			l.line("}")
			l.line("out[%d] = guardtree.EvaluatedOf(leaves%d...)", i, i)
			l.line("if !held%d {", i)
		case cond.errs:
			l.line("leaf%d, err := %s", i, cond.expr)
			l.line("if err != nil {")
			l.line("\treturn nil, err")
			l.line("}")
			l.line("out[%d] = guardtree.EvaluatedOf(&leaf%d)", i, i)
			l.line("if !leaf%d {", i)
		default:
			l.line("leaf%d := %s", i, cond.expr)
			l.line("out[%d] = guardtree.EvaluatedOf(&leaf%d)", i, i)
			l.line("if !leaf%d {", i)
		}
		l.line("\treturn out, nil")
		l.line("}")
	}
	l.line("return out, nil")
	l.depth--
	l.line("}")
	return w.goTrees(conds), nil
}

// goTrees is the Go expression of the truth structures of conds, the
// conjuncts of a guard, in order: an atom of the definitions' as the Go
// glue answers it (goboundaries.Of), any other conjunct one leaf; nil of
// none.
func (w *transitionsWriter) goTrees(conds []condition) string {
	if len(conds) == 0 {
		return "nil"
	}
	w.usesTrees = true
	parts := make([]string, len(conds))
	for i, c := range conds {
		parts[i] = "guardtree.Leaf()"
		if c.tree != nil {
			parts[i] = goTree(*c.tree)
		}
	}
	return "[]guardtree.Tree{" + strings.Join(parts, ", ") + "}"
}

// goTree is the Go expression of t as a guardtree.Tree.
func goTree(t goboundaries.Tree) string {
	if t.Leaf != nil {
		return "guardtree.Leaf()"
	}
	if t.Not != nil {
		return "guardtree.Not(" + goTree(*t.Not) + ")"
	}
	op, operands := "guardtree.Or", t.Or
	if t.And != nil {
		op, operands = "guardtree.And", t.And
	}
	parts := make([]string, len(operands))
	for i, o := range operands {
		parts[i] = goTree(o)
	}
	return op + "(" + strings.Join(parts, ", ") + ")"
}
