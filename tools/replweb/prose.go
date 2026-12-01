package replweb

import (
	"fmt"
	"strings"

	"github.com/Kuniwak/puml-parallel/v10/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v10/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v10/csdf/core"
	"github.com/Kuniwak/puml-parallel/v10/csdf/twin"
)

// Prose is the clauses of another version of a diagram, written for people,
// which the page shows in place of the diagram's own: the post of the start
// edge, and the clauses of the edges and the guards of the end edges of
// each state, by the ID of the state, in the order the engine numbers its
// outgoing ones. Each is spelled in the language of the prose both as one
// text (animation.SpellText) and as its conjuncts, its lines
// (animation.SpellConjuncts); the page shows a line each, each after the
// first led by And, the language's word for "and".
type Prose struct {
	InitPost      string                            `json:"init_post"`
	InitPostLines []animation.Conjunct              `json:"init_post_lines,omitempty"`
	Edges         map[string][]Clauses              `json:"edges,omitempty"`
	Ends          map[string][]string               `json:"ends,omitempty"`
	EndsLines     map[string][][]animation.Conjunct `json:"ends_lines,omitempty"`
	And           string                            `json:"and"`
}

// Clauses are the guard and the post of an edge, each also as its lines.
type Clauses struct {
	Guard      string               `json:"guard"`
	Post       string               `json:"post"`
	GuardLines []animation.Conjunct `json:"guard_lines,omitempty"`
	PostLines  []animation.Conjunct `json:"post_lines,omitempty"`
}

// spelled is c spelled in phrases as one text and as its conjuncts.
func spelled(c clause.And, phrases animation.Phrases, avoid map[string]bool) (string, []animation.Conjunct, error) {
	text, err := animation.SpellText(c, phrases, avoid)
	if err != nil {
		return "", nil, err
	}
	conjuncts, err := animation.SpellConjuncts(c, phrases, avoid)
	return text, conjuncts, err
}

// ProseOf is the clauses of prose, another version of d, by the edges of d
// they belong to, spelled in phrases, those of the language prose is in.
func ProseOf(d, prose *core.Diagram, phrases animation.Phrases) (*Prose, error) {
	pairs, err := twin.Pair(d, prose, "the prose version")
	if err != nil {
		return nil, err
	}
	init, initLines, err := spelled(prose.InitPost, phrases, namesOf(prose, nil, prose.Init))
	if err != nil {
		return nil, fmt.Errorf("the start edge: %w", err)
	}
	out := &Prose{And: strings.TrimSpace(phrases.And), InitPost: init, InitPostLines: initLines}
	for i, e := range d.Edges {
		if out.Edges == nil {
			out.Edges = map[string][]Clauses{}
		}
		p := prose.Edges[pairs[i]]
		avoid := namesOf(prose, &p.Event, p.Src, p.Dst)
		guard, guardLines, err := spelled(p.Guard, phrases, avoid)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", p.Line, err)
		}
		post, postLines, err := spelled(p.Post, phrases, avoid)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", p.Line, err)
		}
		out.Edges[e.Src] = append(out.Edges[e.Src], Clauses{Guard: guard, Post: post, GuardLines: guardLines, PostLines: postLines})
	}
	for _, e := range prose.Ends {
		if out.Ends == nil {
			out.Ends = map[string][]string{}
			out.EndsLines = map[string][][]animation.Conjunct{}
		}
		guard, guardLines, err := spelled(e.Guard, phrases, namesOf(prose, nil, e.Src))
		if err != nil {
			return nil, fmt.Errorf("the end edge from %s: %w", e.Src, err)
		}
		out.Ends[e.Src] = append(out.Ends[e.Src], guard)
		out.EndsLines[e.Src] = append(out.EndsLines[e.Src], guardLines)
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
