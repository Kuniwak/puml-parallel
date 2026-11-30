package golang

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
)

// TreeOptions are how the program of a composition tree is generated:
// Package is the name of its package, and Name what its start function is
// named after.
type TreeOptions struct {
	Package string
	Name    string
}

// GenerateTree is the Go program of the composition tree expr, whose REFER
// paths load reads: a goroutine per REFER, each a party of the process tree
// expr makes of its parallels and hidings, and a function Start<Name> that
// starts them and gives the party of their environment, which takes part
// in every event the tree does not hide. A diagram referred to twice is one
// process function run by two goroutines.
func GenerateTree(expr csdf.Expr, load coreio.Loader, opts TreeOptions) ([]byte, error) {
	t := &treeBuilder{pr: &program{stubs: &stubs{}}, load: load, byPath: map[string]*process{}}
	net, err := t.node(expr)
	if err != nil {
		return nil, fmt.Errorf("golang.GenerateTree: %w", err)
	}
	src, err := t.pr.source(opts.Package, "tree "+opts.Name, t.start(exportedName(opts.Name), net))
	if err != nil {
		return nil, fmt.Errorf("golang.GenerateTree: %w", err)
	}
	return src, nil
}

type treeBuilder struct {
	pr     *program
	load   coreio.Loader
	byPath map[string]*process
	// parties are the process of each party, in the order of the tree.
	parties []*process
}

// node is the Go expression of the process tree of expr, its parties named
// p and their index.
func (t *treeBuilder) node(expr csdf.Expr) (string, error) {
	switch e := expr.(type) {
	case *csdf.ReferExpr:
		g, err := t.process(e.Path)
		if err != nil {
			return "", err
		}
		t.parties = append(t.parties, g)
		return fmt.Sprintf("p%d", len(t.parties)-1), nil
	case *csdf.HideExpr:
		first := len(t.parties)
		proc, err := t.node(e.Proc)
		if err != nil {
			return "", err
		}
		if err := chosenFields(e.Channels, t.parties[first:]); err != nil {
			return "", err
		}
		return fmt.Sprintf("Hide([]string{%s}, %s)", strings.Join(quotedEach(e.Channels), ", "), proc), nil
	case *csdf.InterfaceParallelExpr:
		procs := make([]string, len(e.Procs))
		for i, p := range e.Procs {
			proc, err := t.node(p)
			if err != nil {
				return "", err
			}
			procs[i] = proc
		}
		return fmt.Sprintf("Parallel([]string{%s}, %s)", strings.Join(quotedEach(e.Sync), ", "), strings.Join(procs, ", ")), nil
	}
	return "", fmt.Errorf("unknown process expression: %T", expr)
}

// process is the process of the diagram at path, made once.
func (t *treeBuilder) process(path string) (*process, error) {
	if g, ok := t.byPath[path]; ok {
		return g, nil
	}
	d, err := t.load(path)
	if err != nil {
		return nil, fmt.Errorf("in a %s expression of %q: %w", csdf.OpRefer, path, err)
	}
	g, err := t.pr.process(d, nil)
	if err != nil {
		return nil, fmt.Errorf("in a %s expression of %q: %w", csdf.OpRefer, path, err)
	}
	t.byPath[path] = g
	return g, nil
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

// chosenFields refuses a channel of hidden whose field no edge of parties
// sends: an event on it hidden would choose the field's value, which no
// party is generated to do yet, so it would never happen.
func chosenFields(hidden []string, parties []*process) error {
	for _, c := range hidden {
		sent := map[int]bool{}
		width := 0
		for _, g := range parties {
			for _, e := range g.d.Edges {
				if e.Event.Channel != c {
					continue
				}
				width = max(width, len(e.Event.Fields))
				for k, f := range e.Event.Fields {
					sent[k] = sent[k] || f.Send
				}
			}
		}
		for k := range width {
			if !sent[k] {
				return NotImplementedError{fmt.Sprintf("the hidden channel %s: no process under its hiding sends its field %d, whose value the hiding would choose; choosing it is not implemented yet", c, k+1)}
			}
		}
	}
	return nil
}
