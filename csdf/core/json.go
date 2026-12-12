package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"
	"github.com/Kuniwak/puml-parallel/v14/csdf/optmap"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// DiagramJSONVersion is the version of the shape DiagramDoc writes; a
// reader refuses another.
const DiagramJSONVersion = 8

// DiagramDoc is a diagram in JSON, for a program such as csdfirbmc: its
// states in order, the labels of those labelled apart from their IDs, and
// the variables of every state with their types (an empty list for one
// with none); the channels it declares, each with the types of its fields;
// the start state, its post and the positions the start edge was drawn at;
// the edges; the
// end edges; the assume notes; and, for a promoted diagram, the family of
// each map (FamilyDoc), none for another. Every clause is a list of its
// conjuncts (FormulaDoc), and a type is written as types.Parse reads it.
// Version 2 added the families; version 3, the key of each and the
// declared types; version 4, the line of each end edge, which has no
// guard; version 5, the positions each edge, end edge and the start edge
// was drawn at (PositionDoc) in place of their lines and origins; version 6,
// the post mode, and the apply conjunct of a post in next-state-func mode;
// version 7, what the diagram held but its document dropped: the
// diagram's own observation, the blocks and labels of each family, and the
// hint of each ∃, so that a diagram read back from its document is the
// diagram; version 8, the hints of each edge and of the start edge
// (HintsDoc) in place of the apply conjunct, a post in next-state-func
// mode being the edge's atom (docs/NEXT_STATE_FUNCTIONS.md, No internal
// form).
type DiagramDoc struct {
	Version int `json:"version"`
	// PostMode is how the diagram's posts read, predicate or
	// next-state-func, always written (Diagram.PostMode).
	PostMode string              `json:"post_mode"`
	Name     string              `json:"name"`
	States   []string            `json:"states"`
	Labels   map[string]string   `json:"labels"`
	Vars     map[string][]VarDoc `json:"vars"`
	Channels map[string][]string `json:"channels"`
	Init     string              `json:"init"`
	InitPost []FormulaDoc        `json:"init_post"`
	// InitHints are the hints of the start edge, left out when it holds
	// none, as Hints of an edge are.
	InitHints *HintsDoc       `json:"init_hints,omitempty"`
	InitDrawn []PositionDoc   `json:"init_drawn"`
	Edges     []EdgeDoc       `json:"edges"`
	Ends      []EndDoc        `json:"ends"`
	Assumes   []AssumptionDoc `json:"assumes"`
	Families  []FamilyDoc     `json:"families"`
	// Observes is the diagram's observation, as FamilyDoc.Observes is a
	// family's, left out when it declares none (Diagram.Observes).
	Observes *[]ObservableDoc `json:"observes,omitempty"`
	// Language is the language the diagram records, left out when it
	// records none (Diagram.Language).
	Language *Language `json:"language,omitempty"`
	// Annotations are the diagram's (Diagram.Annotations), left out when
	// it has none.
	Annotations map[string]json.RawMessage `json:"annotations,omitempty"`
}

// FamilyDoc is the family of the map Map (FamilyStates): the ID
// parameter Key and KeyType, the type of the IDs that key the map, its
// local states in order, the start state among them, which is absence, and
// the variables of every local state with their types, an instance's
// fields there (an empty list for one with none); the alias of its block
// in each state of the diagram it is written in, and the labels of the
// local states labelled apart from their IDs, both outside the meaning as
// the diagram's labels are; and, when its local diagram declares one, its
// observation (Observes), none when everything is observed.
type FamilyDoc struct {
	Map      string              `json:"map"`
	Key      string              `json:"key"`
	KeyType  string              `json:"key_type"`
	Init     string              `json:"init"`
	States   []string            `json:"states"`
	Vars     map[string][]VarDoc `json:"vars"`
	Blocks   map[string]string   `json:"blocks"`
	Labels   map[string]string   `json:"labels"`
	Observes *[]ObservableDoc    `json:"observes,omitempty"`
}

// ObservableDoc is one declaration of an observation (Observable): a view,
// {"view": NAME, "states": [STATE, ...]}, or a state variable, {"var":
// NAME}.
type ObservableDoc struct {
	View   string
	States []string
	Var    string
}

// IsView says whether d declares a view, as Observable.IsView says of
// the observable it is; else it declares a state variable.
func (d ObservableDoc) IsView() bool { return d.View != "" }

func (d ObservableDoc) MarshalJSON() ([]byte, error) {
	if d.IsView() {
		return json.Marshal(struct {
			View   string   `json:"view"`
			States []string `json:"states"`
		}{d.View, append([]string{}, d.States...)})
	}
	return json.Marshal(struct {
		Var string `json:"var"`
	}{d.Var})
}

func (d *ObservableDoc) UnmarshalJSON(b []byte) error {
	var v struct {
		View   *string  `json:"view"`
		States []string `json:"states"`
		Var    *string  `json:"var"`
	}
	if err := jsonstrict.Decode(b, &v); err != nil {
		return fmt.Errorf("an observable: %w", err)
	}
	switch {
	case v.View != nil && v.Var == nil && v.States != nil:
		*d = ObservableDoc{View: *v.View, States: v.States}
	case v.Var != nil && v.View == nil && v.States == nil:
		*d = ObservableDoc{Var: *v.Var}
	default:
		return fmt.Errorf("an observable %s is neither {\"view\", \"states\"} nor {\"var\"}", b)
	}
	return nil
}

// observableDocs are the declarations of o; none for no observation.
func observableDocs(o *Observation) *[]ObservableDoc {
	if o == nil {
		return nil
	}
	out := []ObservableDoc{}
	for _, d := range o.Observables {
		if d.IsView() {
			out = append(out, ObservableDoc{View: d.Name, States: d.States})
		} else {
			out = append(out, ObservableDoc{Var: d.Name})
		}
	}
	return &out
}

// observationOf is the observation docs declare; nil for none.
func observationOf(docs *[]ObservableDoc) *Observation {
	if docs == nil {
		return nil
	}
	o := &Observation{}
	for _, d := range *docs {
		if d.IsView() {
			o.Observables = append(o.Observables, Observable{Name: d.View, States: append([]string{}, d.States...)})
		} else {
			o.Observables = append(o.Observables, Observable{Name: d.Var})
		}
	}
	return o
}

// VarDoc is a state variable and its type.
type VarDoc struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// varDocs are vars with their types in ts, each of which has one.
func varDocs(vars []string, ts map[string]types.Type) ([]VarDoc, error) {
	out := []VarDoc{}
	for _, v := range vars {
		t, ok := ts[v]
		if !ok {
			return nil, fmt.Errorf("the variable %s has no type", v)
		}
		out = append(out, VarDoc{Name: v, Type: t.String()})
	}
	return out, nil
}

// readVars reads docs into the variables of s in vars and their types in
// ts; a variable of two types is an error.
func readVars(s string, docs []VarDoc, vars map[string][]string, ts map[string]types.Type) error {
	for _, vd := range docs {
		t, err := types.Parse(vd.Type)
		if err != nil {
			return fmt.Errorf("the variable %s of %s: %w", vd.Name, s, err)
		}
		if err := DeclareType(ts, vd.Name, t); err != nil {
			return err
		}
		vars[s] = append(vars[s], vd.Name)
	}
	return nil
}

// EdgeDoc is an edge: its event as its channel and its fields in order,
// its guard and post, and its line; and, for an edge of a promoted diagram
// made of local edges, their origins, left out for any other edge. Label is derived from the channel and
// the fields (Event.Label) for a reader of the JSON; a reader in Go refuses
// one that is not.
type EdgeDoc struct {
	Src     string       `json:"src"`
	Dst     string       `json:"dst"`
	Channel string       `json:"channel"`
	Fields  []FieldDoc   `json:"fields"`
	Label   string       `json:"label"`
	Guard   []FormulaDoc `json:"guard"`
	Post    []FormulaDoc `json:"post"`
	// Hints are the hints on the post, left out when it holds none
	// (Edge.Hints).
	Hints *HintsDoc     `json:"hints,omitempty"`
	Drawn []PositionDoc `json:"drawn"`
}

// HintsDoc are the hints on an edge's post (Hints), each list empty when
// it holds none.
type HintsDoc struct {
	Unchanged []string      `json:"unchanged"`
	Copies    []HintCopyDoc `json:"copies"`
	Reads     []HintReadDoc `json:"reads"`
}

// HintCopyDoc says To after the step is From before it (HintCopy).
type HintCopyDoc struct {
	To   string `json:"to"`
	From string `json:"from"`
}

// HintReadDoc says the state variable Key after the step reads the holes
// Holes only (HintRead).
type HintReadDoc struct {
	Key   string   `json:"key"`
	Holes []string `json:"holes"`
}

// hintsDoc is h as a HintsDoc, nil when it holds none.
func hintsDoc(h Hints) *HintsDoc {
	if h.IsEmpty() {
		return nil
	}
	doc := HintsDoc{Unchanged: append([]string{}, h.Unchanged...), Copies: []HintCopyDoc{}, Reads: []HintReadDoc{}}
	for _, c := range h.Copies {
		doc.Copies = append(doc.Copies, HintCopyDoc{To: c.To, From: c.From})
	}
	for _, rd := range h.Reads {
		doc.Reads = append(doc.Reads, HintReadDoc{Key: rd.Key, Holes: append([]string{}, rd.Holes...)})
	}
	return &doc
}

// hints are the hints doc says, none when doc is nil.
func (doc *HintsDoc) hints() Hints {
	var h Hints
	if doc == nil {
		return h
	}
	h.Unchanged = append(h.Unchanged, doc.Unchanged...)
	for _, c := range doc.Copies {
		h.Copies = append(h.Copies, HintCopy{To: c.To, From: c.From})
	}
	for _, rd := range doc.Reads {
		h.Reads = append(h.Reads, HintRead{Key: rd.Key, Holes: append([]string(nil), rd.Holes...)})
	}
	return h
}

// PositionDoc is where a reader read an edge (Position): the file, as it
// was given, and the line there.
type PositionDoc struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// FieldDoc is a field of an event, its direction as Field.Dir writes it.
type FieldDoc struct {
	Dir  string `json:"dir"`
	Name string `json:"name"`
}

// EndDoc is an end edge, Drawn the positions it was drawn at (End). It has
// no guard (docs/CLAUSE_DESIGN.md).
type EndDoc struct {
	Src   string        `json:"src"`
	Drawn []PositionDoc `json:"drawn"`
}

// PositionDocsOf are drawn as PositionDocs, [] for none, as a document
// writes them.
func PositionDocsOf(drawn []Position) []PositionDoc {
	out := make([]PositionDoc, len(drawn))
	for i, p := range drawn {
		out[i] = PositionDoc(p)
	}
	return out
}

// PositionsOf are the Positions docs write, nil for none: the inverse of
// PositionDocsOf.
func PositionsOf(docs []PositionDoc) []Position {
	var out []Position
	for _, p := range docs {
		out = append(out, Position(p))
	}
	return out
}

// AssumptionDoc is an assume note.
type AssumptionDoc struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// FormulaDoc is one conjunct of a clause, a tagged union written with
// "kind" "atom", "builtin", "exists" or "any_value" beside the fields of that
// kind: exactly one of its fields is set.
type FormulaDoc struct {
	Atom     *AtomDoc
	Builtin  *BuiltinDoc
	Exists   *ExistsDoc
	AnyValue *AnyValueDoc
	Promote  *PromoteDoc
}

// PromoteDoc is a next-state term of promotion (clause.Promote), its kind
// its op: Body its local next-state function, empty for a removal or an
// omitted local post; Map and Key the entry written; Source and Target the
// local states its op carries; Locals the local names it binds in Body.
type PromoteDoc struct {
	Op     clause.PromoteOp `json:"-"`
	Body   []FormulaDoc     `json:"body"`
	Map    TermDoc          `json:"map"`
	Key    TermDoc          `json:"key"`
	Source string           `json:"source,omitempty"`
	Target string           `json:"target,omitempty"`
	Locals []string         `json:"locals"`
}

// AnyValueDoc is an any_value: the variable after the step Var takes any value of
// the type Type.
type AnyValueDoc struct {
	Var  TermDoc `json:"var"`
	Type string  `json:"type"`
}

// AtomDoc is an atom: Pieces its text as the atom holds it (clause.Pieces),
// Holes the argument each hole reads and Args the terms the arguments stand
// for (clause.Wire). These are the atom. Text, Primed and Function are a view
// derived from them for a program that hands atoms to a glue, such as
// csdfirbmc: the text as the glue receives it and which arguments are values
// after the step (clause.AtomWire), and the name of the environment
// function the atom denotes (clause.FunctionOf). A reader of the JSON in Go
// ignores them. Hints are the hint of each hole (clause.Hole), none when no
// hole has one; they carry no meaning.
type AtomDoc struct {
	Pieces   []string  `json:"pieces"`
	Holes    []int     `json:"holes"`
	Hints    []string  `json:"hints,omitempty"`
	Args     []TermDoc `json:"args"`
	Text     []string  `json:"text"`
	Primed   []bool    `json:"primed"`
	Function string    `json:"function"`
}

// BuiltinDoc is a builtin: its op, its terms, and the states of @at, its
// one state as state and two or more as states, so that a document of @at
// over one state reads as it always has.
type BuiltinDoc struct {
	Op     string    `json:"op"`
	Args   []TermDoc `json:"args"`
	State  *string   `json:"state,omitempty"`
	States []string  `json:"states,omitempty"`
	// Function and Inputs, of @inputs only: the input function and how
	// many of Args, from the first, are its inputs.
	Function string `json:"function,omitempty"`
	Inputs   *int   `json:"inputs,omitempty"`
}

func builtinDoc(b clause.Builtin) *BuiltinDoc {
	doc := &BuiltinDoc{Op: string(b.Op), Args: termDocs(b.Args), Function: b.Function}
	if b.Op == clause.OpInputs {
		doc.Inputs = &b.Inputs
	}
	switch len(b.States) {
	case 0:
	case 1:
		doc.State = &b.States[0]
	default:
		doc.States = slices.Clone(b.States)
	}
	return doc
}

// states are the states doc names: its one state, or its two or more
// states; each form is held to its own count, so that one diagram has one
// document.
func (doc BuiltinDoc) states() ([]string, error) {
	switch {
	case doc.State != nil && doc.States != nil:
		return nil, fmt.Errorf("a builtin with both a state and states: %s and %s", *doc.State, strings.Join(doc.States, ", "))
	case doc.State != nil:
		if *doc.State == "" {
			return nil, fmt.Errorf("a builtin whose state is empty")
		}
		return []string{*doc.State}, nil
	case doc.States != nil && len(doc.States) < 2:
		return nil, fmt.Errorf("a builtin with states of %d, not 2 or more", len(doc.States))
	}
	return slices.Clone(doc.States), nil
}

// ExistsDoc is ∃: the type it ranges over, and its body, where the variable
// it binds is the bound index 0. Hint is the name the clause gave that
// variable (clause.Exists), left out when it gave none; like the hints of
// an atom's holes, it carries no meaning.
type ExistsDoc struct {
	Hint string       `json:"hint,omitempty"`
	Type string       `json:"type"`
	Body []FormulaDoc `json:"body"`
}

// TermDoc is a term, a tagged union written with "kind" "free", "bound",
// "index", "field", "app" or "lit" beside the fields of that kind: exactly
// one of its fields is set.
type TermDoc struct {
	Free  *FreeDoc
	Bound *BoundDoc
	Index *IndexDoc
	Field *FieldTermDoc
	App   *AppDoc
	Lit   *LitDoc
}

// LitDoc is a literal: Value is the JSON value it is, in its canonical
// text (clause.Lit). A reader keeps a float apart from an integer, as the
// text does by a point or an exponent.
type LitDoc struct {
	Value json.RawMessage `json:"value"`
}

// FreeDoc is a free variable, primed when it is the value after the step.
type FreeDoc struct {
	Name   string `json:"name"`
	Primed bool   `json:"primed,omitempty"`
}

// BoundDoc is a de Bruijn index: 0 is the nearest enclosing ∃.
type BoundDoc struct {
	Index int `json:"index"`
}

// IndexDoc is m[k].
type IndexDoc struct {
	Map TermDoc `json:"map"`
	Key TermDoc `json:"key"`
}

// FieldTermDoc is t.f.
type FieldTermDoc struct {
	Of   TermDoc `json:"of"`
	Name string  `json:"name"`
}

// AppDoc is f(t, …).
type AppDoc struct {
	Fn   string    `json:"fn"`
	Args []TermDoc `json:"args"`
}

// MarshalJSON writes f with its kind.
func (f FormulaDoc) MarshalJSON() ([]byte, error) { return marshalTagged("conjunct", f.variants()) }

// variants are the kinds of conjunct f may be, the one it is set.
func (f FormulaDoc) variants() []variant {
	variants := []variant{
		{"atom", f.Atom != nil, f.Atom}, {"builtin", f.Builtin != nil, f.Builtin}, {"exists", f.Exists != nil, f.Exists},
		{"any_value", f.AnyValue != nil, f.AnyValue},
	}
	for _, op := range clause.PromoteOps {
		variants = append(variants, variant{string(op), f.isPromote(op), f.Promote})
	}
	return variants
}

// isPromote says whether f is the next-state term op.
func (f FormulaDoc) isPromote(op clause.PromoteOp) bool {
	return f.Promote != nil && f.Promote.Op == op
}

// UnmarshalJSON reads a conjunct of the kind it names, with the fields of
// that kind only.
func (f *FormulaDoc) UnmarshalJSON(raw []byte) error {
	var a AtomDoc
	var b BuiltinDoc
	var e ExistsDoc
	var y AnyValueDoc
	var n PromoteDoc
	variants := []variant{{"atom", true, &a}, {"builtin", true, &b}, {"exists", true, &e}, {"any_value", true, &y}}
	for _, op := range clause.PromoteOps {
		variants = append(variants, variant{string(op), true, &n})
	}
	kind, err := unmarshalTagged(raw, "conjunct", variants)
	if err != nil {
		return err
	}
	*f = FormulaDoc{}
	switch kind {
	case "atom":
		f.Atom = &a
	case "builtin":
		f.Builtin = &b
	case "any_value":
		f.AnyValue = &y
	case "exists":
		f.Exists = &e
	default:
		n.Op = clause.PromoteOp(kind)
		f.Promote = &n
	}
	return nil
}

// MarshalJSON writes t with its kind.
func (t TermDoc) MarshalJSON() ([]byte, error) { return marshalTagged("term", t.variants()) }

// TermKind is the kind the diagram JSON writes t of ("free", "lit", ...).
func TermKind(t clause.Term) string { return kindOf(termDoc(t).variants()) }

// FormulaKind is the kind the diagram JSON writes the conjunct f of
// ("atom", "builtin", "any_value", ...), "" for a formula that is no
// conjunct.
func FormulaKind(f clause.Formula) string {
	var d FormulaDoc
	switch f := f.(type) {
	case clause.Atom:
		d.Atom = &AtomDoc{}
	case clause.Builtin:
		d.Builtin = &BuiltinDoc{}
	case clause.Exists:
		d.Exists = &ExistsDoc{}
	case clause.AnyValue:
		d.AnyValue = &AnyValueDoc{}
	case clause.Promote:
		d.Promote = &PromoteDoc{Op: f.Op}
	}
	return kindOf(d.variants())
}

// kindOf is the kind of the variant set, "" when none is.
func kindOf(variants []variant) string {
	for _, v := range variants {
		if v.set {
			return v.kind
		}
	}
	return ""
}

// variants are the kinds of term t may be, the one it is set.
func (t TermDoc) variants() []variant {
	return []variant{
		{"free", t.Free != nil, t.Free}, {"bound", t.Bound != nil, t.Bound}, {"index", t.Index != nil, t.Index},
		{"field", t.Field != nil, t.Field}, {"app", t.App != nil, t.App}, {"lit", t.Lit != nil, t.Lit},
	}
}

// UnmarshalJSON reads a term of the kind it names, with the fields of that
// kind only.
func (t *TermDoc) UnmarshalJSON(raw []byte) error {
	var fr FreeDoc
	var bd BoundDoc
	var ix IndexDoc
	var fd FieldTermDoc
	var ap AppDoc
	var lt LitDoc
	kind, err := unmarshalTagged(raw, "term", []variant{{"free", true, &fr}, {"bound", true, &bd}, {"index", true, &ix}, {"field", true, &fd}, {"app", true, &ap}, {"lit", true, &lt}})
	if err != nil {
		return err
	}
	*t = TermDoc{}
	switch kind {
	case "free":
		t.Free = &fr
	case "bound":
		t.Bound = &bd
	case "index":
		t.Index = &ix
	case "field":
		t.Field = &fd
	case "app":
		t.App = &ap
	case "lit":
		t.Lit = &lt
	default:
		return fmt.Errorf("a term of the kind %q, which no case reads", kind)
	}
	return nil
}

// variant is one kind of a tagged union: its name, whether it is the one
// set, and its fields (a pointer to them).
type variant struct {
	kind string
	set  bool
	v    any
}

// marshalTagged writes the one variant of a union of what (a word for
// errors) that is set: its fields, and "kind" its name.
func marshalTagged(what string, variants []variant) ([]byte, error) {
	var chosen *variant
	for i := range variants {
		if variants[i].set {
			if chosen != nil {
				return nil, fmt.Errorf("a %s is exactly one of %s; more than one is set", what, kindNames(variants))
			}
			chosen = &variants[i]
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("a %s is exactly one of %s; not one is set", what, kindNames(variants))
	}
	raw, err := json.Marshal(chosen.v)
	if err != nil {
		return nil, err
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	kind, err := json.Marshal(chosen.kind)
	if err != nil {
		return nil, err
	}
	fields["kind"] = kind
	return json.Marshal(fields)
}

// unmarshalTagged reads raw into the fields of the variant its "kind"
// names, refusing a key that variant has no field for, and returns the kind.
func unmarshalTagged(raw []byte, what string, variants []variant) (string, error) {
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return "", err
	}
	k, ok := fields["kind"]
	if !ok {
		return "", fmt.Errorf("%s has no kind", raw)
	}
	var kind string
	if err := json.Unmarshal(k, &kind); err != nil {
		return "", fmt.Errorf("the kind of %s: %w", raw, err)
	}
	delete(fields, "kind")
	for _, v := range variants {
		if v.kind != kind {
			continue
		}
		rest, err := json.Marshal(fields)
		if err != nil {
			return "", err
		}
		if err := jsonstrict.Decode(rest, v.v); err != nil {
			return "", fmt.Errorf("a %s of kind %s: %w", what, kind, err)
		}
		return kind, nil
	}
	return "", fmt.Errorf("the kind %q is none of %s", kind, kindNames(variants))
}

func kindNames(variants []variant) string {
	names := make([]string, len(variants))
	for i, v := range variants {
		names[i] = v.kind
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// compacted are annotations, each with no space but in its strings; nil
// for none.
func compacted(annotations map[string]json.RawMessage) map[string]json.RawMessage {
	out := optmap.NilIfEmpty(annotations)
	for k, raw := range out {
		var b bytes.Buffer
		if err := json.Compact(&b, raw); err != nil {
			panic(fmt.Sprintf("core: the annotation %s, decoded as JSON, does not compact: %v", k, err))
		}
		out[k] = b.Bytes()
	}
	return out
}

// MarshalDiagram is d as JSON (DiagramDoc). A diagram that is not well
// formed is an error.
func MarshalDiagram(d *Diagram) ([]byte, error) {
	doc, err := diagramDocOf(d)
	if err != nil {
		return nil, fmt.Errorf("core.MarshalDiagram: %w", err)
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("core.MarshalDiagram: %w", err)
	}
	return raw, nil
}

// ReadDiagramLenient reads the diagram of the JSON raw as ReadDiagram
// does, but passing over a key this release does not read, which a pass
// writing raw on writes as it is read.
func ReadDiagramLenient(raw []byte) (*Diagram, error) {
	var doc DiagramDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("core.ReadDiagramLenient: %w", err)
	}
	d, err := doc.Diagram()
	if err != nil {
		return nil, fmt.Errorf("core.ReadDiagramLenient: %w", err)
	}
	return d, nil
}

// ReadDiagram reads the diagram MarshalDiagram wrote from source. Another version,
// an unknown key, a conjunct or term of no kind it knows or with a key of
// another kind, a field of no direction, an atom whose pieces and holes do
// not fit, what a document derives (an edge's label, an atom's text,
// primed and function) other than what the rest makes, and a diagram that
// is not well formed are errors.
func ReadDiagram(source io.Reader) (*Diagram, error) {
	raw, err := io.ReadAll(source)
	if err != nil {
		return nil, fmt.Errorf("core.ReadDiagram: %w", err)
	}
	var doc DiagramDoc
	if err := jsonstrict.Decode(raw, &doc); err != nil {
		return nil, fmt.Errorf("core.ReadDiagram: %w", err)
	}
	d, err := doc.diagram()
	if err != nil {
		return nil, fmt.Errorf("core.ReadDiagram: %w", err)
	}
	return d, nil
}

// DiagramDocOf is d as a DiagramDoc. A diagram that is not well formed is
// an error.
func DiagramDocOf(d *Diagram) (DiagramDoc, error) {
	doc, err := diagramDocOf(d)
	if err != nil {
		return DiagramDoc{}, fmt.Errorf("core.DiagramDocOf: %w", err)
	}
	return doc, nil
}

func diagramDocOf(d *Diagram) (DiagramDoc, error) {
	if err := d.PostMode.Named(); err != nil {
		return DiagramDoc{}, err
	}
	if err := TypesDeclared(d); err != nil {
		return DiagramDoc{}, err
	}
	doc := DiagramDoc{
		Version: DiagramJSONVersion, PostMode: d.PostMode.String(), Name: d.Name, States: append([]string{}, d.States...),
		Labels: map[string]string{}, Vars: map[string][]VarDoc{}, Channels: map[string][]string{},
		Init: d.Init, InitHints: hintsDoc(d.InitHints), InitDrawn: PositionDocsOf(d.InitDrawn),
		Edges: []EdgeDoc{}, Ends: []EndDoc{}, Assumes: []AssumptionDoc{}, Families: []FamilyDoc{},
		Observes: observableDocs(d.Observes), Language: d.Language, Annotations: maps.Clone(d.Annotations),
	}
	var err error
	for _, f := range d.Families {
		if f.KeyType.IsZero() {
			return DiagramDoc{}, fmt.Errorf("the family of %s: its IDs have no type", f.Map)
		}
		fd := FamilyDoc{Map: f.Map, Key: f.Key, KeyType: f.KeyType.String(), Init: f.Init, States: append([]string{}, f.States...), Vars: map[string][]VarDoc{},
			Blocks: optmap.EmptyIfNil(f.Blocks), Labels: optmap.EmptyIfNil(f.Labels), Observes: observableDocs(f.Observes)}
		for _, s := range f.States {
			if fd.Vars[s], err = varDocs(f.Vars[s], f.Types); err != nil {
				return DiagramDoc{}, fmt.Errorf("the family of %s, at %s: %w", f.Map, s, err)
			}
		}
		doc.Families = append(doc.Families, fd)
	}
	for _, s := range d.States {
		if l, ok := d.Labels[s]; ok {
			doc.Labels[s] = l
		}
		if doc.Vars[s], err = varDocs(d.Vars[s], d.Types); err != nil {
			return DiagramDoc{}, err
		}
	}
	for c, ts := range d.Channels {
		doc.Channels[c] = []string{}
		for _, t := range ts {
			doc.Channels[c] = append(doc.Channels[c], t.String())
		}
	}
	if doc.InitPost, err = formulaDocsOf(d.InitPost); err != nil {
		return DiagramDoc{}, fmt.Errorf("the start edge: %w", err)
	}
	for _, e := range d.Edges {
		ed := EdgeDoc{Src: e.Src, Dst: e.Dst, Channel: e.Event.Channel, Fields: []FieldDoc{}, Label: e.Event.Label(), Hints: hintsDoc(e.Hints), Drawn: PositionDocsOf(e.Drawn)}
		for _, f := range e.Event.Fields {
			ed.Fields = append(ed.Fields, FieldDoc{Dir: f.Dir(), Name: f.Name})
		}
		if ed.Guard, err = formulaDocsOf(e.Guard); err != nil {
			return DiagramDoc{}, fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, ed.Label, err)
		}
		if ed.Post, err = formulaDocsOf(e.Post); err != nil {
			return DiagramDoc{}, fmt.Errorf("%s --> %s : %s: %w", e.Src, e.Dst, ed.Label, err)
		}
		doc.Edges = append(doc.Edges, ed)
	}
	for _, e := range d.Ends {
		doc.Ends = append(doc.Ends, EndDoc{Src: e.Src, Drawn: PositionDocsOf(e.Drawn)})
	}
	for _, a := range d.Assumes {
		doc.Assumes = append(doc.Assumes, AssumptionDoc{ID: a.ID, Text: a.Text})
	}
	return doc, nil
}

// Diagram is the diagram doc writes. What doc derives (an edge's label, an
// atom's text, primed and function) must be what the rest makes.
func (doc DiagramDoc) Diagram() (*Diagram, error) {
	d, err := doc.diagram()
	if err != nil {
		return nil, fmt.Errorf("core.DiagramDoc.Diagram: %w", err)
	}
	return d, nil
}

func (doc DiagramDoc) diagram() (*Diagram, error) {
	if doc.Version != DiagramJSONVersion {
		return nil, fmt.Errorf("version %d, but this reads version %d", doc.Version, DiagramJSONVersion)
	}
	mode, err := ParsePostMode(doc.PostMode)
	if err != nil {
		return nil, err
	}
	d := &Diagram{PostMode: mode, Name: doc.Name, States: append([]string{}, doc.States...), Vars: map[string][]string{},
		Labels: optmap.NilIfEmpty(doc.Labels), Init: doc.Init, InitDrawn: PositionsOf(doc.InitDrawn), Observes: observationOf(doc.Observes), Language: doc.Language, Annotations: compacted(doc.Annotations)}
	ts := map[string]types.Type{}
	for _, s := range slices.Sorted(maps.Keys(doc.Vars)) {
		if err := readVars(s, doc.Vars[s], d.Vars, ts); err != nil {
			return nil, err
		}
	}
	if len(ts) > 0 {
		d.Types = ts
	}
	for _, c := range slices.Sorted(maps.Keys(doc.Channels)) {
		docs := doc.Channels[c]
		fields := []types.Type{}
		for _, td := range docs {
			t, err := types.Parse(td)
			if err != nil {
				return nil, fmt.Errorf("the channel %s: %w", c, err)
			}
			fields = append(fields, t)
		}
		if d.Channels == nil {
			d.Channels = map[string][]types.Type{}
		}
		d.Channels[c] = fields
	}
	if d.InitPost, err = formulaOfDocs(doc.InitPost); err != nil {
		return nil, fmt.Errorf("the start edge: %w", err)
	}
	d.InitHints = doc.InitHints.hints()
	for _, ed := range doc.Edges {
		e := Edge{Src: ed.Src, Dst: ed.Dst, Event: Event{Channel: ed.Channel}, Hints: ed.Hints.hints(), Drawn: PositionsOf(ed.Drawn)}
		for _, fd := range ed.Fields {
			f, err := fieldOfDir(fd.Dir, fd.Name)
			if err != nil {
				return nil, fmt.Errorf("the edge on %s: %w", ed.Channel, err)
			}
			e.Event.Fields = append(e.Event.Fields, f)
		}
		if ed.Label != e.Event.Label() {
			return nil, fmt.Errorf("the edge on %s is labelled %q, but its channel and fields make %q", ed.Channel, ed.Label, e.Event.Label())
		}
		if e.Guard, err = formulaOfDocs(ed.Guard); err != nil {
			return nil, fmt.Errorf("%s --> %s : %s: %w", ed.Src, ed.Dst, e.Event.Label(), err)
		}
		if e.Post, err = formulaOfDocs(ed.Post); err != nil {
			return nil, fmt.Errorf("%s --> %s : %s: %w", ed.Src, ed.Dst, e.Event.Label(), err)
		}
		d.Edges = append(d.Edges, e)
	}
	for _, ed := range doc.Ends {
		d.Ends = append(d.Ends, End{Src: ed.Src, Drawn: PositionsOf(ed.Drawn)})
	}
	for _, a := range doc.Assumes {
		d.Assumes = append(d.Assumes, Assumption{ID: a.ID, Text: a.Text})
	}
	for _, fd := range doc.Families {
		key, err := types.Parse(fd.KeyType)
		if err != nil {
			return nil, fmt.Errorf("the family of %s: the type of its IDs: %w", fd.Map, err)
		}
		f := FamilyStates{Map: fd.Map, Key: fd.Key, KeyType: key, Init: fd.Init, States: append([]string{}, fd.States...), Vars: map[string][]string{}, Types: map[string]types.Type{},
			Blocks: optmap.NilIfEmpty(fd.Blocks), Labels: optmap.NilIfEmpty(fd.Labels), Observes: observationOf(fd.Observes)}
		if !slices.Equal(slices.Sorted(maps.Keys(fd.Vars)), slices.Sorted(slices.Values(fd.States))) {
			return nil, fmt.Errorf("the family of %s: its variables are of the states %v, not of each of its states %v", fd.Map, slices.Sorted(maps.Keys(fd.Vars)), fd.States)
		}
		for _, s := range slices.Sorted(maps.Keys(fd.Vars)) {
			if err := readVars(s, fd.Vars[s], f.Vars, f.Types); err != nil {
				return nil, fmt.Errorf("the family of %s: %w", fd.Map, err)
			}
		}
		d.Families = append(d.Families, f)
	}
	if err := d.WellFormed(); err != nil {
		return nil, err
	}
	if err := TypesDeclared(d); err != nil {
		return nil, err
	}
	return d, nil
}

// FormulaDocOf is f as the list of its conjuncts, normalised
// (clause.Normalize). It is never nil; a formula that is not well formed
// (clause.WellFormed) is an error.
func FormulaDocOf(f clause.And) ([]FormulaDoc, error) {
	docs, err := formulaDocsOf(f)
	if err != nil {
		return nil, fmt.Errorf("core.FormulaDocOf: %w", err)
	}
	return docs, nil
}

func formulaDocsOf(f clause.And) ([]FormulaDoc, error) {
	if err := clause.WellFormed(f); err != nil {
		return nil, err
	}
	return formulaDocs(clause.Normalize(f))
}

func formulaDocs(f clause.And) ([]FormulaDoc, error) {
	out := []FormulaDoc{}
	for _, c := range f.Conjuncts {
		switch c := c.(type) {
		case clause.Atom:
			a, err := atomDoc(c)
			if err != nil {
				return nil, err
			}
			out = append(out, FormulaDoc{Atom: &a})
		case clause.Builtin:
			out = append(out, FormulaDoc{Builtin: builtinDoc(c)})
		case clause.Exists:
			body, err := formulaDocs(c.Body)
			if err != nil {
				return nil, err
			}
			out = append(out, FormulaDoc{Exists: &ExistsDoc{Hint: c.Hint, Type: c.Type, Body: body}})
		case clause.AnyValue:
			out = append(out, FormulaDoc{AnyValue: &AnyValueDoc{Var: termDoc(c.Var), Type: c.Type}})
		case clause.Promote:
			body, err := formulaDocs(c.Body)
			if err != nil {
				return nil, err
			}
			out = append(out, FormulaDoc{Promote: &PromoteDoc{Op: c.Op, Body: body, Map: termDoc(c.Map), Key: termDoc(c.Key), Source: c.Source, Target: c.Target, Locals: append([]string{}, c.Locals...)}})
		}
	}
	return out, nil
}

// atomDoc is the document of a.
func atomDoc(a clause.Atom) (AtomDoc, error) {
	w, terms, err := clause.Wire(a)
	if err != nil {
		return AtomDoc{}, err
	}
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return AtomDoc{}, err
	}
	return AtomDoc{
		Pieces: clause.Pieces(a), Holes: w.Holes, Hints: hintsOf(a), Args: termDocs(terms),
		Text: w.Text, Primed: w.Primed, Function: fn.Name,
	}, nil
}

// hintsOf are the hints of the holes of a in order, nil when none has one.
func hintsOf(a clause.Atom) []string {
	var hints []string
	hinted := false
	for _, p := range a.Parts {
		if h, ok := p.(clause.Hole); ok {
			hints = append(hints, h.Hint)
		}
		if _, ok := clause.HintedHole(p); ok {
			hinted = true
		}
	}
	if !hinted {
		return nil
	}
	return hints
}

// withHints is a with its holes hinted by hints in order, none for nil.
func withHints(a clause.Atom, hints []string) (clause.Atom, error) {
	if hints == nil {
		return a, nil
	}
	parts := slices.Clone(a.Parts)
	n := 0
	for i, p := range parts {
		if h, ok := p.(clause.Hole); ok {
			if n >= len(hints) {
				break
			}
			parts[i] = clause.Hole{Term: h.Term, Hint: hints[n]}
			n++
		}
	}
	if n != len(hints) || len(hints) != len(a.Args()) {
		return clause.Atom{}, fmt.Errorf("the atom has %d holes, but %d hints", len(a.Args()), len(hints))
	}
	return clause.Atom{Parts: parts}, nil
}

// FormulaOfDocs is the formula of the list of conjuncts docs, the inverse
// of FormulaDocOf. What a document derives (an atom's text, primed and
// function) other than what the rest makes is an error.
func FormulaOfDocs(docs []FormulaDoc) (clause.And, error) {
	f, err := formulaOfDocs(docs)
	if err != nil {
		return clause.And{}, fmt.Errorf("core.FormulaOfDocs: %w", err)
	}
	return f, nil
}

func formulaOfDocs(docs []FormulaDoc) (clause.And, error) {
	f := clause.And{}
	for _, doc := range docs {
		c, err := doc.formula()
		if err != nil {
			return clause.And{}, err
		}
		f.Conjuncts = append(f.Conjuncts, c)
	}
	return f, nil
}

func (doc FormulaDoc) formula() (clause.Formula, error) {
	switch {
	case doc.Atom != nil:
		return doc.Atom.atom()
	case doc.Builtin != nil:
		args, err := termsOfDocs(doc.Builtin.Args)
		if err != nil {
			return nil, err
		}
		states, err := doc.Builtin.states()
		if err != nil {
			return nil, err
		}
		b := clause.Builtin{Op: clause.Op(doc.Builtin.Op), Args: args, States: states, Function: doc.Builtin.Function}
		if doc.Builtin.Inputs != nil {
			b.Inputs = *doc.Builtin.Inputs
		}
		return b, nil
	case doc.Promote != nil:
		return doc.Promote.promote()
	case doc.AnyValue != nil:
		v, err := doc.AnyValue.Var.term()
		if err != nil {
			return nil, err
		}
		return clause.AnyValue{Var: v, Type: doc.AnyValue.Type}, nil
	default:
		body, err := formulaOfDocs(doc.Exists.Body)
		if err != nil {
			return nil, err
		}
		return clause.Exists{Hint: doc.Exists.Hint, Type: doc.Exists.Type, Body: body}, nil
	}
}

// atom is the atom doc is; what it derives other than what the rest makes
// is an error.
func (doc AtomDoc) atom() (clause.Atom, error) {
	args, err := termsOfDocs(doc.Args)
	if err != nil {
		return clause.Atom{}, err
	}
	a, err := clause.AtomOf(doc.Pieces, doc.Holes, args)
	if err != nil {
		return clause.Atom{}, err
	}
	w, terms, err := clause.Wire(a)
	if err != nil {
		return clause.Atom{}, err
	}
	fn, err := clause.FunctionOf(a)
	if err != nil {
		return clause.Atom{}, err
	}
	if !slices.Equal(w.Holes, doc.Holes) || !slices.EqualFunc(terms, args, func(a, b clause.Term) bool { return reflect.DeepEqual(a, b) }) {
		return clause.Atom{}, fmt.Errorf("the atom %s: its holes and arguments are not those it reads", fn.Name)
	}
	if !slices.Equal(w.Text, doc.Text) || !slices.Equal(w.Primed, doc.Primed) || fn.Name != doc.Function {
		return clause.Atom{}, fmt.Errorf("the atom %s: its text, primed or function is not what its pieces, holes and arguments make (%q, %v, %q)",
			fn.Name, doc.Text, doc.Primed, doc.Function)
	}
	return withHints(a, doc.Hints)
}

func termDocs(ts []clause.Term) []TermDoc {
	out := make([]TermDoc, len(ts))
	for i, t := range ts {
		out[i] = termDoc(t)
	}
	return out
}

func termDoc(t clause.Term) TermDoc {
	switch t := t.(type) {
	case clause.Free:
		return TermDoc{Free: &FreeDoc{Name: t.Name, Primed: t.Primed}}
	case clause.Bound:
		return TermDoc{Bound: &BoundDoc{Index: t.Index}}
	case clause.Index:
		return TermDoc{Index: &IndexDoc{Map: termDoc(t.Map), Key: termDoc(t.Key)}}
	case clause.Field:
		return TermDoc{Field: &FieldTermDoc{Of: termDoc(t.Of), Name: t.Name}}
	case clause.App:
		return TermDoc{App: &AppDoc{Fn: t.Fn, Args: termDocs(t.Args)}}
	case clause.Lit:
		return TermDoc{Lit: &LitDoc{Value: json.RawMessage(t.Text)}}
	}
	panic(fmt.Sprintf("core.termDoc: unknown term %#v", t))
}

func termsOfDocs(docs []TermDoc) ([]clause.Term, error) {
	out := make([]clause.Term, 0, len(docs))
	for _, doc := range docs {
		t, err := doc.term()
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (doc TermDoc) term() (clause.Term, error) {
	switch {
	case doc.Free != nil:
		return clause.Free{Name: doc.Free.Name, Primed: doc.Free.Primed}, nil
	case doc.Bound != nil:
		return clause.Bound{Index: doc.Bound.Index}, nil
	case doc.Index != nil:
		m, err := doc.Index.Map.term()
		if err != nil {
			return nil, err
		}
		k, err := doc.Index.Key.term()
		if err != nil {
			return nil, err
		}
		return clause.Index{Map: m, Key: k}, nil
	case doc.Field != nil:
		o, err := doc.Field.Of.term()
		if err != nil {
			return nil, err
		}
		return clause.Field{Of: o, Name: doc.Field.Name}, nil
	case doc.App != nil:
		args, err := termsOfDocs(doc.App.Args)
		if err != nil {
			return nil, err
		}
		return clause.App{Fn: doc.App.Fn, Args: args}, nil
	case doc.Lit != nil:
		return clause.ParseLiteral(string(doc.Lit.Value))
	}
	return nil, fmt.Errorf("a term of no kind")
}

// promote is the next-state term doc is.
func (doc PromoteDoc) promote() (clause.Formula, error) {
	body, err := formulaOfDocs(doc.Body)
	if err != nil {
		return nil, err
	}
	ts, err := termsOfDocs([]TermDoc{doc.Map, doc.Key})
	if err != nil {
		return nil, err
	}
	var locals []string
	if len(doc.Locals) > 0 {
		locals = doc.Locals
	}
	return clause.Promote{Op: doc.Op, Body: body, Map: ts[0], Key: ts[1], Source: doc.Source, Target: doc.Target, Locals: locals}, nil
}
