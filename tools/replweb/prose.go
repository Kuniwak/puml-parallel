package replweb

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/twin"
)

// Prose is the clauses of another version of a diagram, written for people,
// which the page shows in place of the diagram's own: the post of the start
// edge, and the clauses of the edges and the guards of the end edges of
// each state, by the ID of the state, in the order the engine numbers its
// outgoing ones. Each is spelled in the language of the prose
// (animation.SpellClause): its text, and its lines, which the page shows
// one to a line, each after the first led by And, the language's word for
// "and".
type Prose struct {
	InitPost animation.Spelled              `json:"init_post"`
	Edges    map[string][]Clauses           `json:"edges,omitempty"`
	Ends     map[string][]animation.Spelled `json:"ends,omitempty"`
	And      string                         `json:"and"`
}

// Clauses are the guard and the post of an edge.
type Clauses struct {
	Guard animation.Spelled `json:"guard"`
	Post  animation.Spelled `json:"post"`
}

// ProseOf is the clauses of prose, another version of d, by the edges of d
// they belong to, spelled in phrases, those of the language prose is in.
func ProseOf(d, prose *core.Diagram, phrases animation.Phrases) (*Prose, error) {
	pairs, err := twin.Pair(d, prose, "the prose version")
	if err != nil {
		return nil, err
	}
	init, err := animation.SpellClause(prose.InitPost, phrases, namesOf(prose, nil, prose.Init))
	if err != nil {
		return nil, fmt.Errorf("the start edge: %w", err)
	}
	out := &Prose{InitPost: init, And: strings.TrimSpace(phrases.And)}
	for i, e := range d.Edges {
		if out.Edges == nil {
			out.Edges = map[string][]Clauses{}
		}
		p := prose.Edges[pairs[i]]
		avoid := namesOf(prose, &p.Event, p.Src, p.Dst)
		guard, err := animation.SpellClause(p.Guard, phrases, avoid)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", p.Line, err)
		}
		post, err := animation.SpellClause(p.Post, phrases, avoid)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", p.Line, err)
		}
		out.Edges[e.Src] = append(out.Edges[e.Src], Clauses{Guard: guard, Post: post})
	}
	for _, e := range prose.Ends {
		if out.Ends == nil {
			out.Ends = map[string][]animation.Spelled{}
		}
		guard, err := animation.SpellClause(e.Guard, phrases, namesOf(prose, nil, e.Src))
		if err != nil {
			return nil, fmt.Errorf("the end edge from %s: %w", e.Src, err)
		}
		out.Ends[e.Src] = append(out.Ends[e.Src], guard)
	}
	return out, nil
}

// namesOf are the variables of the states and the fields of ev (none for
// the start and the end edges) a clause of prose may read, which a
// variable an ∃ binds is named apart from.
func namesOf(prose *core.Diagram, ev *core.Event, states ...string) map[string]bool {
	names := map[string]bool{}
	for _, st := range states {
		for _, v := range prose.Vars[st] {
			names[v] = true
		}
	}
	if ev != nil {
		for _, f := range ev.Fields {
			names[f.Name] = true
		}
	}
	return names
}

// ProseOfFiles is the clauses of the files prose names, other versions of
// d, by the language each is written in; nil when none is. The file of each
// language is read with the lift withLift gives read for it.
func ProseOfFiles(prose map[string]string, d *core.Diagram, withLift func(lang string, read func(core.Lift) error) error) (map[string]*Prose, error) {
	if len(prose) == 0 {
		return nil, nil
	}
	out := map[string]*Prose{}
	for _, lang := range slices.Sorted(maps.Keys(prose)) {
		file := prose[lang]
		var version *core.Diagram
		err := withLift(lang, func(lift core.Lift) error {
			var err error
			_, _, version, err = ReadDiagramLifted(file, lift)
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("csdfreplwebcmd: %w", err)
		}
		phrases, ok := animation.PhrasesOf(lang)
		if !ok {
			return nil, proseError{file: file, err: fmt.Errorf("no phrases of the language %q (want %s)", lang, strings.Join(animation.Languages(), " or "))}
		}
		clauses, err := ProseOf(d, version, phrases)
		if err != nil {
			return nil, proseError{file: file, err: err}
		}
		out[lang] = clauses
	}
	return out, nil
}

// proseError says which file -prose names is not the same diagram.
type proseError struct {
	file string
	err  error
}

func (e proseError) Error() string { return fmt.Sprintf("-prose %s: %v", e.file, e.err) }
func (e proseError) Unwrap() error { return e.err }
func (proseError) UserFacing()     {}
