// Package protoserver is the server side of the animation sessions' remote API
// (package proto): Service answers each proto.Request with a proto.Response,
// keeping the sessions it opened.
package protoserver

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/proto"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/toolmsg"
)

// entry is one live session with its origin label.
type entry struct {
	id      string
	path    string
	session *animation.Session
	// display is how the text and the view show the clauses of the
	// session's diagram (animation.DisplayOf).
	display *animation.Display
	// cleanup runs when the session is removed, after its suggester.
	cleanup func()
}

// Service holds the in-memory animation sessions and maps protocol requests to
// engine operations. A single mutex serializes Handle calls, so it is safe for
// concurrent connections; a web server can reuse Handle verbatim.
type Service struct {
	mu       sync.Mutex
	sessions map[string]*entry
	order    []string // session ids in creation order, for stable listing
	nextID   int
	version  string
	debug    bool
	// suggesters builds, per new session, what its value prompts ask;
	// animation.NoSuggesters when the daemon has no checker.
	suggesters animation.SuggesterFactory
	// checkers builds the suggesters of a session that names its own
	// checker; nil when the service takes none.
	checkers CheckerSuggesters
	// lift reads the markers of a new session's diagram.
	lift coreio.Lift
	// spell writes a session's clauses back for display.
	spell core.Spell
	// environmentCheck refuses a replay whose report was made in an
	// environment the suggesters do not walk.
	environmentCheck EnvironmentCheck
}

// CheckerSuggesters builds the suggesters of a session from the checker it
// names (proto.Request.Checker), as JSON.
type CheckerSuggesters func(checker json.RawMessage) (animation.SuggesterFactory, error)

// WithCheckers makes s take the checker a new session names, its
// suggesters built by of; a session naming none suggests with s's own.
// It answers s.
func (s *Service) WithCheckers(of CheckerSuggesters) *Service {
	s.checkers = of
	return s
}

// EnvironmentCheck refuses, before a replay walks, a path whose report's
// environment (nil when the report has none) is not the one the daemon's
// checker walks: the daemon's checker is fixed when it starts, and its
// suggestions after the path would otherwise not be what csdfirbmc saw there.
type EnvironmentCheck func(*animation.Environment) error

// AnyEnvironment is the EnvironmentCheck of a daemon whose sessions suggest
// nothing, for which every environment is alike.
func AnyEnvironment(*animation.Environment) error { return nil }

// NewService returns a Service that reports the given version. When debug is false, errors are
// surfaced as their deepest (prefix-free) message; when true, the full wrapped
// chain is surfaced. environmentCheck refuses a replay of a report made in
// another environment; AnyEnvironment refuses none. suggesters builds the
// suggester of every session, whose value prompts then suggest values and
// accept statevar picks; animation.NoSuggesters when the daemon has no
// checker. lift reads the markers of a new session's diagram
// (docs/NO_BUILTIN_SYNTAX.md); coreio.NoLift when the daemon has no glue.
// spell writes its clauses back for display (Display); core.AsWritten shows
// them as written.
func NewService(version string, debug bool, environmentCheck EnvironmentCheck, suggesters animation.SuggesterFactory, lift coreio.Lift, spell core.Spell) *Service {
	return &Service{
		sessions:         map[string]*entry{},
		version:          version,
		debug:            debug,
		environmentCheck: environmentCheck,
		suggesters:       suggesters,
		lift:             lift,
		spell:            spell,
	}
}

// Handle dispatches one request and returns its response.
func (s *Service) Handle(req proto.Request) proto.Response {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch req.Command {
	case proto.CommandSessionNew:
		return s.handleSessionNew(req)
	case proto.CommandSessionList:
		return s.handleSessionList()
	case proto.CommandSessionRm:
		return s.handleSessionRm(req)
	case proto.CommandRead:
		return s.handleRead(req)
	case proto.CommandSelect:
		return s.handleSelect(req)
	case proto.CommandStatevar:
		return s.handleStatevar(req)
	case proto.CommandTrace:
		return s.handleTrace(req)
	case proto.CommandHistory:
		return s.handleHistory(req)
	case proto.CommandJump:
		return s.handleJump(req)
	case proto.CommandEnd:
		return s.handleEnd(req)
	case proto.CommandBack:
		return s.handleBack(req)
	case proto.CommandReplay:
		return s.handleReplay(req)
	case proto.CommandSuggest:
		return s.handleSuggest(req)
	case proto.CommandServerVersion:
		return s.handleServerVersion()
	default:
		return errorResponse(fmt.Sprintf("unknown command %q", req.Command))
	}
}

func (s *Service) handleSessionNew(req proto.Request) proto.Response {
	diagram, warnings, err := s.diagramOf(req)
	if err != nil {
		return s.errorFromErr(err)
	}
	suggesters := s.suggesters
	if len(req.Checker) > 0 {
		if s.checkers == nil {
			return errorResponse("this service takes no checker of a session; it suggests with its own")
		}
		if suggesters, err = s.checkers(req.Checker); err != nil {
			return s.errorFromErr(err)
		}
	}
	spell := s.spell
	if len(req.Spelled) > 0 {
		if spell, err = proto.ReplayedSpell(req.Spelled); err != nil {
			return s.errorFromErr(err)
		}
	}
	display, err := animation.DisplayOf(diagram, spell)
	if err != nil {
		return s.errorFromErr(err)
	}
	sg, cleanup, err := suggesters(diagram)
	if err != nil {
		return s.errorFromErr(err)
	}
	session, err := animation.NewSession(diagram, sg)
	if err != nil {
		cleanup()
		return s.errorFromErr(err)
	}
	e := &entry{path: req.Path, session: session, display: display, cleanup: cleanup}
	s.nextID++
	e.id = strconv.Itoa(s.nextID)
	s.sessions[e.id] = e
	s.order = append(s.order, e.id)
	return proto.Response{OK: true, Session: e.id, Output: e.id + "\n", Data: mustData(proto.SessionRef{Session: e.id}), Warnings: warningLines(warnings)}
}

// diagramOf is the diagram a session_new asks to explore: Content read
// from Path, its
// clauses those Lifted gives, else lifted by s's lift.
func (s *Service) diagramOf(req proto.Request) (*core.Diagram, []core.Warning, error) {
	if len(req.Lifted) > 0 {
		lift, err := proto.ReplayedLift(req.Lifted)
		if err != nil {
			return nil, nil, err
		}
		return animation.ReadDiagram(req.Path, bytes.NewReader(req.Content), coreio.SourcesIncluder(req.Includes), lift)
	}
	return animation.ReadDiagram(req.Path, bytes.NewReader(req.Content), coreio.SourcesIncluder(req.Includes), s.lift)
}

func (s *Service) handleSessionList() proto.Response {
	infos := make([]proto.SessionInfo, 0, len(s.order))
	var buf bytes.Buffer
	if len(s.order) > 0 {
		w := csv.NewWriter(&buf)
		w.Comma = '\t'
		_ = w.Write([]string{"ID", "MODE", "STATE", "PATH"})
		for _, id := range s.order {
			info := sessionInfo(s.sessions[id])
			infos = append(infos, info)
			_ = w.Write([]string{info.Session, info.Mode, info.StateName, info.Path})
		}
		w.Flush()
	}
	return proto.Response{OK: true, Output: buf.String(), Data: mustData(proto.SessionListData{Sessions: infos})}
}

func (s *Service) handleSessionRm(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	delete(s.sessions, e.id)
	s.order = removeString(s.order, e.id)
	e.cleanup()
	return proto.Response{OK: true, Session: e.id, Output: "removed " + e.id + "\n", Data: mustData(proto.SessionRef{Session: e.id})}
}

func (s *Service) handleSelect(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if req.Index == nil {
		// No index: show the current position (the selectable transitions).
		return viewResponse(e)
	}
	if err := e.session.Select(*req.Index); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

func (s *Service) handleStatevar(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if e.session.Mode() != animation.ModeValues {
		return errorResponse("not awaiting values; select a transition first")
	}
	values := req.Values
	if req.Pick != nil {
		suggestions, err := e.session.Suggest()
		if errors.Is(err, animation.ErrNoSuggester) {
			return errorResponse("the daemon has no checker to pick a suggestion from; start csdfrepld with -checks and -evaluator or -evaluator-module")
		}
		if err != nil {
			return s.errorFromErr(err)
		}
		picked, _, err := animation.PickSuggestion("#"+strconv.Itoa(*req.Pick), suggestions)
		if err != nil {
			return s.errorFromErr(err)
		}
		values = picked
	}
	if _, err := e.session.EnterValues(values); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

func (s *Service) handleTrace(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	trace := e.session.Trace()
	var buf bytes.Buffer
	animation.RenderTrace(&buf, trace)
	return proto.Response{OK: true, Session: e.id, Output: buf.String(), Data: mustData(proto.TraceData{Trace: trace})}
}

func (s *Service) handleHistory(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	history := e.session.History()
	var buf bytes.Buffer
	animation.RenderHistory(&buf, history)
	return proto.Response{OK: true, Session: e.id, Output: buf.String(), Data: mustData(proto.HistoryData{History: history})}
}

func (s *Service) handleJump(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if req.Index == nil {
		return errorResponse("jump requires a history index")
	}
	if err := e.session.Jump(*req.Index); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

// handleEnd takes an end edge from the current state: the run ends there.
func (s *Service) handleEnd(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if req.Index == nil {
		return errorResponse("end requires an end edge index")
	}
	if err := e.session.End(*req.Index); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

// handleBack drops the pending transition and returns to the state last
// explored, as an interrupt at csdfrepl's value prompt does.
func (s *Service) handleBack(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if err := e.session.Back(); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

// handleReplay walks a fresh session along the recorded path and shows where
// it got to. A step that cannot be taken is an error, and the session is left
// at the last state reached, so the user can look at it.
func (s *Service) handleReplay(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if req.Replay == nil {
		return errorResponse("replay requires a recorded path")
	}
	if err := s.environmentCheck(req.Environment); err != nil {
		return s.errorFromErr(err)
	}
	if err := e.session.Replay(*req.Replay); err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

// handleSuggest asks the checker what the transition of the index admits
// from the current state, without selecting it.
func (s *Service) handleSuggest(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	if req.Index == nil {
		return errorResponse("suggest requires a transition index")
	}
	suggestions, err := e.session.SuggestEdge(*req.Index)
	if err != nil {
		return s.errorFromErr(err)
	}
	return proto.Response{OK: true, Session: e.id, Data: mustData(proto.SuggestData{Suggestions: suggestions})}
}

// handleRead resolves the session and renders its current position.
func (s *Service) handleRead(req proto.Request) proto.Response {
	e, err := s.resolve(req.Session)
	if err != nil {
		return s.errorFromErr(err)
	}
	return viewResponse(e)
}

func (s *Service) handleServerVersion() proto.Response {
	return proto.Response{OK: true, Output: s.version + "\n", Data: mustData(proto.VersionData{Version: s.version})}
}

// resolve returns the requested session, or the single session when id is empty.
func (s *Service) resolve(id string) (*entry, error) {
	if id == "" {
		switch len(s.sessions) {
		case 0:
			return nil, errors.New("no sessions")
		case 1:
			return s.sessions[s.order[len(s.order)-1]], nil
		default:
			return nil, errors.New("multiple sessions; specify -s")
		}
	}
	e, ok := s.sessions[id]
	if !ok {
		return nil, fmt.Errorf("no such session: %q", id)
	}
	return e, nil
}

func viewResponse(e *entry) proto.Response {
	sess := e.session
	var buf bytes.Buffer
	view := proto.View{}
	if sess.Mode() == animation.ModeValues {
		pending := sess.Pending()
		animation.RenderStateValuePrompt(&buf, sess.Diagram(), e.display, pending)
		view.Mode = "values"
		guardLines, postFrame := e.display.Pending(pending)
		view.Pending = &proto.Pending{Previous: pending.Prev, Group: pending.Target, Guard: animation.ClauseText(pending.Guard), GuardLines: guardLines, Post: animation.ClauseText(pending.Post), PostFrame: postFrame, Edge: pending.Edge, Determined: animation.Determined(pending)}
		for _, name := range pending.Target.Vars {
			if f, ok := animation.Family(sess.Diagram(), name); ok {
				view.Pending.Families = append(view.Pending.Families, name)
				view.Pending.Shapes = append(view.Pending.Shapes, shapeOf(f))
			}
		}
		suggestions, err := sess.Suggest()
		switch {
		case errors.Is(err, animation.ErrNoSuggester):
		case err != nil:
			animation.RenderError(&buf, err.Error())
			view.Pending.SuggestError = err.Error()
		default:
			animation.RenderSuggestions(&buf, suggestions)
			view.Pending.Suggestions = suggestions
		}
	} else if sess.Mode() == animation.ModeEnded {
		current, _ := sess.Current()
		animation.RenderEnded(&buf, current)
		view.Mode = "ended"
		view.State = &current
		view.Families = familiesOf(sess.Diagram(), current)
	} else {
		current, _ := sess.Current()
		animation.RenderState(&buf, sess.Diagram(), e.display, current)
		view.Mode = "command"
		view.State = &current
		view.Families = familiesOf(sess.Diagram(), current)
		view.Transitions = transitionsOf(sess, e.display)
		view.Ends = endsOf(sess)
	}
	return proto.Response{OK: true, Session: e.id, Output: buf.String(), Data: mustData(view)}
}

func eventFields(e core.Event) []proto.EventField {
	var out []proto.EventField
	for _, f := range e.Fields {
		out = append(out, proto.EventField{Dir: f.Dir(), Name: f.Name})
	}
	return out
}

// transitionsOf are the transitions sess offers, the lines of their clauses
// as display shows them.
func transitionsOf(sess *animation.Session, display *animation.Display) []proto.Transition {
	current, _ := sess.Current()
	edges := sess.Transitions()
	out := make([]proto.Transition, len(edges))
	for i, edge := range edges {
		shown := display.Edge(current.ID, i)
		out[i] = proto.Transition{
			Index:      i,
			Event:      edge.Event.Label(),
			Channel:    edge.Event.Channel,
			Fields:     eventFields(edge.Event),
			Dst:        edge.Dst,
			DstName:    animation.StateName(sess.Diagram(), edge.Dst),
			Guard:      animation.ClauseText(edge.Guard),
			GuardLines: shown.GuardLines,
			Post:       animation.ClauseText(edge.Post),
			PostFrame:  shown.PostFrame,
			Drawn:      core.PositionDocsOf(edge.Drawn),
			Moves:      movesOf(sess.Diagram(), edge),
		}
	}
	return out
}

// movesOf are the local edges edge of d is made of, each named by the block
// that draws its family in the mode edge leaves.
func movesOf(d *core.Diagram, edge core.Edge) []proto.Move {
	var out []proto.Move
	for _, m := range edge.Moves {
		f, _ := animation.Family(d, m.Map)
		block := f.Blocks[edge.Src]
		out = append(out, proto.Move{Map: m.Map, Block: block, LocalEdge: m.Edge, Src: m.Src, Dst: m.Dst, Parallel: m.Parallel, Kind: kindNames[m.Kind]})
	}
	return out
}

// familiesOf are where the instances of each family of d are in state.
// shapeOf is how an instance of f is written.
func shapeOf(f core.FamilyStates) proto.InstanceShape {
	out := proto.InstanceShape{Map: f.Map, States: []proto.LocalShape{}}
	if !f.KeyType.IsZero() {
		out.KeyType = f.KeyType.String()
	}
	for _, st := range f.States {
		if st == f.Init {
			continue
		}
		name := st
		if l, ok := f.Labels[st]; ok && l != "" {
			name = l
		}
		local := proto.LocalShape{State: st, Name: name}
		for _, v := range f.Vars[st] {
			field := proto.Field{Name: v}
			if typ, ok := f.Types[v]; ok && !typ.IsZero() {
				field.Type = typ.String()
			}
			local.Fields = append(local.Fields, field)
		}
		out.States = append(out.States, local)
	}
	return out
}

func familiesOf(d *core.Diagram, state animation.State) []proto.FamilyView {
	var out []proto.FamilyView
	for _, v := range state.Values {
		if f, ok := animation.Family(d, v.Name); ok {
			out = append(out, proto.FamilyView{Map: f.Map, Block: f.Blocks[state.ID], Instances: animation.Instances(v.Value), Labels: f.Labels})
		}
	}
	return out
}

// kindNames are the names proto.Move.Kind gives the kinds of a move.
var kindNames = map[core.MoveKind]string{core.Stay: "stay", core.Creation: "creation", core.Deletion: "deletion"}

// endsOf are the end edges sess offers.
func endsOf(sess *animation.Session) []proto.End {
	out := make([]proto.End, len(sess.Ends()))
	for i := range out {
		out[i] = proto.End{Index: i}
	}
	return out
}

func sessionInfo(e *entry) proto.SessionInfo {
	info := proto.SessionInfo{Session: e.id, Path: e.path}
	if e.session.Mode() == animation.ModeValues {
		target := e.session.Pending().Target
		info.Mode = "values"
		info.StateID = target.ID
		info.StateName = target.Name
	} else {
		current, _ := e.session.Current()
		info.Mode = "command"
		if e.session.Mode() == animation.ModeEnded {
			info.Mode = "ended"
		}
		info.StateID = current.ID
		info.StateName = current.Name
	}
	return info
}

func errorResponse(message string) proto.Response {
	return proto.Response{OK: false, Error: message}
}

// errorFromErr surfaces err with the deepest (prefix-free) message by default,
// or the full wrapped chain when the service is in debug mode.
func (s *Service) errorFromErr(err error) proto.Response {
	resp := errorResponse(toolmsg.Message(err, s.debug))
	var refused *animation.RefusedValuesError
	switch {
	case errors.As(err, &refused):
		resp.Code = proto.ErrorCodeRefusedValues
		resp.Args = map[string]string{"reason": refused.Reason}
		if refused.Code != "" {
			resp.Code = refused.Code
			for k, v := range refused.Args {
				resp.Args[k] = v
			}
		}
	case errors.Is(err, animation.ErrIndexOutOfRange):
		resp.Code = proto.ErrorCodeIndexOutOfRange
	case errors.Is(err, animation.ErrEnded):
		resp.Code = proto.ErrorCodeEnded
	case errors.Is(err, animation.ErrNoSuggester):
		resp.Code = proto.ErrorCodeNoChecker
	}
	return resp
}

func removeString(items []string, target string) []string {
	out := items[:0]
	for _, item := range items {
		if item != target {
			out = append(out, item)
		}
	}
	return out
}

// warningLines are warnings as the client prints them, nil for none.
func warningLines(warnings []core.Warning) []string {
	var lines []string
	for _, w := range warnings {
		lines = append(lines, w.String())
	}
	return lines
}

// HandleJSON answers one request, as JSON, with the response, as JSON: the
// whole of a transport that carries the requests as text, such as a browser
// calling the service compiled to WebAssembly or an HTTP handler. A request
// that is no JSON is answered with an error.
func HandleJSON(s *Service, source io.Reader) []byte {
	var req proto.Request
	resp := errorResponse("")
	if request, err := io.ReadAll(source); err != nil {
		resp.Error = "the request cannot be read: " + err.Error()
	} else if err := json.Unmarshal(request, &req); err != nil {
		resp.Error = "the request is no JSON: " + err.Error()
	} else {
		resp = s.Handle(req)
	}
	encoded, err := json.Marshal(resp)
	if err != nil {
		return []byte(`{"ok":false,"error":"cannot encode the response"}`)
	}
	return encoded
}

func mustData(v any) json.RawMessage {
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return encoded
}
