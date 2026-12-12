package golang

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/quoted"
	"github.com/Kuniwak/puml-parallel/v14/csdf/twin"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// TreeOptions are how the program of a composition tree is generated:
// Package is the name of its package, and Name what its start function is
// named after, as an exported Go identifier (exportedName); it is required.
type TreeOptions struct {
	Package string
	Name    string
	// Formal are the formal twins of the tree by their languages: trees
	// of the same shape whose REFERs name the formal twins of the
	// diagrams (Options.Formal).
	Formal map[string]FormalTree
	// Main, when not nil, gives the program a function main (Options.Main).
	Main *Main
	// Spell writes a clause as its glue spells it (Options.Spell); required.
	Spell core.Spell
}

// FormalTree is a formal twin of a composition tree, and what reads its
// REFER paths.
type FormalTree struct {
	Expr compexpr.Expr
	Load coreio.Loader
}

// GenerateTree is the Go program of the composition tree expr, whose REFER
// paths load reads: a goroutine per REFER, each a party of the process tree
// expr makes of its parallels and hidings, and a function Start<Name> that
// starts them and gives the party of their environment, which takes part
// in every event the tree does not hide. A diagram referred to twice is one
// process function run by two goroutines.
func GenerateTree(expr compexpr.Expr, load coreio.Loader, opts TreeOptions) ([]byte, error) {
	if opts.Name == "" {
		return nil, fmt.Errorf("golang.GenerateTree: %w", ErrNoName)
	}
	t := &treeBuilder{pr: &program{stubs: &stubs{spell: opts.Spell}}, load: load, formal: opts.Formal, byPath: map[string]*process{}, refers: map[*compexpr.ReferExpr]*process{}}
	twins := map[string]compexpr.Expr{}
	for lang, f := range opts.Formal {
		twins[lang] = f.Expr
	}
	var err error
	if t.twins, err = twin.PairTree(expr, twins, func(lang string) string { return "the " + lang + " twin tree" }); err != nil {
		return nil, fmt.Errorf("golang.GenerateTree: %w", err)
	}
	net, err := t.node(expr)
	if err != nil {
		return nil, fmt.Errorf("golang.GenerateTree: %w", err)
	}
	start := t.start(exportedName(opts.Name), net)
	if opts.Main != nil {
		var b strings.Builder
		if err := t.pr.main(&b, opts.Package, exportedName(opts.Name), opts.Main, t.visible(expr)); err != nil {
			return nil, fmt.Errorf("golang.GenerateTree: %w", err)
		}
		start += b.String()
	}
	src, err := t.pr.source(opts.Package, "tree "+opts.Name, start, opts.Main != nil)
	if err != nil {
		return nil, fmt.Errorf("golang.GenerateTree: %w", err)
	}
	return src, nil
}

type treeBuilder struct {
	pr     *program
	load   coreio.Loader
	formal map[string]FormalTree
	byPath map[string]*process
	// parties are the process of each party, in the order of the tree, and
	// refers the process of each REFER.
	parties []*process
	refers  map[*compexpr.ReferExpr]*process
	// twins are the paths of the formal twins of each REFER, by their
	// languages.
	twins map[*compexpr.ReferExpr]map[string]string
}

// node is the Go expression of the process tree of expr, its parties named
// p and their index.
func (t *treeBuilder) node(expr compexpr.Expr) (string, error) {
	switch e := expr.(type) {
	case *compexpr.ReferExpr:
		g, err := t.process(e.Path, t.twins[e])
		if err != nil {
			return "", err
		}
		t.parties = append(t.parties, g)
		t.refers[e] = g
		return fmt.Sprintf("p%d", len(t.parties)-1), nil
	case *compexpr.HideExpr:
		first := len(t.parties)
		proc, err := t.node(e.Proc)
		if err != nil {
			return "", err
		}
		domains, err := domains(e, t.parties[first:], t.refers)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Hide([]string{%s}, %s)", quoted.List(e.Channels), strings.Join(append([]string{proc}, domains...), ", ")), nil
	case *compexpr.InterfaceParallelExpr:
		procs := make([]string, len(e.Procs))
		for i, p := range e.Procs {
			proc, err := t.node(p)
			if err != nil {
				return "", err
			}
			procs[i] = proc
		}
		return fmt.Sprintf("Parallel([]string{%s}, %s)", quoted.List(e.Sync), strings.Join(procs, ", ")), nil
	}
	return "", fmt.Errorf("unknown process expression: %T", expr)
}

// process is the process of the diagram at path, of the formal twins at
// twins by their languages, made once.
func (t *treeBuilder) process(path string, twins map[string]string) (*process, error) {
	if g, ok := t.byPath[path]; ok {
		return g, nil
	}
	d, err := t.load(path)
	if err != nil {
		return nil, fmt.Errorf("in a %s expression of %q: %w", compexpr.OpRefer, path, err)
	}
	formal := map[string]*core.Diagram{}
	for lang, p := range twins {
		if formal[lang], err = t.formal[lang].Load(p); err != nil {
			return nil, fmt.Errorf("in a %s expression of %q of the %s twin tree: %w", compexpr.OpRefer, p, lang, err)
		}
	}
	g, err := t.pr.process(d, formal)
	if err != nil {
		return nil, fmt.Errorf("in a %s expression of %q: %w", compexpr.OpRefer, path, err)
	}
	t.byPath[path] = g
	return g, nil
}

// visible are the channels of the processes of expr that no hiding of it
// hides, each once: those its environment takes part in.
func (t *treeBuilder) visible(expr compexpr.Expr) []string {
	switch e := expr.(type) {
	case *compexpr.ReferExpr:
		return t.refers[e].channels()
	case *compexpr.HideExpr:
		return slices.DeleteFunc(t.visible(e.Proc), func(c string) bool { return slices.Contains(e.Channels, c) })
	case *compexpr.InterfaceParallelExpr:
		var out []string
		for _, p := range e.Procs {
			for _, c := range t.visible(p) {
				if !slices.Contains(out, c) {
					out = append(out, c)
				}
			}
		}
		return out
	}
	return nil
}

// start is the start function Start<name> of the tree whose process tree
// is net.
func (t *treeBuilder) start(name, net string) string {
	var b strings.Builder
	parties := make([]string, len(t.parties))
	for i := range t.parties {
		parties[i] = fmt.Sprintf("p%d", i)
	}
	fmt.Fprintf(&b, `// Start%[1]s starts the processes of the tree %[1]s and is the party of
// their environment, which takes part in every event the tree does not hide.
func Start%[1]s() *Party {
	%[2]s, env := %[3]sNewParty()
	NewNetwork(Parallel([]string{%[4]s}, env, %[5]s))
`, name, strings.Join(parties, ", "), strings.Repeat("NewParty(), ", len(parties)), t.pr.alphabet(), net)
	for i, g := range t.parties {
		fmt.Fprintf(&b, "\tgo run%s(p%d)\n", g.name, i)
	}
	b.WriteString("\treturn env\n}\n\n")
	return b.String()
}

// domains are the Domains of the hiding h, whose parties are parties and
// the process of each REFER refers: one of each field of a hidden channel
// that no process under h is sure to fix, whose value h then chooses among
// those of its type, as ValuesOf<Type> gives them; a field of a type whose
// values the program is not given is refused. A field is sure to be fixed
// when a party that takes part in every event on the channel
// (compexpr.EveryEvent) sends it on every edge of it.
func domains(h *compexpr.HideExpr, parties []*process, refers map[*compexpr.ReferExpr]*process) ([]string, error) {
	var out []string
	for _, c := range h.Channels {
		every, _ := compexpr.EveryEvent(h.Proc, c, func(r *compexpr.ReferExpr) bool { return refers[r].uses(c) })
		// Composition refuses a channel its diagrams declare apart, so
		// one declaration of it is that of every party.
		var fields []types.Type
		for _, g := range parties {
			if ts, ok := g.d.Channels[c]; ok {
				fields = ts
			}
		}
		for k, t := range fields {
			if slices.ContainsFunc(every, func(r *compexpr.ReferExpr) bool { return sends(refers[r], c, k) }) {
				continue
			}
			if t.IsAny() || t.IsMap() {
				return nil, NotImplementedError{fmt.Sprintf("the hidden channel %s: its field %d, which no process under the hiding fixes, is of %s, whose values the program is not given; choosing it is not implemented", c, k+1, t)}
			}
			out = append(out, fmt.Sprintf("Domain{Channel: %q, Field: %d, Values: Values(ValuesOf%s)}", c, k, exportedName(t.Name())))
		}
	}
	return out, nil
}

// uses says whether g has the channel c, declared or on an edge.
func (g *process) uses(c string) bool {
	_, declared := g.d.Channels[c]
	return declared || slices.ContainsFunc(g.d.Edges, func(e core.Edge) bool { return e.Event.Channel == c })
}

// sends says whether every edge of g on c sends its field k; an edge on c
// has the fields c is declared with (core.TypesDeclared).
func sends(g *process, c string, k int) bool {
	for _, e := range g.d.Edges {
		if e.Event.Channel == c && !e.Event.Fields[k].Send {
			return false
		}
	}
	return true
}
