package csdf

import (
	"cmp"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

type ID string
type StateID ID

type Event string

type Var ID

type StateVar struct {
	Name Var    `json:"name"`
	Type string `json:"type,omitempty"`
}

type Predicate string

// Tau is the internal (silent) event. An edge whose event is exactly "tau" is a
// τ-transition (docs/SYNTAX.md, docs/REFINEMENT_ALGORITHM.md §8).
const Tau Event = "tau"

type Diagram struct {
	// Name is the optional PlantUML diagram name written on the @startuml line.
	// It carries no meaning, but it is kept as core.Diagram.Name, so that
	// writing a diagram back keeps it.
	Name      string            `json:"name,omitempty"`
	States    map[StateID]State `json:"states"`
	StartEdge StartEdge         `json:"start_edge"`
	Edges     []Edge            `json:"edges"`
	// EndEdges are its end edges, in the order written.
	EndEdges []EndEdge `json:"end_edges"`
	// Assumptions are what the diagram assumes of its runs as a whole, such as
	// a fairness assumption, written as assume notes. They are never null in
	// JSON, only empty.
	Assumptions []Assumption `json:"assumptions"`
	// Channels are the channels the channel notes declare, in the order
	// they are written.
	Channels []ChannelDecl `json:"channels,omitempty"`
	// Observes are the observations the CSDF-OBSERVE lines declare, in the
	// order they are written; nil when there is none, and the diagram
	// observes everything (docs/PROMOTION.md, Observations).
	Observes []Observe `json:"observes,omitempty"`
	// Inputs are the input functions the CSDF-INPUTS lines declare, by
	// channel, one each; nil when there is none.
	Inputs map[string]Inputs `json:"inputs,omitempty"`
	// PostMode is the post mode a CSDF-POST-MODE line records, "" when
	// none does; PostModeLine is its line.
	PostMode     string `json:"post_mode,omitempty"`
	PostModeLine int    `json:"post_mode_line,omitempty"`
	// Language is what a CSDF-LANGUAGE line records, nil when none does.
	Language *Language `json:"language,omitempty"`
	// Families are the <<family>> blocks of an expansion, in the order
	// they are written (docs/PROMOTION.md, The expanded form).
	Families []Family `json:"families,omitempty"`
}

// Family is a <<family>> block: its title, written as a <<promote>>
// block's is, its alias, the state it is written in, and its line; with
// its body, Local is the local diagram it writes, the local states, their
// variables, the start edge and the observation, and nil for a block
// without one.
type Family struct {
	Title string   `json:"title"`
	Alias string   `json:"alias"`
	State StateID  `json:"state"`
	Line  int      `json:"line"`
	Local *Diagram `json:"local,omitempty"`
}

// Language is the language of the glue that rendered a diagram's markers
// and the Version of its marker spellings, recorded at Line
// (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).
type Language struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Line    int    `json:"line"`
}

// The post modes a CSDF-POST-MODE line records (docs/NEXT_STATE_FUNCTIONS.md).
const (
	PostModePredicate     = "predicate"
	PostModeNextStateFunc = "next-state-func"
)

// Inputs is one CSDF-INPUTS line: the input function Function of the
// received fields at Positions, from 1, of every edge on Channel
// (docs/NEXT_STATE_FUNCTIONS.md, A channel's input function).
type Inputs struct {
	Channel   string `json:"channel"`
	Function  string `json:"function"`
	Positions []int  `json:"positions"`
	Line      int    `json:"line"` // 1-based source line of the CSDF-INPUTS line.
}

// Observe is one CSDF-OBSERVE line: a view Name of the local states States,
// or, when States is nil, the state variable Name.
type Observe struct {
	Name   string    `json:"name"`
	States []StateID `json:"states,omitempty"`
	Line   int       `json:"line"` // 1-based source line of the CSDF-OBSERVE line.
}

// IsView says whether o declares a view rather than a variable.
func (o Observe) IsView() bool { return o.States != nil }

// ChannelDecl declares a channel and the type of each of its fields, in
// order; a channel with no field has none.
type ChannelDecl struct {
	Name   string       `json:"name"`
	Fields []types.Type `json:"fields"`
	Line   int          `json:"line"` // 1-based source line of the declaration.
}

// Assumption is one assume note: a property of the runs of the diagram that no
// guard can state, such as "a job whose priority keeps being raised eventually
// completes". It is opaque text like a predicate, and the tools
// that compile proof obligations carry it as a hypothesis.
type Assumption struct {
	ID   string    `json:"id"`
	Text Predicate `json:"text"`
	Line int       `json:"line"` // 1-based source line of the assume line.
}

type State struct {
	Name string     `json:"name"`
	Vars []StateVar `json:"vars"`
	Line int        `json:"line"` // 1-based source line of the start edge.
}

func compareState(a, b State) int {
	return a.Line - b.Line
}

type StateWithID struct {
	State
	ID StateID `json:"id"`
}

// compareStateWithID orders states by source line, falling back to the id. The
// fallback is what makes SortedStates deterministic: composition synthesises
// states that never came from a source line, so every such state has
// line 0 and comparing lines alone leaves them all tied.
func compareStateWithID(a, b StateWithID) int {
	if c := compareState(a.State, b.State); c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}

func SortedStates(m map[StateID]State) []StateWithID {
	ss := make([]StateWithID, 0, len(m))
	for id, s := range m {
		ss = append(ss, StateWithID{
			ID:    id,
			State: s,
		})
	}
	slices.SortFunc(ss, compareStateWithID)
	return ss
}

// StartEdge, Edge and EndEdge hold their clauses as syntax trees, nil for a
// clause not written; lowering turns them into formulas.
type StartEdge struct {
	Dst   StateID           `json:"dst"`
	Post  *cst.ClauseSyntax `json:"post"`
	Line  int               `json:"line"` // 1-based source line of the start edge.
	Hints Hints             `json:"hints"`
}

type Edge struct {
	Src   StateID           `json:"src"`
	Dst   StateID           `json:"dst"`
	Event Event             `json:"event"`
	Guard *cst.ClauseSyntax `json:"guard"`
	Post  *cst.ClauseSyntax `json:"post"`
	Line  int               `json:"line"` // 1-based source line of the transition.
	Hints Hints             `json:"hints"`
}

// Source is the state e leaves (core.SourceOf).
func (e Edge) Source() string { return string(e.Src) }

// Name is e as the diagram writes it with no clause (core.EdgeName).
func (e Edge) Name() string { return core.EdgeName(string(e.Src), string(e.Dst), string(e.Event)) }

type EndEdge struct {
	Src  StateID `json:"src"`
	Line int     `json:"line"` // 1-based source line of the transition.
}
