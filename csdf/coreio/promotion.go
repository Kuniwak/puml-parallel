package coreio

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/cst"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// ReadPromotion reads a global diagram (docs/PROMOTION.md): its syntax tree
// (csdf.Parse), each !include resolved by include (ResolveIncludes), read
// by ReadPromotionTree. file is the file source was read from, as given,
// "-" for standard input.
func ReadPromotion(file string, source io.Reader, include Include) (core.Promotion, error) {
	parsed, err := csdf.Parse(file, source)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	tree, err := ResolveIncludes(parsed, include)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	p, err := ReadPromotionTree(file, tree, NoLift, nil)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotion: %w", err)
	}
	return p, nil
}

// ReadPromotionTree reads the syntax tree of a global diagram
// (docs/PROMOTION.md): its states, the modes, each holding the maps it
// declares or has a <<promote>> block for; a block titled "<map> : (<ID> :
// <Key>) ⇸ <Type>" says that the family moves in that mode, and exactly one
// block of a map includes its local diagram, the tree its resolved
// !include holds (ResolveIncludes), the others being bodyless; an
// unresolved !include is refused (UnresolvedInclude); a mode holding a map without a
// block for it has the family frozen there. Then the start edge into a
// mode, hand-written edges between modes, floating assume notes, and notes,
// floating or anchored, whose first line is a sync or constrain directive,
// or which are for the picture and are skipped, and floating notes of
// channel declarations, of the hand-written edges. Every variable a mode
// declares has a type, a map the type its block gives it. Clauses are read
// as authored, each clause's markers, of the global diagram and of its local
// diagrams, read by lift (docs/NO_BUILTIN_SYNTAX.md); a clause of the global
// diagram is of the language the global diagram records. file is the file
// tree was read from, as given, "-" for standard input. The post mode of
// the promotion is that of the global diagram, resolved from its
// CSDF-POST-MODE and given, the option's, nil for none
// (core.ResolvePostMode); each local diagram is read in it, one recording
// another refused.
func ReadPromotionTree(file string, tree *cst.SyntaxTree, lift Lift, given *core.PostMode) (core.Promotion, error) {
	recorded, err := RecordedPostMode(tree)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotionTree: %w", err)
	}
	mode, err := core.ResolvePostMode(recorded, given)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotionTree: %w", err)
	}
	r, err := readPromotion(file, tree, lowerIncluded(lift, mode), lift)
	if err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotionTree: %w", err)
	}
	r.p.PostMode = mode
	if err := r.elaborate(tree); err != nil {
		return core.Promotion{}, fmt.Errorf("coreio.ReadPromotionTree: %w", err)
	}
	return r.p, nil
}

// elaborate turns each post of the controller r read from tree into the
// apply it means, the hint lines bound to its edge in it, when the
// promotion is in next-state-func mode (ElaborateController); in
// predicate mode a hint line is refused (Hinted.InPredicates).
func (r *promotionReader) elaborate(tree *cst.SyntaxTree) error {
	hints, err := csdf.EdgeHints(tree.Body)
	if err != nil {
		return err
	}
	start := csdf.StartLine(tree.Body)
	hinted := r.hinted(hints[start], hints)
	if r.p.PostMode != core.PostModeNextStateFunc {
		return hinted.InPredicates()
	}
	return ElaborateController(&r.p, start, hinted)
}

// readPromotion reads tree, read from file, as ReadPromotionTree does,
// each local diagram read by local and each clause's markers by lift, the
// reader kept for what it saw as written.
func readPromotion(file string, tree *cst.SyntaxTree, local localDiagram, lift Lift) (*promotionReader, error) {
	r := &promotionReader{file: file, local: local, lift: lift, recorded: RecordedLanguage(tree), holds: map[string]map[string]bool{}, moves: map[string]map[string]bool{}, declared: map[string][]string{}, types: map[string]types.Type{}, aliases: map[string]map[string]string{}, includes: map[string]string{}, includeIn: map[string]string{}}
	r.p.Name = tree.Name
	if err := r.body(tree.Body); err != nil {
		return nil, err
	}
	if err := r.check(); err != nil {
		return nil, err
	}
	return r, nil
}

// RecordedPostMode is the post mode the CSDF-POST-MODE line of tree's body
// records, "" for none; a second line is refused (csdf.PostModeOf).
func RecordedPostMode(tree *cst.SyntaxTree) (string, error) {
	m, err := csdf.PostModeOf(tree.Body)
	if err != nil || m == nil {
		return "", err
	}
	return m.Mode, nil
}

// RecordedLanguage is the language the CSDF-LANGUAGE line of tree's body
// records, nil for none.
func RecordedLanguage(tree *cst.SyntaxTree) *core.Language {
	for _, e := range tree.Body {
		if l, ok := e.(*cst.LanguageSyntax); ok {
			return &core.Language{Name: l.Name, Version: l.Version}
		}
	}
	return nil
}

// formula is the formulaOf of a clause of the global diagram, written as
// authored.
func (r *promotionReader) formula() formulaOf {
	return lifted(clause.AuthoredFormulaOf, r.lift, r.recorded)
}

// localDiagram reads the local diagram the !include p of a <<promote>>
// block names; the Diagram it returns is nil when it reads none.
type localDiagram func(p *cst.PragmaSyntax) (*core.Diagram, error)

// lowerIncluded reads the local diagram of the tree p's resolved !include
// holds, read as authored from the file the !include names, as written, in
// the post mode mode, its markers read by lift; an unresolved !include is
// refused, and so is a local diagram recording another post mode.
func lowerIncluded(lift Lift, mode core.PostMode) localDiagram {
	return func(p *cst.PragmaSyntax) (*core.Diagram, error) {
		if p.Tree == nil {
			return nil, UnresolvedInclude(pumlline.Unquote(p.Arg))
		}
		recorded, err := RecordedPostMode(p.Tree)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Arg, err)
		}
		if recorded != "" && recorded != mode.String() {
			return nil, fmt.Errorf("%s: the diagram records CSDF-POST-MODE %s, but the global diagram is in %s, the one post mode of a promotion", p.Arg, recorded, mode)
		}
		d, err := LowerAuthoredResolving(pumlline.Unquote(p.Arg), p.Tree, lift, core.AllPostModes, &mode)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Arg, err)
		}
		return d, nil
	}
}

// leaveUnread reads no local diagram, for a promotion read as written.
func leaveUnread(*cst.PragmaSyntax) (*core.Diagram, error) { return nil, nil }

// Include reads the file an !include names, by the path written: its
// source, and the path of the file read.
type Include func(path string) (source, read string, err error)

type promotionReader struct {
	file     string // the file the global diagram was read from
	local    localDiagram
	lift     Lift
	recorded *core.Language // the language the global diagram records
	p        core.Promotion
	start    string
	family   *core.Family               // the <<promote>> block being read
	depth    int                        // how many blocks are open
	curNote  *cst.NoteSyntax            // the note being read
	holds    map[string]map[string]bool // the maps each mode declares or has a block for
	moves    map[string]map[string]bool // the maps each mode has a block for
	declared map[string][]string        // the variables each mode declares, in order
	types    map[string]types.Type      // the type of each variable the modes declare
	lineNo   int                        // the line being read
	edgeAt   []int                      // the line of each hand-written edge
	// languageLine is the line of the global diagram's CSDF-LANGUAGE, 0
	// for none; languageOf names what recorded the promotion's language
	// first.
	languageLine int
	languageOf   string
	// What is for the reader alone, kept for printing the diagram as
	// written: the alias of each block, by mode and map, the path each map
	// includes and the mode of the block that includes it, and the ID of
	// the note of each sync and constrain, "" for an anchored one.
	aliases      map[string]map[string]string
	includes     map[string]string
	includeIn    map[string]string
	syncIDs      []string
	constrainIDs []string
}

// body reads the elements of a body, each refusal naming the line of its
// element.
func (r *promotionReader) body(es []cst.Element) error {
	for _, e := range es {
		r.lineNo = e.Position().Line
		if err := r.element(e); err != nil {
			var at located
			if errors.As(err, &at) {
				return err // it names its line already
			}
			return located{fmt.Errorf("line %d: %w", e.Position().Line, err)}
		}
	}
	return nil
}

func (r *promotionReader) element(e cst.Element) error {
	switch e := e.(type) {
	case *cst.CommentSyntax, *cst.IgnoreSyntax, *cst.ObserveSyntax, *cst.UnchangedSyntax, *cst.CopiesSyntax, *cst.ReadsSyntax, *cst.LintDisableSyntax:
		return nil
	case *cst.InputsSyntax:
		return r.inputs(e)
	case *cst.PostModeSyntax:
		return nil // read by ReadPromotionTree
	case *cst.LanguageSyntax:
		if r.languageLine != 0 {
			return fmt.Errorf("the diagram records its language at line %d already", r.languageLine)
		}
		r.languageLine = e.Line
		return r.language(&core.Language{Name: e.Name, Version: e.Version}, "the global diagram")
	case *cst.PragmaSyntax:
		return r.pragma(e)
	case *cst.StateSyntax:
		return r.state(e)
	case *cst.StateVarSyntax:
		if r.depth == 1 && e.State == r.mode() || r.depth == 0 && r.holds[e.State] != nil {
			return r.variable(e)
		}
		return fmt.Errorf("unexpected %s : %s", e.State, e.Name)
	case *cst.StartEdgeSyntax:
		if r.depth == 0 {
			return r.startEdge(e)
		}
	case *cst.EdgeSyntax:
		if r.depth == 0 {
			return r.edge(e)
		}
	case *cst.EndEdgeSyntax:
		if r.depth == 0 {
			return fmt.Errorf("%s --> %s: a global end edge %s", e.Src, core.Pseudo, notYetEnd)
		}
	case *cst.NoteSyntax:
		if r.depth < 2 {
			return r.note(e)
		}
	}
	return fmt.Errorf("unexpected %s", elementName(e))
}

// elementName names e in a refusal.
func elementName(e cst.Element) string {
	switch e := e.(type) {
	case *cst.StartEdgeSyntax:
		return core.Pseudo + " --> " + e.Dst
	case *cst.EdgeSyntax:
		return e.Src + " --> " + e.Dst
	case *cst.EndEdgeSyntax:
		return e.Src + " --> " + core.Pseudo
	case *cst.NoteSyntax:
		return "note"
	}
	return "element"
}

// pragma reads a line of PlantUML's preprocessor: the !include of a
// <<promote>> block, or another for the picture.
func (r *promotionReader) pragma(p *cst.PragmaSyntax) error {
	switch {
	case p.Name == "include":
		return r.includeLine(p)
	case strings.HasPrefix(p.Name, "include"):
		return fmt.Errorf("!%s is not read: a <<promote>> block includes its local diagram with !include", p.Name)
	}
	return nil // for the picture
}

// inputs reads a CSDF-INPUTS line of the global diagram; a second line for
// one channel is refused.
func (r *promotionReader) inputs(in *cst.InputsSyntax) error {
	for _, prev := range r.p.Inputs {
		if prev.Channel == in.Channel {
			return fmt.Errorf("the CSDF-INPUTS of %s at line %d: the channel %s has one at line %d already", in.Channel, in.Line, in.Channel, prev.Line)
		}
	}
	r.p.Inputs = append(r.p.Inputs, core.InputFunction{Channel: in.Channel, Function: in.Function, Positions: slices.Clone(in.Positions), Line: in.Line})
	return nil
}

// state reads a state: a mode, plain or composite, or a <<promote>> block
// of the mode being read.
func (r *promotionReader) state(s *cst.StateSyntax) error {
	switch {
	case s.Stereotype == "promote" && r.depth == 1:
		if err := r.block(s.Label, s.ID, s.Composite); err != nil {
			return err
		}
		if !s.Composite {
			return nil
		}
		if err := r.body(s.Body); err != nil {
			return err
		}
		if r.includes[r.family.Map] == "" {
			return fmt.Errorf("the block of %s includes no local diagram", r.family.Map)
		}
		r.depth--
		return nil
	case s.Stereotype == "" && r.depth == 0:
		if err := r.newMode(s.ID, s.Label); err != nil {
			return err
		}
		if !s.Composite {
			return nil
		}
		r.depth++
		if err := r.body(s.Body); err != nil {
			return err
		}
		r.depth--
		return nil
	}
	return fmt.Errorf("unexpected state %s", s.ID)
}

// variable reads a variable a mode declares.
func (r *promotionReader) variable(v *cst.StateVarSyntax) error {
	mode := v.State
	if err := ident.CheckAll(v.Name); err != nil {
		return err
	}
	if err := r.declare(mode, v.Name, v.Type); err != nil {
		return err
	}
	r.holds[mode][v.Name] = true
	if !slices.Contains(r.declared[mode], v.Name) {
		r.declared[mode] = append(r.declared[mode], v.Name)
	}
	return nil
}

// startEdge reads the start edge into a mode.
func (r *promotionReader) startEdge(e *cst.StartEdgeSyntax) error {
	if e.Post() != nil {
		// Every map starts empty; Promote drops it with a warning.
		g, err := r.formula()(e.Post().Syntax, core.RolePost)
		if err != nil {
			return fmt.Errorf("the start edge: %w", err)
		}
		r.p.InitPost = g
	}
	r.start = e.Dst
	return nil
}

// declare records that mode declares the variable v of the type written
// typ, which is required, and which is one type for every mode.
func (r *promotionReader) declare(mode, v, typ string) error {
	if typ == "" {
		return fmt.Errorf("the variable %s of %s has no type; declare it as %s : %s ; <type>, a map of a family as %s : %s ; <Key> ⇸ <Type>", v, mode, mode, v, mode, v)
	}
	t, err := types.Parse(typ)
	if err != nil {
		return fmt.Errorf("the variable %s of %s: %w", v, mode, err)
	}
	return core.DeclareType(r.types, v, t)
}

func (r *promotionReader) includeLine(p *cst.PragmaSyntax) error {
	if r.depth != 2 || r.includes[r.family.Map] != "" {
		return fmt.Errorf("an !include belongs in a <<promote>> block, once")
	}
	path := pumlline.Unquote(p.Arg)
	r.includes[r.family.Map], r.includeIn[r.family.Map] = path, r.mode()
	local, err := r.local(p)
	if err != nil {
		return err
	}
	r.family.Local = local
	if local != nil && local.Language != nil {
		return r.language(local.Language, path)
	}
	return nil
}

// language records l, the language what names records, as the language of
// the promotion: the global diagram and its local diagrams record one
// language, if any (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).
func (r *promotionReader) language(l *core.Language, what string) error {
	if r.p.Language == nil {
		r.p.Language = l
		r.languageOf = what
		return nil
	}
	if *r.p.Language != *l {
		return fmt.Errorf("%s records the language %s %s, but %s records %s %s", what, l.Name, l.Version, r.languageOf, r.p.Language.Name, r.p.Language.Version)
	}
	return nil
}

// note reads a note. Its first line decides what the note is
// (docs/PROMOTION.md): a directive, a note of channel declarations, or a
// note for the picture.
func (r *promotionReader) note(n *cst.NoteSyntax) error {
	r.curNote = n
	lines := n.Content()
	if len(lines) == 0 {
		return nil
	}
	switch lines[0].(type) {
	case *cst.ProseSyntax:
		return nil // for the picture
	case *cst.ChannelSyntax:
		if r.curNote.Kind() != cst.NoteNamed {
			return fmt.Errorf("a note of channel declarations must float: the channels are of the whole system")
		}
		for _, l := range lines {
			if err := r.noteLine(l, r.channelLine); err != nil {
				return err
			}
		}
		return nil
	}
	if err := r.noteLine(lines[0], r.directive); err != nil {
		return err
	}
	for _, l := range lines[1:] {
		if _, ok := l.(*cst.ProseSyntax); !ok {
			return r.noteLine(l, func(cst.Element) error {
				return fmt.Errorf("this note holds a second directive; write one note per directive")
			})
		}
	}
	return nil
}

// noteLine reads l, a line of a note, by read, a refusal naming its line.
func (r *promotionReader) noteLine(l cst.Element, read func(cst.Element) error) error {
	r.lineNo = l.Position().Line
	if err := read(l); err != nil {
		return located{fmt.Errorf("line %d: %w", r.lineNo, err)}
	}
	return nil
}

// directive reads the directive a note opens with.
func (r *promotionReader) directive(l cst.Element) error {
	switch l := l.(type) {
	case *cst.ConstrainSyntax:
		return r.constrain(l)
	case *cst.AssumeSyntax:
		if r.curNote.Kind() != cst.NoteNamed {
			return fmt.Errorf("an assume note must float: an assumption is about the whole system")
		}
		r.p.Assumes = append(r.p.Assumes, core.Assumption{ID: r.curNote.ID, Text: l.Text()})
		return nil
	case *cst.SyncSyntax:
		return r.sync(l)
	}
	return fmt.Errorf("a note holds one directive: sync, constrain or assume")
}

// channelLine reads a line of a note of channel declarations: the
// channels of the hand-written edges.
func (r *promotionReader) channelLine(l cst.Element) error {
	c, ok := l.(*cst.ChannelSyntax)
	if !ok {
		return fmt.Errorf("%s in a note of channel declarations, which holds only channel <name> : <type>.<type>", lineText(l))
	}
	decl, err := csdf.ParseChannelDecl(c.Text, r.lineNo)
	if err != nil {
		return err
	}
	if _, ok := r.p.Channels[decl.Name]; ok {
		return fmt.Errorf("the channel %s is declared twice", decl.Name)
	}
	if r.p.Channels == nil {
		r.p.Channels = map[string][]types.Type{}
	}
	r.p.Channels[decl.Name] = decl.Fields
	return nil
}

// lineText names a line of a note in a refusal.
func lineText(l cst.Element) string {
	if p, ok := l.(*cst.ProseSyntax); ok {
		return fmt.Sprintf("%q", p.Text)
	}
	return "a directive"
}

// guardOf is the formula of a guard of the global diagram, true when it
// is not written.
func (r *promotionReader) guardOf(g *cst.ClauseSyntax) (clause.And, error) {
	if g == nil {
		return clause.And{}, nil
	}
	return r.formula()(g.Syntax, core.RoleGuard)
}

func (r *promotionReader) sync(d *cst.SyncSyntax) error {
	event := d.Event
	if err := ident.CheckAll(event); err != nil {
		return fmt.Errorf("sync %s: %w", event, err)
	}
	for _, other := range r.p.Syncs {
		if other.Event == event {
			return fmt.Errorf("a second sync of %s; one event is synchronised once", event)
		}
	}
	s := core.Sync{Event: event}
	for _, t := range d.Targets {
		if err := ident.CheckAll(slices.DeleteFunc([]string{t.Map, t.ID, t.Event}, isLeftOut)...); err != nil {
			return fmt.Errorf("sync %s: %w", event, err)
		}
		if _, err := r.familyOf(t.Map); err != nil {
			return fmt.Errorf("sync %s: %w", event, err)
		}
		local := t.Event
		if local == "" {
			local = event // a bare target takes the local event named like the sync
		}
		s.Targets = append(s.Targets, core.Target{Map: t.Map, ID: t.ID, Event: local})
	}
	g, err := r.guardOf(d.Guard())
	if err != nil {
		return fmt.Errorf("sync %s: %w", event, err)
	}
	s.Guard = g
	r.p.Syncs = append(r.p.Syncs, s)
	r.syncIDs = append(r.syncIDs, r.curNote.ID)
	return nil
}

// constrain reads `constrain EVENT ; guard` (docs/PROMOTION.md).
func (r *promotionReader) constrain(c *cst.ConstrainSyntax) error {
	head := c.Event.Text
	if c.Guard() == nil {
		return fmt.Errorf("constrain %s: expected `constrain EVENT ; guard`", head)
	}
	if strings.TrimSpace(c.Guard().Text) == "" {
		return fmt.Errorf("constrain %s has an empty guard, which constrains nothing", head)
	}
	g, err := r.guardOf(c.Guard())
	if err != nil {
		return fmt.Errorf("constrain %s: %w", head, err)
	}
	r.p.Constrains = append(r.p.Constrains, core.Constrain{Event: eventOf(csdf.PlainEdge(&cst.EdgeSyntax{Event: c.Event}).Event), Guard: g})
	r.constrainIDs = append(r.constrainIDs, r.curNote.ID)
	return nil
}

// edge reads a hand-written edge between modes.
func (r *promotionReader) edge(s *cst.EdgeSyntax) error {
	e, err := edgeOf(r.file, csdf.PlainEdge(s), r.formula())
	if err != nil {
		return located{fmt.Errorf("%s --> %s: %w", s.Src, s.Dst, err)}
	}
	r.p.Edges = append(r.p.Edges, e)
	r.edgeAt = append(r.edgeAt, r.lineNo)
	return nil
}

// hinted are init, the start edge's hints, and the hints of the
// controller's edges among hints, by the line of each edge
// (csdf.EdgeHints).
func (r *promotionReader) hinted(init csdf.Hints, hints map[int]csdf.Hints) Hinted {
	h := Hinted{Init: init}
	for _, line := range r.edgeAt {
		h.Edges = append(h.Edges, hints[line])
	}
	return h
}

// mode is the global state being read, or "" before it.
func (r *promotionReader) mode() string {
	if len(r.p.Modes) == 0 {
		return ""
	}
	return r.p.Modes[len(r.p.Modes)-1]
}

// newMode starts the mode named alias, labelled label.
func (r *promotionReader) newMode(alias, label string) error {
	if err := ident.CheckAll(alias); err != nil {
		return err
	}
	if slices.Contains(r.p.Modes, alias) {
		return fmt.Errorf("a second state %s", alias)
	}
	r.p.Modes = append(r.p.Modes, alias)
	if label != alias {
		if r.p.Labels == nil {
			r.p.Labels = map[string]string{}
		}
		r.p.Labels[alias] = label
	}
	r.holds[alias], r.moves[alias] = map[string]bool{}, map[string]bool{}
	return nil
}

// block reads a <<promote>> block of the mode being read, titled title:
// the family of its map moves there, and the block with a body includes the
// local diagram.
func (r *promotionReader) block(title, alias string, body bool) error {
	t, ok := pumlline.ParsePromoteTitle(title)
	if u := pumlline.PromoteTitleUntyped.FindStringSubmatch(title); !ok && u != nil {
		return fmt.Errorf("the <<promote>> block %s: its title %q gives the IDs no type; write it as \"%s : (%s : <type of the IDs>) ⇸ %s\"", alias, title, u[1], u[2], u[3])
	}
	if !ok {
		return fmt.Errorf("expected a <<promote>> title of the form \"<map> : (<ID> : <Key>) ⇸ <Type>\", got %q", title)
	}
	if err := ident.CheckAll(alias, t.Map, t.ID); err != nil {
		return fmt.Errorf("the <<promote>> block %s: %w", alias, err)
	}
	key, err := types.Parse(t.Key)
	if err != nil {
		return fmt.Errorf("the <<promote>> block %s: the type of the IDs: %w", alias, err)
	}
	val, err := types.Parse(t.Val)
	if err != nil {
		return fmt.Errorf("the <<promote>> block %s: the type of an instance: %w", alias, err)
	}
	mode := r.mode()
	if r.moves[mode][t.Map] {
		return fmt.Errorf("a second <<promote>> block of %s in %s; a map has one block per mode", t.Map, mode)
	}
	f, err := r.familyOf(t.Map)
	if err != nil {
		r.p.Families = append(r.p.Families, core.Family{Map: t.Map, ID: t.ID, Key: key, Val: val})
		f = &r.p.Families[len(r.p.Families)-1]
	} else if f.ID != t.ID {
		return fmt.Errorf("%s: the blocks of %s write its ID as %s and as %s", alias, t.Map, f.ID, t.ID)
	} else if m, n := types.MapOf(f.Key, f.Val), types.MapOf(key, val); !m.Equal(n) {
		return fmt.Errorf("%s: the blocks of %s give it the type %s and the type %s", alias, t.Map, m, n)
	}
	r.holds[mode][t.Map], r.moves[mode][t.Map] = true, true
	if r.aliases[mode] == nil {
		r.aliases[mode] = map[string]string{}
	}
	r.aliases[mode][t.Map] = alias
	if f.Blocks == nil {
		f.Blocks = map[string]string{}
	}
	f.Blocks[mode] = alias
	if body {
		if r.includes[f.Map] != "" {
			return fmt.Errorf("a second <<promote>> block of %s with a body; one block includes its local diagram", t.Map)
		}
		r.family = f
		r.depth++
	}
	return nil
}

// notYetEnd says why a global end edge is refused: in CSP the promoted
// term terminates only when every process of it does, the instances among
// them, and they do not, so what the controller's termination means is
// not defined yet (docs/CLAUSE_DESIGN.md).
const notYetEnd = "is not supported yet by the formula promotion: what the controller's termination means beside instances that never terminate is not defined yet (#76)"

// isLeftOut reports whether s is an optional part a line leaves out.
func isLeftOut(s string) bool { return s == "" }

// located is an error that names its source line itself.
type located struct{ error }

func (l located) Unwrap() error { return l.error }

func (r *promotionReader) familyOf(m string) (*core.Family, error) {
	for i := range r.p.Families {
		if r.p.Families[i].Map == m {
			return &r.p.Families[i], nil
		}
	}
	return nil, fmt.Errorf("no family of the map %s", m)
}

// check reports, as an error, what the whole diagram lacks.
func (r *promotionReader) check() error {
	switch {
	case len(r.p.Modes) == 0:
		return fmt.Errorf("no composite state holding the families")
	case !slices.Contains(r.p.Modes, r.start):
		return fmt.Errorf("no start edge into a mode")
	}
	r.p.Init = r.start
	for i, e := range r.p.Edges {
		for _, s := range []string{e.Src, e.Dst} {
			if !slices.Contains(r.p.Modes, s) {
				return fmt.Errorf("line %d: %s --> %s names %s, which is no state of the global diagram", r.edgeAt[i], e.Src, e.Dst, s)
			}
		}
		decl, ok := r.p.Channels[e.Event.Channel]
		switch {
		case e.Event.Channel == core.Tau:
		case !ok && len(e.Event.Fields) > 0:
			return fmt.Errorf("line %d: the channel %s carries fields, and no channel note declares their types; declare it as channel %s : <type>", r.edgeAt[i], e.Event.Channel, e.Event.Channel)
		case ok && len(decl) != len(e.Event.Fields):
			return fmt.Errorf("line %d: %s has %d fields, but the channel %s is declared with %d", r.edgeAt[i], e.Event.Label(), len(e.Event.Fields), e.Event.Channel, len(decl))
		}
	}
	for _, mode := range r.p.Modes {
		for _, v := range r.declared[mode] {
			if f, err := r.familyOf(v); err == nil {
				if want := types.MapOf(f.Key, f.Val); !r.types[v].Equal(want) {
					return fmt.Errorf("%s declares the map %s of the type %s, but its <<promote>> block gives it the type %s", mode, v, r.types[v], want)
				}
				continue
			}
			// A variable that is no family's map is the controller's own
			// (docs/CLAUSE_DESIGN.md).
			if r.p.Vars == nil {
				r.p.Vars = map[string][]string{}
			}
			r.p.Vars[mode] = append(r.p.Vars[mode], v)
			if r.p.Types == nil {
				r.p.Types = map[string]types.Type{}
			}
			r.p.Types[v] = r.types[v]
		}
	}
	if err := r.bindersApart(); err != nil {
		return err
	}
	for i := range r.p.Families {
		f := &r.p.Families[i]
		if r.includes[f.Map] == "" {
			return fmt.Errorf("no block of %s includes its local diagram", f.Map)
		}
		for _, mode := range r.p.Modes {
			switch {
			case !r.holds[mode][f.Map]:
				return fmt.Errorf("%s holds no map %s: every mode holds every map, the instances existing whatever the mode", mode, f.Map)
			case !r.moves[mode][f.Map]:
				f.Frozen = append(f.Frozen, mode)
			}
		}
	}
	return nil
}

// bindersApart reports, as an error, an ∃ of a clause of the global diagram
// that binds a name a clause of it could read, as core.Diagram.BindersApart
// does of a local diagram, but with every variable of the global diagram
// taken on every clause, whatever its mode: a map, which every mode holds,
// or the controller's own, a field of the event, an ID of a sync, or an
// environment function a clause applies.
func (r *promotionReader) bindersApart() error {
	clauses := []clause.And{r.p.InitPost}
	for _, e := range r.p.Edges {
		clauses = append(clauses, e.Guard, e.Post)
	}
	for _, s := range r.p.Syncs {
		clauses = append(clauses, s.Guard)
	}
	for _, c := range r.p.Constrains {
		clauses = append(clauses, c.Guard)
	}
	var fns []string
	for _, c := range clauses {
		fns = append(fns, clause.FunctionNames(c)...)
	}
	global := func(fields, ids []string) func(string) string {
		return func(h string) string {
			switch {
			case slices.ContainsFunc(r.p.Families, func(f core.Family) bool { return f.Map == h }),
				slices.ContainsFunc(r.p.Modes, func(m string) bool { return slices.Contains(r.p.Vars[m], h) }):
				return "a state variable of the global diagram"
			case slices.Contains(fields, h):
				return "a field of the event"
			case slices.Contains(ids, h):
				return "an ID of the sync"
			case slices.Contains(fns, h):
				return "an environment function"
			}
			return ""
		}
	}
	if err := core.BindersApartFrom(r.p.InitPost, global(nil, nil)); err != nil {
		return fmt.Errorf("the start edge: %w", err)
	}
	for i, e := range r.p.Edges {
		for _, c := range []clause.And{e.Guard, e.Post} {
			if err := core.BindersApartFrom(c, global(fieldNames(e.Event), nil)); err != nil {
				return fmt.Errorf("line %d: %s --> %s : %s: %w", r.edgeAt[i], e.Src, e.Dst, e.Event.Label(), err)
			}
		}
	}
	for _, s := range r.p.Syncs {
		var ids []string
		for _, t := range s.Targets {
			ids = append(ids, t.ID)
		}
		if err := core.BindersApartFrom(s.Guard, global(nil, ids)); err != nil {
			return fmt.Errorf("sync %s: %w", s.Event, err)
		}
	}
	for _, c := range r.p.Constrains {
		if err := core.BindersApartFrom(c.Guard, global(fieldNames(c.Event), nil)); err != nil {
			return fmt.Errorf("constrain %s: %w", c.Event.Label(), err)
		}
	}
	return nil
}

// fieldNames are the names of the fields of e, in order.
func fieldNames(e core.Event) []string {
	names := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		names[i] = f.Name
	}
	return names
}
