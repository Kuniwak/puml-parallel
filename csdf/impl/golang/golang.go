// Package golang extracts a Go program from a diagram: a goroutine per
// process, taking the events of its diagram through the csp runtime, which
// the program carries in the same file.
package golang

import (
	_ "embed"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v11/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v11/csdf/core"
	"github.com/Kuniwak/puml-parallel/v11/csdf/twin"
	"github.com/Kuniwak/puml-parallel/v11/csdf/types"
)

//go:embed csp/csp.go
var runtimeSource string

// ErrNoName says a program was asked for with no name (Options.Name,
// TreeOptions.Name).
var ErrNoName = errors.New("no name to name the program after")

// Options are how a program is generated: Package is the name of its
// package, and Name what its process is named after, as an exported Go
// identifier (exportedName); it is required.
type Options struct {
	Package string
	Name    string
	// Formal are the formal twins of the diagram by their languages: the
	// same diagram but for its clauses, written in the language. The
	// atoms of the twin in Go are the bodies of their functions.
	Formal map[string]*core.Diagram
	// Main, when not nil, gives the program a function main, which plays
	// its environment on the console (RunConsole).
	Main *Main
}

// Main is the function main of a program, which starts it and plays its
// environment on the console: it takes the event each line of the standard
// input writes, and every event on the channels Outputs, and writes each
// event that happens on the standard output (RunConsole).
type Main struct {
	Outputs []string
}

//go:embed csp/console.go
var consoleSource string

// Generate is the Go program of d: a function Start<Name> that starts the
// process of d and gives the party of its environment, which takes every
// event of d but tau with it.
func Generate(d *core.Diagram, opts Options) ([]byte, error) {
	if opts.Name == "" {
		return nil, fmt.Errorf("golang.Generate: %w", ErrNoName)
	}
	named := *d
	named.Name = opts.Name
	d = &named
	pr := &program{stubs: &stubs{}}
	g, err := pr.process(d, opts.Formal)
	if err != nil {
		return nil, fmt.Errorf("golang.Generate: %w", err)
	}
	var start strings.Builder
	g.start(&start)
	if opts.Main != nil {
		if err := pr.main(&start, opts.Package, exportedName(d.Name), opts.Main, g.channels()); err != nil {
			return nil, fmt.Errorf("golang.Generate: %w", err)
		}
	}
	src, err := pr.source(opts.Package, g.title(), start.String(), opts.Main != nil)
	if err != nil {
		return nil, fmt.Errorf("golang.Generate: %w", err)
	}
	return src, nil
}

// site is the edge a clause is on: its index among the edges of the
// diagram, -1 for the start edge, its line, and its event and source. An
// edge a promotion made has no line, 0, so it is said by its event.
type site struct {
	edge, line          int
	event, channel, src string
	// end is whether the edge is an end edge, edge its index among them.
	end bool
}

func (s site) String() string {
	switch {
	case s.end:
		return "the end edge from " + s.src
	case s.line > 0:
		return fmt.Sprintf("line %d", s.line)
	case s.edge < 0:
		return "the start edge"
	}
	return fmt.Sprintf("the edge %s from %s", s.event, s.src)
}

// tag is what the stubs of the atoms of the edge are named after: its
// line, or else its channel.
func (s site) tag() string {
	switch {
	case s.end:
		return "End" + exportedName(s.src)
	case s.line > 0:
		return fmt.Sprintf("L%d", s.line)
	case s.edge < 0:
		return "Start"
	}
	return exportedName(s.channel)
}

// NotImplementedError says a diagram uses what no program is generated of
// yet.
type NotImplementedError struct{ What string }

func (e NotImplementedError) Error() string { return e.What }
func (NotImplementedError) UserFacing()     {}

// lineError is an error in the clauses of the edge of a line.
type lineError struct {
	at  site
	err error
}

func (e lineError) Error() string { return fmt.Sprintf("%s: %v", e.at, e.err) }
func (e lineError) Unwrap() error { return e.err }
func (lineError) UserFacing()     {}

// program is the processes of a program, and the stubs they call.
type program struct {
	procs []*process
	stubs *stubs
}

// process is the process of the diagram d of a program, named name in Go,
// whose clauses are those of its formal twin in Go, if it has one.
type process struct {
	d     *core.Diagram
	name  string
	stubs *stubs
	// goAtoms says whether the atoms of d are written in Go.
	goAtoms bool
	// others are the formal twins in other languages than Go, whose
	// clauses a stub shows.
	others []version
}

// process is the process of d, of the formal twins formal by their
// languages, in pr.
func (pr *program) process(d *core.Diagram, formal map[string]*core.Diagram) (*process, error) {
	g := &process{d: d, name: pr.uniqueName(exportedName(d.Name)), stubs: pr.stubs}
	for _, lang := range slices.Sorted(maps.Keys(formal)) {
		f, err := twin.WithClauses(d, formal[lang], "the "+lang+" twin")
		if err != nil {
			return nil, err
		}
		if lang == "go" {
			g.d, g.goAtoms = f, true
			continue
		}
		g.others = append(g.others, version{lang: lang, d: f})
	}
	pr.procs = append(pr.procs, g)
	return g, nil
}

// uniqueName is name, with a number after it when a process of pr is
// already named so.
func (pr *program) uniqueName(name string) string {
	taken := func(n string) bool {
		return slices.ContainsFunc(pr.procs, func(g *process) bool { return g.name == n })
	}
	out := name
	for i := 2; taken(out); i++ {
		out = fmt.Sprintf("%s%d", name, i)
	}
	return out
}

// version is a formal twin: its language, and the diagram with its clauses
// on the lines of the diagram.
type version struct {
	lang string
	d    *core.Diagram
}

// source is the Go source of pr in the package pkg, generated from title,
// with the declarations start of its start function.
func (pr *program) source(pkg, title, start string, console bool) ([]byte, error) {
	pr.stubs.qualified = len(pr.procs) > 1
	sources, more := []string{runtimeSource}, []string(nil)
	if console {
		sources, more = append(sources, consoleSource), []string{"os"}
	}
	imports, decls, err := joinRuntime(sources, more...)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by csdfimpl from the diagram %s.\n\n", title)
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	b.WriteString(imports)
	b.WriteString(start)
	pr.instanceTypes(&b)
	for _, g := range pr.procs {
		g.state(&b)
		if err := g.run(&b); err != nil {
			return nil, err
		}
	}
	pr.stubs.write(&b)
	b.WriteString(decls)
	src, err := format.Source([]byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, b.String())
	}
	return src, nil
}

func (g *process) title() string {
	if g.d.Name == "" {
		return "without a name"
	}
	return g.d.Name
}

// channels are the channels of the edges of d but tau, each once.
func (g *process) channels() []string {
	var chs []string
	for _, e := range g.d.Edges {
		if c := e.Event.Channel; c != core.Tau && !slices.Contains(chs, c) {
			chs = append(chs, c)
		}
	}
	return chs
}

// main writes on b the function main of the program, in the package pkg,
// whose start function is Start<name> and whose environment takes part in
// the events on visible: it plays the environment on the console as m
// says.
func (pr *program) main(b *strings.Builder, pkg, name string, m *Main, visible []string) error {
	if pkg != "main" {
		return fmt.Errorf("a program with a main is in the package main, not %s", pkg)
	}
	for _, c := range m.Outputs {
		if !slices.Contains(visible, c) {
			return fmt.Errorf("the output %s is no channel the environment takes part in", c)
		}
	}
	fmt.Fprintf(b, "// main starts the program and plays its environment on the console.\nfunc main() {\n\tos.Exit(RunConsole(Start%s(), os.Stdin, os.Stdout, os.Stderr, map[string][]Decode{\n", name)
	for _, c := range visible {
		var decoders []string
		for _, t := range pr.channelTypes(c) {
			decoders = append(decoders, "Decoder["+goType(t)+"]()")
		}
		fmt.Fprintf(b, "\t\t%q: {%s},\n", c, strings.Join(decoders, ", "))
	}
	fmt.Fprintf(b, "\t}, []string{%s}))\n}\n\n", strings.Join(quotedEach(m.Outputs), ", "))
	return nil
}

// channelTypes are the types of the fields of the channel c, as a process
// of pr declares them.
func (pr *program) channelTypes(c string) []types.Type {
	for _, g := range pr.procs {
		if ts, ok := g.d.Channels[c]; ok {
			return ts
		}
	}
	return nil
}

// alphabet are the channels of the processes of pr, each once, quoted.
func (pr *program) alphabet() string {
	var chs []string
	for _, g := range pr.procs {
		for _, c := range g.channels() {
			if !slices.Contains(chs, c) {
				chs = append(chs, c)
			}
		}
	}
	return strings.Join(quotedEach(chs), ", ")
}

func quotedEach(chs []string) []string {
	qs := make([]string, len(chs))
	for i, c := range chs {
		qs[i] = fmt.Sprintf("%q", c)
	}
	return qs
}

func (g *process) start(b *strings.Builder) {
	fmt.Fprintf(b, `// Start%[1]s starts the process of the diagram %[2]s and is the party of
// its environment, which takes part in every event of the process but tau.
func Start%[1]s() *Party {
	p, env := NewParty(), NewParty()
	NewNetwork(Parallel([]string{%[3]s}, env, p))
	go run%[1]s(p)
	return env
}

`, g.name, g.title(), strings.Join(quotedEach(g.channels()), ", "))
}

// vars are the state variables of d, each once, in the order its states
// hold them.
func (g *process) vars() []string {
	var out []string
	seen := map[string]bool{}
	for _, st := range g.d.States {
		for _, v := range g.d.Vars[st] {
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	return out
}

func (g *process) state(b *strings.Builder) {
	fmt.Fprintf(b, `// state%[1]s is a state of the process of the diagram %[2]s: its control
// state, and the values of the state variables the control state holds.
type state%[1]s struct {
	at string
`, g.name, g.title())
	for _, v := range g.vars() {
		fmt.Fprintf(b, "\t%s %s\n", memberName(v), goType(g.d.Types[v]))
	}
	b.WriteString("}\n\n")
}

func (g *process) run(b *strings.Builder) error {
	start := site{edge: -1, line: g.d.InitLine}
	sc := g.newScope(start, "", nil)
	conds, effects := splitPost(g.d.InitPost)
	if len(conds.Conjuncts) > 0 {
		return lineError{at: start, err: fmt.Errorf("the post of the start edge says %s of no value after the step", printed(conds))}
	}
	stmts, init, err := g.next(sc, g.d.Init, effects)
	if err != nil {
		return lineError{at: start, err: err}
	}
	fmt.Fprintf(b, "func run%s(p *Party) {\n", g.name)
	fmt.Fprintf(b, "%s\ts := %s\n", stmts, init)
	b.WriteString("\tfor {\n\t\tswitch s.at {\n")
	for _, st := range g.d.States {
		fmt.Fprintf(b, "\t\tcase %q:\n", st)
		var offers, cases []string
		readsValues := false
		for i, e := range g.d.Edges {
			if e.Src != st {
				continue
			}
			at := site{edge: i, line: e.Line, event: e.Event.Label(), channel: e.Event.Channel, src: e.Src}
			offer, step, err := g.edge(at, e)
			if err != nil {
				return lineError{at: at, err: err}
			}
			readsValues = readsValues || strings.Contains(step, "vs[")
			offers = append(offers, offer)
			cases = append(cases, fmt.Sprintf("case %d:\n%s", len(cases), step))
		}
		for i, e := range g.d.Ends {
			if e.Src != st {
				continue
			}
			at := site{edge: i, end: true, src: e.Src}
			offer, err := g.end(at, e)
			if err != nil {
				return lineError{at: at, err: err}
			}
			offers = append(offers, offer)
			cases = append(cases, fmt.Sprintf("case %d:\nreturn\n", len(cases)))
		}
		if len(offers) == 0 {
			b.WriteString("\t\t\tp.Choose()\n")
			continue
		}
		values := "_"
		if readsValues {
			values = "vs"
		}
		fmt.Fprintf(b, "\t\t\ti, %s := p.Choose(\n%s)\n", values, strings.Join(offers, ""))
		fmt.Fprintf(b, "\t\t\tswitch i {\n%s\t\t\t}\n", strings.Join(cases, ""))
	}
	b.WriteString("\t\t}\n\t}\n}\n\n")
	return nil
}

// end is the offer of ✓ of the end edge e, which returns from the process
// once it happens.
func (g *process) end(at site, e core.End) (string, error) {
	cond, err := g.newScope(at, e.Src, nil).guard(e.Guard)
	if err != nil {
		return "", err
	}
	if cond == "true" {
		return "Offer{Channel: Tick},\n", nil
	}
	return fmt.Sprintf("Offer{Channel: Tick, Guard: func(vs []any) bool {\nreturn %s\n}},\n", cond), nil
}

// edge is the offer of e, and the step that takes it once it happens with
// the values vs.
func (g *process) edge(at site, e core.Edge) (offer, step string, err error) {
	conds, effects := splitPost(e.Post)
	gsc := g.newScope(at, e.Src, &e.Event)
	cond, err := gsc.guard(clause.And{Conjuncts: append(slices.Clone(e.Guard.Conjuncts), conds.Conjuncts...)})
	if err != nil {
		return "", "", err
	}
	reads, err := gsc.reads(effects)
	if err != nil {
		return "", "", err
	}
	cond = conjoin(append(reads, cond))
	fields := make([]string, len(e.Event.Fields))
	for i, f := range e.Event.Fields {
		if !f.Send {
			fields[i] = g.received(at, e, f.Name, append(slices.Clone(e.Guard.Conjuncts), conds.Conjuncts...))
			continue
		}
		if !slices.Contains(g.d.Vars[e.Src], f.Name) {
			return "", "", fmt.Errorf("%s is sent and is no state variable of %s", f.Name, e.Src)
		}
		fields[i] = "Is(s." + memberName(f.Name) + ")"
	}
	var o strings.Builder
	fmt.Fprintf(&o, "Offer{Channel: %q, Fields: []Field{%s}", e.Event.Channel, strings.Join(fields, ", "))
	if checks := g.checkedBindings(e, gsc.used, "false", true); checks != "" || cond != "true" {
		fmt.Fprintf(&o, ", Guard: func(vs []any) bool {\n%sreturn %s\n}", checks, cond)
	}
	o.WriteString("},\n")

	psc := g.newScope(at, e.Src, &e.Event)
	for _, c := range append(slices.Clone(e.Guard.Conjuncts), conds.Conjuncts...) {
		if b, ok := c.(clause.Builtin); ok && b.Op == clause.OpAt {
			psc.ats = append(psc.ats, b)
		}
	}
	stmts, next, err := g.next(psc, e.Dst, effects)
	if err != nil {
		return "", "", err
	}
	return o.String(), g.bindings(e, psc.used) + stmts + "s = " + next + "\n", nil
}

// checkedBindings declare the fields of e that used holds, from the values
// vs, and return fail when a value received is not of the type of its
// field, which the process does not offer; every field received is checked
// when all.
func (g *process) checkedBindings(e core.Edge, used map[string]bool, fail string, all bool) string {
	var b strings.Builder
	for i, f := range e.Event.Fields {
		if f.Send {
			continue
		}
		t := g.d.Channels[e.Event.Channel][i]
		switch {
		case t.IsAny() && used[f.Name]:
			fmt.Fprintf(&b, "%s := vs[%d]\n", localName(f.Name), i)
		case t.IsAny():
		case used[f.Name]:
			fmt.Fprintf(&b, "%s, ok := vs[%d].(%s)\nif !ok {\nreturn %s\n}\n", localName(f.Name), i, goType(t), fail)
		case all:
			fmt.Fprintf(&b, "if _, ok := vs[%d].(%s); !ok {\nreturn %s\n}\n", i, goType(t), fail)
		}
	}
	return b.String()
}

// received is the field of e received as name: From the value a conjunct
// of guard equates it to, of the values before the step and the other
// fields, which CSP has the process send; else Any.
func (g *process) received(at site, e core.Edge, name string, guard []clause.Formula) string {
	for _, c := range guard {
		b, ok := c.(clause.Builtin)
		if !ok || b.Op != clause.OpEq {
			continue
		}
		for i, a := range b.Args {
			if a != (clause.Free{Name: name}) {
				continue
			}
			if from, ok := g.from(at, e, name, b.Args[1-i]); ok {
				return from
			}
		}
	}
	return "Any"
}

// from is the field received as name From the value of t, if t reads
// neither it nor a value after the step.
func (g *process) from(at site, e core.Edge, name string, t clause.Term) (string, bool) {
	sc := g.newScope(at, e.Src, &e.Event)
	v, err := sc.term(t)
	if err != nil || sc.used[name] {
		return "", false
	}
	checks, err := sc.present(t)
	if err != nil {
		return "", false
	}
	var deps []string
	for i, f := range e.Event.Fields {
		if !f.Send && sc.used[f.Name] {
			deps = append(deps, fmt.Sprint(i))
		}
		// The value is of the field's type, as a value sent is, though
		// it is a literal, whose default type a named type is not.
		if f.Name == name {
			if t := g.d.Channels[e.Event.Channel][i]; !t.IsAny() {
				v = goType(t) + "(" + v + ")"
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From([]int{%s}, func(vs []any) (any, bool) {\n%s", strings.Join(deps, ", "), g.checkedBindings(e, sc.used, "nil, false", false))
	if len(checks) > 0 {
		fmt.Fprintf(&b, "if !(%s) {\nreturn nil, false\n}\n", conjoin(checks))
	}
	fmt.Fprintf(&b, "return %s, true\n})", v)
	return b.String(), true
}

// bindings declare the fields of e that used holds, from the values vs.
func (g *process) bindings(e core.Edge, used map[string]bool) string {
	var b strings.Builder
	for i, f := range e.Event.Fields {
		if f.Send || !used[f.Name] {
			continue
		}
		fmt.Fprintf(&b, "%s := vs[%d]", localName(f.Name), i)
		if t := g.d.Channels[e.Event.Channel][i]; !t.IsAny() {
			fmt.Fprintf(&b, ".(%s)", goType(t))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// next is the state after a step to dst whose post is post, as Go
// statements computing the values a stub gives and a composite literal:
// each variable dst holds has the value the post gives it, else the value
// it has before the step, if the source holds it, else, of a map, no
// entry. A variable the post leaves free may take any value, so keeping
// it, or a map empty, refines the diagram; a map is never nil, which Equal
// would tell apart from an empty one.
func (g *process) next(sc *scope, dst string, post clause.And) (stmts, next string, err error) {
	stmts, given, err := sc.effects(post)
	if err != nil {
		return "", "", err
	}
	parts := []string{fmt.Sprintf("at: %q", dst)}
	for _, v := range g.d.Vars[dst] {
		if e, ok := given[v]; ok {
			parts = append(parts, memberName(v)+": "+e)
			delete(given, v)
			continue
		}
		if sc.vars[v] {
			parts = append(parts, memberName(v)+": s."+memberName(v))
			continue
		}
		if t := g.d.Types[v]; t.IsMap() {
			parts = append(parts, memberName(v)+": "+goType(t)+"{}")
		}
	}
	for v := range given {
		return "", "", fmt.Errorf("%s' is given and %s does not hold %s", v, dst, v)
	}
	return stmts, fmt.Sprintf("state%s{%s}", g.name, strings.Join(parts, ", ")), nil
}

// splitPost is the conjuncts of post that read no value after the step,
// which are conditions of the step like its guard, and the others, its
// effects.
func splitPost(post clause.And) (conds, effects clause.And) {
	for _, c := range post.Conjuncts {
		if len(clause.PrimedNames(c)) == 0 {
			conds.Conjuncts = append(conds.Conjuncts, c)
		} else {
			effects.Conjuncts = append(effects.Conjuncts, c)
		}
	}
	return conds, effects
}

// joinRuntime is one import declaration of the imports of the files of the
// runtime sources and of more, and the rest of the files after theirs,
// their package clauses and comments left out.
func joinRuntime(sources []string, more ...string) (imports, decls string, err error) {
	paths := slices.Clone(more)
	var rest strings.Builder
	for _, src := range sources {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "runtime.go", src, parser.ImportsOnly)
		if err != nil {
			return "", "", fmt.Errorf("the runtime: %w", err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return "", "", fmt.Errorf("the runtime: %w", err)
			}
			paths = append(paths, path)
		}
		// Parsed for its imports only, the file has no declaration but
		// them, the rest after the last.
		last := f.Name.End()
		if len(f.Decls) > 0 {
			last = f.Decls[len(f.Decls)-1].End()
		}
		end := fset.Position(last).Offset
		rest.WriteString(strings.TrimPrefix(src[end:], "\n"))
	}
	slices.Sort(paths)
	var b strings.Builder
	b.WriteString("import (\n")
	for _, path := range slices.Compact(paths) {
		fmt.Fprintf(&b, "\t%q\n", path)
	}
	b.WriteString(")\n\n")
	return b.String(), rest.String(), nil
}

// family is the family whose instances the promoted map m holds, nil when
// m is no promoted map.
func (g *process) family(m string) *core.FamilyStates {
	for i := range g.d.Families {
		if g.d.Families[i].Map == m {
			return &g.d.Families[i]
		}
	}
	return nil
}

// familyOf is the family of the instance t is, an entry of a promoted
// map, nil when t is none.
func (g *process) familyOf(t clause.Term) *core.FamilyStates {
	ix, ok := t.(clause.Index)
	if !ok {
		return nil
	}
	m, ok := ix.Map.(clause.Free)
	if !ok {
		return nil
	}
	return g.family(m.Name)
}

// instanceTypes declare the types of the instances of the promoted maps of
// pr, each a map of its state and its variables (csp.StateKey): the
// promotion says what they hold, so no other file declares them.
func (pr *program) instanceTypes(b *strings.Builder) {
	declared := map[string]bool{}
	for _, g := range pr.procs {
		for _, f := range g.d.Families {
			t := g.d.Types[f.Map]
			if !t.IsMap() || t.Val().IsAny() || declared[t.Val().Name()] {
				continue
			}
			declared[t.Val().Name()] = true
			fmt.Fprintf(b, "// %[1]s is an instance of the promoted map %[2]s: its state, by\n// StateKey, and the variables of its state, by their names.\ntype %[1]s = map[string]any\n\n", t.Val().Name(), f.Map)
		}
	}
}
