// Package proto is the wire contract of the remote API for driving animation
// sessions: the request and response messages, their JSONL framing, and a
// client round-trip stub (Do). It is transport-agnostic so a Unix-socket
// daemon and a future HTTP/WebSocket server can both speak it; the server-side
// handler is package protoserver.
package proto

import (
	"encoding/json"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

// Command names carried by Request.Command.
const (
	CommandSessionNew    = "session_new"
	CommandSessionList   = "session_list"
	CommandSessionRm     = "session_rm"
	CommandRead          = "read"
	CommandSelect        = "select"
	CommandStatevar      = "statevar"
	CommandTrace         = "trace"
	CommandHistory       = "history"
	CommandJump          = "jump"
	CommandEnd           = "end"
	CommandBack          = "back"
	CommandReplay        = "replay"
	CommandSuggest       = "suggest"
	CommandServerVersion = "server_version"
)

// Request is a single command sent from the client to the service.
type Request struct {
	Command string `json:"command"`
	Session string `json:"session,omitempty"` // "" => resolve the single session
	Path    string `json:"path,omitempty"`    // session_new: label for listings
	Content []byte `json:"content,omitempty"` // session_new: diagram bytes (base64)
	// Lifted (session_new) is the clauses of Content lifted, each with its
	// conjuncts, in the order its reading asks for them, as RecordingLift
	// records them: a front end that lifted them where the glue is, such
	// as csdfreplweb's page.
	// Content is read with them in place of the service's own lift.
	Lifted json.RawMessage `json:"lifted,omitempty"`
	// Spelled (session_new) is the clauses of Content written back for
	// display, in the order its display asks for them, as RecordingSpell
	// records them: a front end that spelled them where the glue is, such
	// as csdfreplweb's page. They are shown in place of the service's own
	// spell's.
	Spelled json.RawMessage `json:"spelled,omitempty"`
	Index   *int            `json:"index,omitempty"`  // select (optional) / jump, end, suggest (required)
	Values  string          `json:"values,omitempty"` // statevar: JSON-array text
	// Pick enters the N-th suggestion of the pending prompt instead of Values
	// (statevar), when the daemon has a checker to suggest from.
	Pick *int `json:"pick,omitempty"`
	// Includes (session_new) is the source of every file a promotion in
	// Content includes, by the path its !include writes; the daemon reads
	// no file of its own.
	Includes map[string]string `json:"includes,omitempty"`
	// Checker (session_new) is the checker the session's value prompts
	// suggest with, as the service that takes one reads it
	// (Service.WithCheckers), for a front end whose sessions suggest
	// apart; nil suggests with the service's own.
	Checker json.RawMessage `json:"checker,omitempty"`
	// Replay walks a fresh session along a path csdfirbmc recorded under a
	// finding (replay).
	Replay *animation.Replay `json:"replay,omitempty"`
	// Environment (replay) is what the report the path comes from says
	// reproduces its run; nil when it says nothing.
	Environment *animation.Environment `json:"environment,omitempty"`
}

// Response is the service's reply. Output is the human-readable rendering; Data
// is the command-specific structured payload (see the *Data / View types).
type Response struct {
	OK      bool            `json:"ok"`
	Error   string          `json:"error,omitempty"`
	Session string          `json:"session,omitempty"`
	Output  string          `json:"output,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	// Warnings (session_new) are what the promotion the session explores
	// warns of, one per line, for the client to print on its standard error.
	Warnings []string `json:"warnings,omitempty"`
	// Code names the kind of the error, one of the ErrorCode constants, for a
	// client that words it itself; "" when the kind has no name. Args are
	// the parts of the error such a client puts in its wording.
	Code string            `json:"code,omitempty"`
	Args map[string]string `json:"args,omitempty"`
}

// Error codes carried by Response.Code.
const (
	// ErrorCodeRefusedValues: the values do not fit the state, or the
	// checker does not admit them; Args["reason"] says why. A refusal
	// whose kind the engine names (animation.RefusedValuesError.Code)
	// carries that code instead, its particulars beside "reason" in Args.
	ErrorCodeRefusedValues = "refused_values"
	// ErrorCodeIndexOutOfRange: no transition, end edge or history entry
	// has the index.
	ErrorCodeIndexOutOfRange = "index_out_of_range"
	// ErrorCodeEnded: the run has ended; only a jump goes on.
	ErrorCodeEnded = "ended"
	// ErrorCodeNoChecker: the daemon has no checker to suggest values.
	ErrorCodeNoChecker = "no_checker"
)

// View is the structured current position of a session, returned by read,
// select, statevar (on success), jump and end. In "ended" mode, State is
// where the run ended.
type View struct {
	Mode        string           `json:"mode"` // "values" | "command" | "ended"
	State       *animation.State `json:"state,omitempty"`
	Transitions []Transition     `json:"transitions,omitempty"`
	Ends        []End            `json:"ends,omitempty"`
	Pending     *Pending         `json:"pending,omitempty"`
	// Families are, for a diagram expanded from a promotion, where the
	// instances of each family are in State.
	Families []FamilyView `json:"families,omitempty"`
}

// FamilyView is where the instances of the family of Map are: the IDs of
// those at each local state, sorted, a state no instance is at left out.
// Block is the <<promote>> block that draws the family in State's mode, ""
// when there is none. Labels are the labels of the local states the local
// diagram gives, by their IDs.
type FamilyView struct {
	Map       string              `json:"map"`
	Block     string              `json:"block,omitempty"`
	Instances map[string][]string `json:"instances"`
	Labels    map[string]string   `json:"labels,omitempty"`
}

// End is one end edge from the current state, which end takes by its
// index.
type End struct {
	Index int `json:"index"`
}

// Transition is one selectable outgoing edge from the current state: its
// event's label, and its guard and post as the canonical clause printer
// writes them, as animation.ClauseText does: "(none)" for a clause of no
// conjunct, as in the text output.
type Transition struct {
	Index int    `json:"index"`
	Event string `json:"event"`
	// Channel and Fields are Event taken apart: its channel, and its
	// fields in order, each with its direction.
	Channel string       `json:"channel"`
	Fields  []EventField `json:"fields,omitempty"`
	Dst     string       `json:"dst"`
	DstName string       `json:"dst_name"`
	Guard   string       `json:"guard"`
	// GuardLines are Guard a conjunct to a line, each written back as
	// the diagram spells it (docs/NO_BUILTIN_SYNTAX.md, Display).
	GuardLines []string `json:"guard_lines,omitempty"`
	Post       string   `json:"post"`
	// PostFrame is Post split for people: the variables it keeps, and
	// its rest's lines written back as GuardLines are, with the rows
	// every display tool shows them in (animation.DisplayOf,
	// animation.Frame.Rows).
	PostFrame animation.Frame `json:"post_frame"`
	// Drawn are the positions the edge was drawn at (core.Edge.Drawn),
	// none for an edge drawn nowhere.
	Drawn []core.PositionDoc `json:"drawn"`
	// Moves are, for a diagram expanded from a promotion, the local edges
	// the transition is made of; none for a controller's own edge.
	Moves []Move `json:"moves,omitempty"`
}

// EventField is a field of an event: Dir, "?" for one received or "!"
// for one sent, and its Name.
type EventField struct {
	Dir  string `json:"dir"`
	Name string `json:"name"`
}

// Move is one local edge a transition of a promoted diagram takes: the
// LocalEdge-th edge of the local diagram of the family of Map, from the
// local state Src to Dst, the Parallel-th of the local edges from Src to
// Dst, as the <<promote>> block Block draws it in the mode the transition
// leaves ("" when the reader knows no block). Kind is "stay", "creation" or
// "deletion": what the move does to its instance.
type Move struct {
	Map       string `json:"map"`
	Block     string `json:"block,omitempty"`
	LocalEdge int    `json:"local_edge"`
	Src       string `json:"src"`
	Dst       string `json:"dst"`
	Parallel  int    `json:"parallel"`
	Kind      string `json:"kind"`
}

// Pending describes the state awaiting values in ModeValues, with the guard
// and post of the transition to it as Transition writes them.
type Pending struct {
	Previous *animation.State `json:"previous,omitempty"`
	Group    animation.Target `json:"group"`
	Guard    string           `json:"guard"`
	// GuardLines are Guard a conjunct to a line, each written back as
	// the diagram spells it (docs/NO_BUILTIN_SYNTAX.md, Display).
	GuardLines []string `json:"guard_lines,omitempty"`
	Post       string   `json:"post"`
	// PostFrame is Post split for people: the variables it keeps, and
	// its rest's lines written back as GuardLines are, with the rows
	// every display tool shows them in (animation.DisplayOf,
	// animation.Frame.Rows).
	PostFrame animation.Frame `json:"post_frame"`
	// Edge is the index of the edge the prompt follows among the outgoing
	// edges of Previous, as Transition.Index numbers them; -1 for the start
	// edge.
	Edge int `json:"edge"`
	// Suggestions are the values the checker admits for this prompt, when
	// the daemon has a checker; nil otherwise.
	Suggestions []animation.Suggestion `json:"suggestions,omitempty"`
	// SuggestError is why the checker could not suggest values, when it
	// failed.
	SuggestError string `json:"suggest_error,omitempty"`
	// Determined are the values the post fixes by builtins alone
	// (animation.Determined), which a client may enter without asking.
	Determined []animation.Value `json:"determined,omitempty"`
	// Families are the variables of Group that hold the instances of a
	// family, in declaration order: what a client words in terms of the
	// local diagrams.
	Families []string `json:"families,omitempty"`
	// Shapes tell, for each of Families, how an instance is written: the
	// type of its IDs and, for every local state but the start state
	// (absence), the fields an instance there holds.
	Shapes []InstanceShape `json:"shapes,omitempty"`
}

// InstanceShape is how an instance of the family of Map is written.
type InstanceShape struct {
	Map     string       `json:"map"`
	KeyType string       `json:"key_type,omitempty"`
	States  []LocalShape `json:"states"`
}

// LocalShape is a local state an instance may be at: its ID, its label,
// and the fields an instance there holds, in declaration order.
type LocalShape struct {
	State  string  `json:"state"`
	Name   string  `json:"name"`
	Fields []Field `json:"fields,omitempty"`
}

// Field is a field of an instance and its type, as the diagram writes it.
type Field struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// SessionRef carries a single session id (session_new, session_rm).
type SessionRef struct {
	Session string `json:"session"`
}

// VersionData is the server_version payload.
type VersionData struct {
	Version string `json:"version"`
}

// TraceData is the trace payload.
type TraceData struct {
	Trace []string `json:"trace"`
}

// HistoryData is the history payload.
type HistoryData struct {
	History []animation.HistoryEntry `json:"history"`
}

// SuggestData is the suggest payload: the values the checker admits after
// the transition asked about, none when no values satisfy it.
type SuggestData struct {
	Suggestions []animation.Suggestion `json:"suggestions"`
}

// SessionListData is the session_list payload.
type SessionListData struct {
	Sessions []SessionInfo `json:"sessions"`
}

// SessionInfo summarizes one live session.
type SessionInfo struct {
	Session   string `json:"session"`
	Path      string `json:"path,omitempty"`
	Mode      string `json:"mode"`
	StateID   string `json:"state_id"`
	StateName string `json:"state_name"`
}

// RecordingLift is lift recording each clause it gives, in the order it is
// asked; recorded is what it gave so far, as the lifted of a session_new.
func RecordingLift(lift coreio.Lift) (recording coreio.Lift, recorded func() ([]byte, error)) {
	var docs []liftedDoc
	recording = func(c clause.And, role core.Role, l *core.Language) (core.Lifted, error) {
		out, err := lift(c, role, l)
		if err != nil {
			return core.Lifted{}, err
		}
		doc, err := liftedDocOf(out)
		if err != nil {
			return core.Lifted{}, err
		}
		docs = append(docs, doc)
		return out, nil
	}
	return recording, func() ([]byte, error) { return json.Marshal(docs) }
}

// liftedDoc is a core.Lifted as a session_new's lifted holds it.
type liftedDoc struct {
	Clause    []core.FormulaDoc `json:"clause"`
	Conjuncts []conjunctDoc     `json:"conjuncts"`
}

// conjunctDoc is a core.Conjunct as a liftedDoc holds it.
type conjunctDoc struct {
	Read  []core.FormulaDoc `json:"read"`
	Shown []core.FormulaDoc `json:"shown"`
}

// liftedDocOf is the liftedDoc of l.
func liftedDocOf(l core.Lifted) (liftedDoc, error) {
	clauseDoc, err := core.FormulaDocOf(l.Clause)
	if err != nil {
		return liftedDoc{}, err
	}
	out := liftedDoc{Clause: clauseDoc}
	for _, c := range l.Conjuncts {
		read, err := core.FormulaDocOf(c.Read)
		if err != nil {
			return liftedDoc{}, err
		}
		shown, err := core.FormulaDocOf(c.Shown)
		if err != nil {
			return liftedDoc{}, err
		}
		out.Conjuncts = append(out.Conjuncts, conjunctDoc{Read: read, Shown: shown})
	}
	return out, nil
}

// lifted is the core.Lifted of doc.
func (doc liftedDoc) lifted() (core.Lifted, error) {
	c, err := core.FormulaOfDocs(doc.Clause)
	if err != nil {
		return core.Lifted{}, err
	}
	out := core.Lifted{Clause: c}
	for _, cd := range doc.Conjuncts {
		read, err := core.FormulaOfDocs(cd.Read)
		if err != nil {
			return core.Lifted{}, err
		}
		shown, err := core.FormulaOfDocs(cd.Shown)
		if err != nil {
			return core.Lifted{}, err
		}
		out.Conjuncts = append(out.Conjuncts, core.Conjunct{Read: read, Shown: shown})
	}
	return out, nil
}

// ReplayedLift gives, clause by clause, the clauses RecordingLift recorded
// in raw, for a reading of the same source in the same order; a reading
// asking for more is an error.
func ReplayedLift(raw []byte) (core.Lift, error) {
	var docs []liftedDoc
	if err := json.Unmarshal(raw, &docs); err != nil {
		return nil, fmt.Errorf("proto.ReplayedLift: %w", err)
	}
	next := 0
	return func(clause.And, core.Role, *core.Language) (core.Lifted, error) {
		if next >= len(docs) {
			return core.Lifted{}, fmt.Errorf("proto.ReplayedLift: %d clauses lifted, but more asked", len(docs))
		}
		next++
		return docs[next-1].lifted()
	}, nil
}

// RecordingSpell is spell recording each clause it writes back, in the
// order it is asked; recorded is what it wrote so far, as the spelled of a
// session_new.
func RecordingSpell(spell core.Spell) (recording core.Spell, recorded func() ([]byte, error)) {
	return recordingClauses(spell)
}

// ReplayedSpell writes back, clause by clause, the clauses RecordingSpell
// recorded in raw, for a display of the same diagram (animation.DisplayOf)
// asking in the same order; a display asking for more is an error.
func ReplayedSpell(raw []byte) (core.Spell, error) {
	return replayedClauses[core.Spell](raw, "proto.ReplayedSpell", "spelled")
}

// clauseFunc is a function giving a clause for a clause of a role, in a
// diagram recording a language: a spell.
type clauseFunc interface {
	~func(clause.And, core.Role, *core.Language) (clause.And, error)
}

// recordingClauses is f recording each clause it gives, in the order it is
// asked; recorded is what it gave so far.
func recordingClauses[F clauseFunc](f F) (recording F, recorded func() ([]byte, error)) {
	var clauses [][]core.FormulaDoc
	recording = func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		out, err := f(c, role, l)
		if err != nil {
			return clause.And{}, err
		}
		doc, err := core.FormulaDocOf(out)
		if err != nil {
			return clause.And{}, err
		}
		clauses = append(clauses, doc)
		return out, nil
	}
	return recording, func() ([]byte, error) { return json.Marshal(clauses) }
}

// replayedClauses gives, clause by clause, the clauses recordingClauses
// recorded in raw, which done names; asking for more is an error, named by
// who.
func replayedClauses[F clauseFunc](raw []byte, who, done string) (F, error) {
	var clauses [][]core.FormulaDoc
	if err := json.Unmarshal(raw, &clauses); err != nil {
		return nil, fmt.Errorf("%s: %w", who, err)
	}
	next := 0
	return func(clause.And, core.Role, *core.Language) (clause.And, error) {
		if next >= len(clauses) {
			return clause.And{}, fmt.Errorf("%s: %d clauses %s, but more asked", who, len(clauses), done)
		}
		next++
		return core.FormulaOfDocs(clauses[next-1])
	}, nil
}
