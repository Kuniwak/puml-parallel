package golang

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v9/csdf"
	"github.com/Kuniwak/puml-parallel/v9/csdf/core"
	"github.com/Kuniwak/puml-parallel/v9/csdf/coreio"
)

// TreeOptions are how the program of a composition tree is generated:
// Package is the name of its package, and Name what its start function is
// named after.
type TreeOptions struct {
	Package string
	Name    string
	// Formal are the formal twins of the tree by their languages: trees
	// of the same shape whose REFERs name the formal twins of the
	// diagrams (Options.Formal).
	Formal map[string]FormalTree
}

// FormalTree is a formal twin of a composition tree, and what reads its
// REFER paths.
type FormalTree struct {
	Expr csdf.Expr
	Load coreio.Loader
}

// GenerateTree is the Go program of the composition tree expr, whose REFER
// paths load reads: a goroutine per REFER, each a party of the process tree
// expr makes of its parallels and hidings, and a function Start<Name> that
// starts them and gives the party of their environment, which takes part
// in every event the tree does not hide. A diagram referred to twice is one
// process function run by two goroutines.
func GenerateTree(expr csdf.Expr, load coreio.Loader, opts TreeOptions) ([]byte, error) {
	t := &treeBuilder{pr: &program{stubs: &stubs{}}, load: load, formal: opts.Formal, byPath: map[string]*process{}}
	twins := map[string]csdf.Expr{}
	for lang, f := range opts.Formal {
		twins[lang] = f.Expr
	}
	net, err := t.node(expr, twins)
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
	formal map[string]FormalTree
	byPath map[string]*process
	// parties are the process of each party, in the order of the tree.
	parties []*process
}

// node is the Go expression of the process tree of expr, its parties named
// p and their index; twins are the same node of each formal twin tree, by
// its language.
func (t *treeBuilder) node(expr csdf.Expr, twins map[string]csdf.Expr) (string, error) {
	if err := sameNode(expr, twins); err != nil {
		return "", err
	}
	switch e := expr.(type) {
	case *csdf.ReferExpr:
		paths := map[string]string{}
		for lang, tw := range twins {
			paths[lang] = tw.(*csdf.ReferExpr).Path
		}
		g, err := t.process(e.Path, paths)
		if err != nil {
			return "", err
		}
		t.parties = append(t.parties, g)
		return fmt.Sprintf("p%d", len(t.parties)-1), nil
	case *csdf.HideExpr:
		first := len(t.parties)
		sub := map[string]csdf.Expr{}
		for lang, tw := range twins {
			sub[lang] = tw.(*csdf.HideExpr).Proc
		}
		proc, err := t.node(e.Proc, sub)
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
			sub := map[string]csdf.Expr{}
			for lang, tw := range twins {
				sub[lang] = tw.(*csdf.InterfaceParallelExpr).Procs[i]
			}
			proc, err := t.node(p, sub)
			if err != nil {
				return "", err
			}
			procs[i] = proc
		}
		return fmt.Sprintf("Parallel([]string{%s}, %s)", strings.Join(quotedEach(e.Sync), ", "), strings.Join(procs, ", ")), nil
	}
	return "", fmt.Errorf("unknown process expression: %T", expr)
}

// TreeMismatchError says how a formal twin tree, Other, differs from the
// tree in shape.
type TreeMismatchError struct{ Other, Difference string }

func (e TreeMismatchError) Error() string {
	return e.Other + " is not the same tree: " + e.Difference
}
func (TreeMismatchError) UserFacing() {}

// sameNode refuses a node of a twin tree of another shape than expr: of
// another op, hiding or synchronising on other channels, or of another
// number of processes.
func sameNode(expr csdf.Expr, twins map[string]csdf.Expr) error {
	for _, lang := range slices.Sorted(maps.Keys(twins)) {
		other := "the " + lang + " twin tree"
		mismatch := func(format string, args ...any) error {
			return TreeMismatchError{Other: other, Difference: fmt.Sprintf(format, append(args, other)...)}
		}
		switch e := expr.(type) {
		case *csdf.ReferExpr:
			if _, ok := twins[lang].(*csdf.ReferExpr); !ok {
				return mismatch("a %s of %s here is another node in %s", csdf.OpRefer, e.Path)
			}
		case *csdf.HideExpr:
			tw, ok := twins[lang].(*csdf.HideExpr)
			if !ok {
				return mismatch("a %s here is another node in %s", csdf.OpHide)
			}
			if !slices.Equal(e.Channels, tw.Channels) {
				return mismatch("a %s hides %s here, %s in %s", csdf.OpHide, channelsText(e.Channels), channelsText(tw.Channels))
			}
		case *csdf.InterfaceParallelExpr:
			tw, ok := twins[lang].(*csdf.InterfaceParallelExpr)
			if !ok {
				return mismatch("an %s here is another node in %s", csdf.OpInterfaceParallel)
			}
			if !slices.Equal(e.Sync, tw.Sync) {
				return mismatch("an %s synchronises on %s here, on %s in %s", csdf.OpInterfaceParallel, channelsText(e.Sync), channelsText(tw.Sync))
			}
			if len(e.Procs) != len(tw.Procs) {
				return mismatch("an %s has %d processes here, %d in %s", csdf.OpInterfaceParallel, len(e.Procs), len(tw.Procs))
			}
		}
	}
	return nil
}

func channelsText(chs []string) string {
	if len(chs) == 0 {
		return "nothing"
	}
	return strings.Join(chs, ", ")
}

// process is the process of the diagram at path, of the formal twins at
// twins by their languages, made once.
func (t *treeBuilder) process(path string, twins map[string]string) (*process, error) {
	if g, ok := t.byPath[path]; ok {
		return g, nil
	}
	d, err := t.load(path)
	if err != nil {
		return nil, fmt.Errorf("in a %s expression of %q: %w", csdf.OpRefer, path, err)
	}
	formal := map[string]*core.Diagram{}
	for lang, p := range twins {
		if formal[lang], err = t.formal[lang].Load(p); err != nil {
			return nil, fmt.Errorf("in a %s expression of %q of the %s twin tree: %w", csdf.OpRefer, p, lang, err)
		}
	}
	g, err := t.pr.process(d, formal)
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
