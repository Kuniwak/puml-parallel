package explore

import (
	"errors"
	"fmt"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// shapeEntry is a part of the records of a shape: its key, and, when the
// part is a record whose parts range or are bound one by one, its shape.
type shapeEntry struct {
	key    *value.Value
	sub    []shapeEntry
	record bool
	read   string // the key of the part's read, set by withReads
}

// ranging is the values the part at path ranges over.
type ranging struct {
	path   path
	values []*value.Value
}

// recordShape is the shape of the records a field ranges over, and the
// values each part no equality determines ranges over, in order.
type recordShape struct {
	shape   []shapeEntry
	ranging []ranging
}

// level is a level of the product: a field that ranges, or a part of one,
// and its values.
type level struct {
	name   read
	key    string // name's key
	values []*value.Value
}

// plan is how the fields an event receives take their values
// (csdfbmc/explore.py, _Plan): the levels of the product, in the event's
// order; the steps of the guard and how many leading ones the product
// asks; the conjuncts of the guard none of those steps asks, in the
// guard's order, which are the caller's; the shape of the records of each
// field whose parts are bound or range one by one; the place of the last equality binding a part of each
// field; each field whose record is made of the parts that range, with its
// shape; and what draws levels from a map.
type plan struct {
	levels   []level
	fixed    []levelFn // the levels as fixedLevels gives them; nil until asked
	steps    []step
	inside   int
	rest     []formula
	binds    []*bind
	shapes   map[string][]shapeEntry
	lastPart map[string]int
	records  map[string][]shapeEntry
	draws    []draw
	witness  *witnessDraw
	keyed    *keyedDraw
	given    []givenDraw
	reads    []int          // the levels of the fields the inputs of an input function read, first among the levels
	levelAt  map[string]int // the place of each level among levels, by its key
	received []string       // the fields the event receives, in its order
	tests    []stateTest    // the leading steps that test the state (dead)
	groups   [][]step       // the leading steps the product asks, by depth
	sizes    []int          // sizeFrom, by depth
	ranges   []bool         // whether a level counts in size: neither drawn by an input function nor read by one
	ranged   []string       // the fields, or parts of them, that range over their types, as ?name, in the order of the levels
}

// givenDraw is an @inputs of the guard and the levels of the fields it
// gives, in its order, which a state draws from its function's valuations
// (planner.inputLevels); their levels in the plan have no values.
type givenDraw struct {
	b      builtin
	levels []int
}

// unasked is the conjuncts of guard none of steps asks, in guard's order.
func unasked(guard []formula, steps []step) []formula {
	asked := make(map[int]bool, len(steps))
	for _, s := range steps {
		asked[s.place] = true
	}
	var out []formula
	for i, c := range guard {
		if !asked[i] {
			out = append(out, c)
		}
	}
	return out
}

func (p *plan) names() []read {
	out := make([]read, len(p.levels))
	for i, l := range p.levels {
		out[i] = l.name
	}
	return out
}

// planner plans the fields of the edges of m over the values of types,
// evaluating terms by ev, each plan made once per state and edge.
type planner struct {
	m     *Model
	types typeSet
	ev    *evaluator
	plans map[planKey]*plan
}

func newPlanner(m *Model, types typeSet, ev *evaluator) *planner {
	return &planner{m: m, types: types, ev: ev, plans: map[planKey]*plan{}}
}

// planOf is the plan of e from the state sid, made once for each.
func (pl *planner) planOf(sid string, e *edge) (*plan, error) {
	key := planKey{sid, e}
	if p, ok := pl.plans[key]; ok {
		return p, nil
	}
	p, err := pl.makePlan(sid, e)
	if err != nil {
		return nil, err
	}
	pl.plans[key] = p
	return p, nil
}

type planKey struct {
	sid  string
	edge *edge
}

func (pl *planner) known(sid string) map[string]bool {
	out := map[string]bool{}
	for _, v := range pl.m.vars[sid] {
		out[v] = true
	}
	return out
}

// makePlan is how the fields e receives take their values
// (csdfbmc/explore.py, _make_plan).
func (pl *planner) makePlan(sid string, e *edge) (*plan, error) {
	lits := pl.m.lits
	params := e.received()
	known := pl.known(sid)
	inputs := e.inputFunctions()
	given := map[string]bool{}
	for _, b := range inputs {
		for _, f := range b.outs() {
			given[f.(clause.Free).Name] = true
		}
	}
	forced := maps.Clone(given)
	// The fields the inputs of an input function read range first, whole,
	// so that it is asked per value of them.
	var reads []string
	for _, p := range params {
		if slices.ContainsFunc(inputs, func(b builtin) bool { return slices.Contains(b.reads(), p) }) {
			reads = append(reads, p)
			forced[p] = true
		}
	}
	order := slices.Concat(reads, slices.DeleteFunc(slices.Clone(params), func(p string) bool { return slices.Contains(reads, p) }))
	var binds []*bind
	var partFields []string
	shapes := map[string]*recordShape{}
	for {
		binds = determine(e.guard, params, known, forced, lits)
		partFields = nil
		determined := map[string][]path{}
		for _, b := range binds {
			if b != nil && len(b.path) > 0 {
				if !slices.Contains(partFields, b.field) {
					partFields = append(partFields, b.field)
				}
				if !slices.ContainsFunc(determined[b.field], b.path.equal) {
					determined[b.field] = append(determined[b.field], b.path)
				}
			}
		}
		shapes = map[string]*recordShape{}
		unshaped := false
		for _, f := range partFields {
			s, err := pl.recordParts(e, f, determined[f])
			if err != nil {
				return nil, err
			}
			shapes[f] = s
			if s == nil {
				forced[f] = true
				unshaped = true
			}
		}
		if !unshaped {
			break
		}
	}
	whole := map[string]bool{}
	for _, b := range binds {
		if b != nil && len(b.path) == 0 {
			whole[b.field] = true
		}
	}
	split := map[string]*recordShape{}
	for _, p := range params {
		if whole[p] || shapes[p] != nil || given[p] || slices.Contains(reads, p) {
			continue
		}
		s, err := pl.recordParts(e, p, nil)
		if err != nil {
			return nil, err
		}
		if s == nil || len(s.ranging) == 0 {
			continue
		}
		parts := readSet{}
		for _, r := range s.ranging {
			parts.add(read{name: p, path: r.path})
		}
		readsPart := false
		for _, r := range partReads(e.guard, parts, lits) {
			readsPart = readsPart || r.isPart()
		}
		if pl.onDemand(e, p) || readsPart {
			split[p] = s
		}
	}
	levelsOf := func(split map[string]*recordShape) ([]level, error) {
		var levels []level
		for _, p := range order {
			if whole[p] {
				continue
			}
			s := shapes[p]
			if s == nil {
				s = split[p]
			}
			if s != nil {
				for _, r := range s.ranging {
					n := read{name: p, path: r.path}
					levels = append(levels, level{name: n, key: n.key(), values: r.values})
				}
				continue
			}
			if given[p] {
				levels = append(levels, level{name: read{name: p}, key: p})
				continue
			}
			vs, err := pl.fieldValues(e, p)
			if err != nil {
				return nil, err
			}
			levels = append(levels, level{name: read{name: p}, key: p, values: vs})
		}
		return levels, nil
	}
	out := &plan{binds: binds, received: params}
	var err error
	if out.levels, err = levelsOf(split); err != nil {
		return nil, err
	}
	names := out.names()
	out.steps, out.inside = place(e.guard, binds, names, lits)
	drawn := map[string]bool{}
	if c := witness(e.guard, names, known, lits); c != nil {
		for _, d := range c.levels {
			if names[d].isPart() {
				drawn[names[d].name] = true
			}
		}
	}
	useful := map[string]*recordShape{}
	for f, s := range split {
		if pl.onDemand(e, f) || drawn[f] || decidesEarly(e.guard, names, out.steps[:out.inside], f, lits) {
			useful[f] = s
		}
	}
	if len(useful) != len(split) {
		split = useful
		if out.levels, err = levelsOf(split); err != nil {
			return nil, err
		}
		names = out.names()
		out.steps, out.inside = place(e.guard, binds, names, lits)
	}
	out.rest = unasked(e.guard, out.steps[:out.inside])
	out.shapes = map[string][]shapeEntry{}
	for f, s := range shapes {
		out.shapes[f] = withReads(read{name: f}, s.shape)
	}
	out.records = map[string][]shapeEntry{}
	for f, s := range split {
		out.shapes[f] = withReads(read{name: f}, s.shape)
		out.records[f] = out.shapes[f]
	}
	out.lastPart = lastParts(binds)
	for _, p := range reads {
		out.reads = append(out.reads, slices.IndexFunc(names, func(n read) bool { return !n.isPart() && n.name == p }))
	}
	drawnByInputs := map[int]bool{}
	for _, b := range inputs {
		g := givenDraw{b: b}
		for _, f := range b.outs() {
			d := slices.IndexFunc(names, func(n read) bool { return !n.isPart() && n.name == f.(clause.Free).Name })
			g.levels = append(g.levels, d)
			drawnByInputs[d] = true
		}
		out.given = append(out.given, g)
	}
	for _, dr := range draws(e.guard, names, known, lits) {
		if !drawnByInputs[dr.level] {
			out.draws = append(out.draws, dr)
		}
	}
	if w := witness(e.guard, names, known, lits); w == nil || !slices.ContainsFunc(w.levels, func(d int) bool { return drawnByInputs[d] }) {
		out.witness = w
	}
	if k := keyed(e.guard, names, known); k == nil || !slices.ContainsFunc(k.levels, func(d int) bool { return drawnByInputs[d] }) {
		out.keyed = k
	}
	out.finish()
	out.tests = pl.stateTests(sid, e, out)
	return out, nil
}

// finish keeps what the walk asks of p at every state: where each level
// is, the levels the @inputs give, the size and the fields that range.
func (p *plan) finish() {
	p.levelAt = make(map[string]int, len(p.levels))
	for d, l := range p.levels {
		p.levelAt[l.key] = d
	}
	given := map[int]bool{}
	for _, g := range p.given {
		for _, d := range g.levels {
			given[d] = true
		}
	}
	drawn := maps.Clone(given)
	for _, d := range p.reads {
		drawn[d] = true
	}
	p.groups = make([][]step, len(p.levels)+1)
	for _, s := range p.steps[:p.inside] {
		p.groups[s.depth] = append(p.groups[s.depth], s)
	}
	p.ranges = make([]bool, len(p.levels))
	for d := range p.levels {
		p.ranges[d] = !drawn[d]
	}
	p.sizes = make([]int, len(p.levels)+1)
	p.sizes[len(p.levels)] = 1
	for d := len(p.levels) - 1; d >= 0; d-- {
		p.sizes[d] = p.sizes[d+1]
		if !drawn[d] {
			p.sizes[d] *= len(p.levels[d].values)
		}
	}
	for d, l := range p.levels {
		if !given[d] {
			p.ranged = append(p.ranged, "?"+l.name.name)
		}
	}
}

// onDemand says whether the type of the field p of e is an
// on_demand_record.
func (pl *planner) onDemand(e *edge, p string) bool {
	d, ok := pl.types.domain(e.fieldType(p))
	return ok && !listable(d)
}

// fieldValues are the values the field p of e ranges over.
func (pl *planner) fieldValues(e *edge, p string) ([]*value.Value, error) {
	t := e.fieldType(p)
	vs, err := pl.types.carrier(t)
	if err != nil {
		return nil, &FieldError{Edge: e.describe(), Field: p, Reason: "is determined by nothing, so it ranges over its type " + t, Err: err}
	}
	return vs, nil
}

// recordParts is the shape of the records the field p ranges over, and the
// values each part at a path no equality determines ranges over; nil when
// its type does not say them. determined are the paths of the parts
// equalities determine.
func (pl *planner) recordParts(e *edge, p string, determined []path) (*recordShape, error) {
	t := e.fieldType(p)
	if t == anyType {
		return &recordShape{shape: anyShape(determined)}, nil
	}
	d, ok := pl.types.domain(t)
	if !ok {
		return nil, nil
	}
	return pl.shapeOf(e, p, t, d, determined, nil)
}

// anyShape is the shape of records of the type any whose parts at the
// paths determined are determined: the keys those paths go through, the
// shorter paths first, in the order the guard determines them. csdfirbmc
// orders paths of one length as its set of them iterates, which Python's
// hashing of strings varies from run to run, so no order agrees with it
// in every run.
func anyShape(determined []path) []shapeEntry {
	sorted := slices.Clone(determined)
	slices.SortStableFunc(sorted, func(a, b path) int { return len(a) - len(b) })
	var keys []*value.Value
	below := map[int][]path{}
	leaf := map[int]bool{}
	for _, p := range sorted {
		i := slices.IndexFunc(keys, func(k *value.Value) bool { return value.Equal(k, p[0]) })
		if i < 0 {
			i = len(keys)
			keys = append(keys, p[0])
		}
		if len(p) == 1 {
			leaf[i] = true
		} else {
			below[i] = append(below[i], p[1:])
		}
	}
	out := make([]shapeEntry, len(keys))
	for i, k := range keys {
		out[i] = shapeEntry{key: k}
		if !leaf[i] {
			out[i].sub, out[i].record = anyShape(below[i]), true
		}
	}
	return out
}

// shapeOf is the shape of the records of d, the type t of the field p or of
// its part at the path at, and the values each part at a path not in
// determined ranges over; nil when the type does not say them.
func (pl *planner) shapeOf(e *edge, p, t string, d protocol.Domain, determined []path, at path) (*recordShape, error) {
	where := p
	for _, k := range at {
		where += fmt.Sprintf("[%q]", k.Str())
	}
	var heads []*value.Value
	for _, q := range determined {
		heads = append(heads, q[0])
	}
	names, parts, ok := recordParts(d)
	if ok {
		has := func(k *value.Value) bool {
			return k.Kind() == value.KindString && slices.Contains(names, k.Str())
		}
		for _, k := range heads {
			if !has(k) {
				if !listable(d) {
					return nil, &FieldError{Edge: e.describe(), Field: where, Reason: fmt.Sprintf("has the part %s determined by the guard, which its type %s, an on_demand_record of the parts %s, has not; determine a part the type has, or add the part to the type",
						value.PythonStr(k), t, strings.Join(names, ", "))}
				}
				return nil, nil
			}
		}
		out := &recordShape{}
		for _, n := range names {
			k := value.String(n)
			var below []path
			for _, q := range determined {
				if value.Equal(q[0], k) && len(q) > 1 {
					below = append(below, q[1:])
				}
			}
			if len(below) > 0 {
				found, err := pl.shapeOf(e, p, t, parts[n], below, append(slices.Clip(at), k))
				if err != nil {
					return nil, err
				}
				if found == nil {
					return nil, nil
				}
				out.shape = append(out.shape, shapeEntry{key: k, sub: found.shape, record: true})
				for _, r := range found.ranging {
					out.ranging = append(out.ranging, ranging{path: append(path{k}, r.path...), values: r.values})
				}
				continue
			}
			out.shape = append(out.shape, shapeEntry{key: k})
			if slices.ContainsFunc(heads, func(h *value.Value) bool { return value.Equal(h, k) }) {
				continue
			}
			if !listable(parts[n]) {
				return nil, &FieldError{Edge: e.describe(), Field: where, Reason: fmt.Sprintf("has the part %s determined by nothing, though its type %s is an on_demand_record; let an equality of the guard determine it, the construct `eq` of %s[\"%s\"], as its glue writes it, or give the part a type that lists its values, such as record(…)",
					n, t, where, n)}
			}
			out.ranging = append(out.ranging, ranging{path: path{k}, values: *parts[n].Values})
		}
		return out, nil
	}
	if d.Values == nil || len(*d.Values) == 0 {
		return nil, nil
	}
	for _, q := range determined {
		if len(q) != 1 {
			return nil, nil
		}
	}
	for _, v := range *d.Values {
		if v.Kind() != value.KindMap || !sameKeys(v, heads) {
			return nil, nil
		}
	}
	out := &recordShape{}
	for k := range (*d.Values)[0].InOrder() {
		out.shape = append(out.shape, shapeEntry{key: k})
	}
	return out, nil
}

// sameKeys says whether the keys of the map m are keys, as sets.
func sameKeys(m *value.Value, keys []*value.Value) bool {
	for _, k := range keys {
		if _, ok := m.Get(k); !ok {
			return false
		}
	}
	for k := range m.Entries() {
		if !slices.ContainsFunc(keys, func(j *value.Value) bool { return value.Equal(j, k) }) {
			return false
		}
	}
	return true
}

// size is how many values the levels give in all, but those of the
// fields the @inputs of p give and those their inputs read, which the
// count of the valuations sums over (csdfbmc/explore.py, _Plan.size).
func (p *plan) size() int { return p.sizes[0] }

// sizeFrom is size of the levels from the depth d on.
func (p *plan) sizeFrom(d int) int { return p.sizes[d] }

// prefixed is the values of the levels of p a prefix gives, by their
// names' keys.
type prefixed struct {
	p      *plan
	prefix []*value.Value
}

// get is the value the prefix gives the level of the key, if it gives one.
func (r prefixed) get(key string) (*value.Value, bool) {
	i, ok := r.p.levelAt[key]
	if !ok || i >= len(r.prefix) {
		return nil, false
	}
	return r.prefix[i], true
}

// param is the value of the received field f the levels, by rngs, or
// the steps, in bound, give; ok is false when neither gives one.
func (p *plan) param(f string, rngs prefixed, bound map[string]*value.Value) (v *value.Value, ok bool) {
	if s, ok := p.records[f]; ok {
		return assembleRecord(s, rngs, nil, false), true
	}
	if v, ok := rngs.get(f); ok {
		return v, true
	}
	v, ok = bound[f]
	return v, ok
}

// params are the values of the fields of e the levels, by rngs, and the
// steps have bound (param), added to out, which it gives.
func (p *plan) params(out map[string]*value.Value, rngs prefixed, bound map[string]*value.Value) map[string]*value.Value {
	for _, f := range p.received {
		if v, ok := p.param(f, rngs, bound); ok {
			out[f] = v
		}
	}
	return out
}

// withReads is shape, the shape of the record at name, with the key of
// the read of each part.
func withReads(name read, shape []shapeEntry) []shapeEntry {
	out := slices.Clone(shape)
	for i, s := range out {
		n := name.with(s.key)
		out[i].read = n.key()
		if s.record {
			out[i].sub = withReads(n, s.sub)
		}
	}
	return out
}

// assembleRecord is the record of its parts in shape, a shape withReads
// gives, that range, in rngs, or are bound, in bound, in the order of the
// keys of shape; a part whose shape is a record is assembled the same way.
// soFar: whether the steps are still binding the parts, so that a part
// whose shape is a record and that holds no part yet is left out.
func assembleRecord(shape []shapeEntry, rngs prefixed, bound map[string]*value.Value, soFar bool) *value.Value {
	var entries []value.Entry
	for _, s := range shape {
		if s.record {
			r := assembleRecord(s.sub, rngs, bound, soFar)
			if r.Len() > 0 || !soFar {
				entries = append(entries, value.Entry{Key: s.key, Val: r})
			}
			continue
		}
		if v, ok := rngs.get(s.read); ok {
			entries = append(entries, value.Entry{Key: s.key, Val: v})
		} else if v, ok := bound[s.read]; ok {
			entries = append(entries, value.Entry{Key: s.key, Val: v})
		}
	}
	return value.Map(entries...)
}

// partsSoFar is the record f holds of the parts that range in the prefix
// and those the steps have bound.
func (p *plan) partsSoFar(f string, rngs prefixed, bound map[string]*value.Value) *value.Value {
	return assembleRecord(p.shapes[f], rngs, bound, true)
}

// inType says whether v is one of the type e's channel declares of the
// field f, or, given a path, of the part at path of that type.
func (pl *planner) inType(e *edge, f string, v *value.Value, at path) (bool, error) {
	t := e.fieldType(f)
	if t == anyType {
		return true, nil
	}
	d, ok := pl.types.domain(t)
	if !ok {
		return false, &FieldError{Edge: e.describe(), Field: f, Reason: "is bound by an equality of the guard, of the type " + t, Err: errNoType(t)}
	}
	for _, k := range at {
		names, parts, ok := recordParts(d)
		if !ok {
			return true, nil
		}
		if k.Kind() != value.KindString || !slices.Contains(names, k.Str()) {
			return false, nil
		}
		d = parts[k.Str()]
	}
	return isValueOf(d, v), nil
}

// stepHolds says whether the i-th conjunct of e's guard holds of before,
// the state with the fields the levels, by rngs, and the steps before
// bound: an equality that binds computes its term and adds what it binds
// to bound, and the field to before, telling tell it evaluated the conjunct
// (csdfbmc/explore.py, _step).
func (pl *planner) stepHolds(e *edge, p *plan, i int, b *bind, rngs prefixed, bound, before map[string]*value.Value, tell func()) (bool, error) {
	if b == nil {
		ok, err := pl.ev.allHold(e.guard[i:i+1], scope{before: before}, tell)
		if err != nil {
			return false, fmt.Errorf("%s: %w", e.describe(), err)
		}
		return ok, nil
	}
	tell()
	v, err := pl.ev.value(b.term, scope{before: before})
	if errors.Is(err, errMissing) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", e.describe(), err)
	}
	if ok, err := pl.inType(e, b.field, v, b.path); err != nil || !ok {
		return false, err
	}
	if len(b.path) == 0 {
		bound[b.key] = v
		before[b.field] = v
		return true, nil
	}
	bound[b.key] = v
	before[b.field] = p.partsSoFar(b.field, rngs, bound)
	if p.lastPart[b.field] == i {
		if ok, err := pl.inType(e, b.field, before[b.field], nil); err != nil || !ok {
			return false, err
		}
		bound[read{name: b.field}.key()] = before[b.field]
	}
	return true, nil
}

// offers gives yield the values before the step: of the variables of the
// state sid, vars, and of the fields e receives, in the order of the product of the values the fields
// range over, those the leading steps of the guard reject dropped
// (csdfbmc/explore.py, _guarded_offers); p.rest is the caller's.
func (pl *planner) offers(sid string, vars []*value.Value, e *edge, p *plan, yield func(before map[string]*value.Value) (bool, error)) (int, error) {
	obs := pl.ev.obs
	// stepAt asks the group of steps at the depth of the prefix.
	stepAt := func(prefix []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
		steps := p.groups[len(prefix)]
		failedAt, ok, err := pl.stepsHold(sid, vars, e, p, prefix, bound, steps, obs.conjunct)
		if err != nil {
			return nil, "", err
		}
		if !ok {
			return nil, conjunctKind(e.guard, steps[failedAt]), nil
		}
		return bound, "", nil
	}
	levels := make([]levelFn, len(p.levels))
	if p.keyed != nil {
		drawn, err := pl.keyedLevels(sid, vars, p, p.keyed)
		if err != nil {
			return 0, err
		}
		for d, l := range drawn {
			levels[d] = l
		}
	}
	for _, dr := range p.draws {
		l, err := pl.drawn(sid, vars, p, dr)
		if err != nil {
			return 0, err
		}
		levels[dr.level] = l
	}
	if p.witness != nil {
		drawn, err := pl.witnessed(sid, vars, p, p.witness)
		if err != nil {
			return 0, err
		}
		for d, l := range drawn {
			levels[d] = l
		}
	}
	if (len(p.given) == 0 || len(p.reads) > 0) && p.dead(vars) {
		// No input function was asked: one valuation, or none of a
		// function asked per value of the fields it reads.
		n := 1
		if len(p.given) > 0 {
			n = 0
		}
		return dropEdge(obs, p, n), nil
	}
	for d, l := range p.fixedLevels() {
		if levels[d] == nil {
			levels[d] = l
		}
	}
	valuations := func() int { return 1 }
	tl := tally{obs: obs, p: p, agreeing: one}
	if len(p.given) > 0 {
		in, err := pl.inputLevels(sid, vars, e, p)
		if err != nil {
			return 0, err
		}
		for d, l := range in.levels {
			levels[d] = l
		}
		valuations, tl.agreeing = in.count, in.agreeing
	}
	if p.dead(vars) {
		return dropEdge(obs, p, valuations()), nil
	}
	steps := make([]stepFn, len(levels)+1)
	for d, g := range p.groups {
		if len(g) > 0 {
			steps[d] = stepAt
		}
	}
	rejected := func(prefix []*value.Value, kind string) {
		tl.dropped(kind, prefix, len(prefix), 1)
	}
	kept := func(prefix, values []*value.Value) {
		if d := len(prefix); p.ranges[d] {
			tl.dropped(report.PrunedDrawn, prefix, d+1, len(p.levels[d].values)-len(values))
		}
	}
	err := prunedProduct(levels, steps, rejected, kept, func(prefix []*value.Value, bound map[string]*value.Value) (bool, error) {
		return yield(p.params(pl.m.stateBefore(sid, vars, len(p.received)), prefixed{p, prefix}, bound))
	})
	return valuations(), err
}

// dropEdge tells obs that the dead edge of p dropped each value of its
// fields with each of the valuations of its input functions, and gives
// valuations, as offers counts them.
func dropEdge(obs observer, p *plan, valuations int) int {
	tally{obs: obs, p: p, agreeing: one}.dropped(report.PrunedEdge, nil, 0, valuations)
	return valuations
}

// tally tells obs what the pruning steps of p drop, working the number
// out only when obs counts: each value of the levels from a depth on,
// with each valuation of the input functions agreeing with the prefix
// before it.
type tally struct {
	obs      observer
	p        *plan
	agreeing func(prefix []*value.Value) int
}

// one is how many valuations of the input functions agree with any prefix
// when the edge reads none: one, the valuation of nothing.
func one([]*value.Value) int { return 1 }

// dropped tells the observer that a pruning step of kind dropped, after
// prefix, times the values of the levels from the depth from on.
func (t tally) dropped(kind string, prefix []*value.Value, from, times int) {
	if !t.obs.counts() {
		return
	}
	t.obs.pruned(kind, times*t.p.sizeFrom(from)*t.agreeing(prefix))
}

// fixedLevels are the levels of p, each giving its values whatever the
// prefix, made once.
func (p *plan) fixedLevels() []levelFn {
	if p.fixed == nil {
		p.fixed = make([]levelFn, len(p.levels))
		for d, l := range p.levels {
			vs := l.values
			p.fixed[d] = func([]*value.Value) ([]*value.Value, error) { return vs, nil }
		}
	}
	return p.fixed
}

// stepsHold says whether steps of e's guard hold of the state sid holding
// vars with the fields the levels give by prefix and the steps before
// bound, adding what they bind to bound and telling tell of each
// conjunct evaluated (stepHolds); failedAt is the place among steps of
// the one that did not hold.
func (pl *planner) stepsHold(sid string, vars []*value.Value, e *edge, p *plan, prefix []*value.Value, bound map[string]*value.Value, steps []step, tell func()) (failedAt int, ok bool, err error) {
	rngs := prefixed{p, prefix}
	before := p.params(pl.m.stateBefore(sid, vars, len(p.received)), rngs, bound)
	for f := range p.lastPart {
		if _, given := p.param(f, rngs, bound); !given || !slices.Contains(p.received, f) {
			before[f] = p.partsSoFar(f, rngs, bound)
		}
	}
	for i, s := range steps {
		ok, err := pl.stepHolds(e, p, s.place, s.b, rngs, bound, before, tell)
		if err != nil || !ok {
			return i, false, err
		}
	}
	return 0, true, nil
}

// conjunctKind is the kind of the conjunct of guard s asks, as
// report.EdgeStats.PrunedBy counts what it rejected: "bound" for an equality
// binding a field, "atom", "exists", or the builtin's word without @.
func conjunctKind(guard []formula, s step) string {
	if s.b != nil {
		return "bound"
	}
	switch f := guard[s.place].(type) {
	case *atom:
		return "atom"
	case exists:
		return "exists"
	case builtin:
		return string(f.op)
	}
	return "conjunct"
}

// dead says whether no value of the fields e receives passes the guard
// from the state holding vars, told before they range by the leading
// steps that test a field against a map of the state, which no step
// before fails with an error (p.tests): the construct `at` of m[f], whose entries are
// instances at none of its states, f ∈ m, of whose keys f has no value,
// f ∉ m, of whose keys f has every value. An input function whose inputs
// read the fields would be asked before a step deeper than their levels,
// so such a step tells nothing.
func (p *plan) dead(vars []*value.Value) bool {
	for _, t := range p.tests {
		alive, ok := t.passes(p.levels[t.level].values, vars[t.at])
		if !ok {
			return false
		}
		if !alive {
			return t.telling
		}
	}
	return false
}

// stateTest is a leading step that tests the whole field at a level
// against the map of the state at a place among its variables, by @at of
// states, ∈ or ∉; telling when no input function reads fields before it.
type stateTest struct {
	op      clause.Op
	states  []string
	level   int
	at      int
	telling bool
}

// stateTests are the leading steps of p, in the order the product asks
// them, up to the first that is no stateTest of e from the state sid.
func (pl *planner) stateTests(sid string, e *edge, p *plan) []stateTest {
	last := -1
	if len(p.reads) > 0 {
		last = slices.Max(p.reads)
	}
	var out []stateTest
	for _, s := range p.steps[:p.inside] {
		b, isBuiltin := e.guard[s.place].(builtin)
		if s.b != nil || !isBuiltin {
			return out
		}
		var key, m clause.Term
		switch b.op {
		case clause.OpAt:
			ix, isIndex := b.args[0].(clause.Index)
			if !isIndex {
				return out
			}
			key, m = ix.Key, ix.Map
		case clause.OpIn, clause.OpNotIn:
			key, m = b.args[0], b.args[1]
		default:
			return out
		}
		f, isFree := key.(clause.Free)
		mf, mapFree := m.(clause.Free)
		if !isFree || !mapFree || f.Primed || mf.Primed || slices.ContainsFunc(e.fields, func(x core.Field) bool { return x.Name == mf.Name }) {
			return out
		}
		d, isLevel := p.levelAt[f.Name]
		at := slices.Index(pl.m.vars[sid], mf.Name)
		if !isLevel || len(p.levels[d].values) == 0 || at < 0 {
			return out
		}
		out = append(out, stateTest{op: b.op, states: b.states, level: d, at: at, telling: last < 0 || s.depth <= last+1})
	}
	return out
}

// passes says whether some value of values passes t, m the value of its
// map; ok is false when m is no map or a value fails t with an error.
func (t stateTest) passes(values []*value.Value, m *value.Value) (alive, ok bool) {
	if m.Kind() != value.KindMap {
		return false, false
	}
	for _, v := range values {
		got, has := m.Get(v)
		switch t.op {
		case clause.OpIn:
			alive = alive || has
		case clause.OpNotIn:
			alive = alive || !has
		case clause.OpAt:
			if !has {
				continue
			}
			if got.Kind() != value.KindRec {
				return false, false
			}
			alive = alive || slices.Contains(t.states, got.State())
		}
	}
	return alive, true
}

// inputLevels are the levels of the fields the @inputs of p give, drawn
// from the valuations their functions return of the state sid holding
// vars, joined on the fields more than one gives
// (csdfbmc/explore.py, _input_levels). An input function whose inputs
// read received fields, as a promoted one reads m[k], is asked per value
// of them, whose levels come first, and only once the steps at their
// depths, the @at of the instance among them, held of it.
func (pl *planner) inputLevels(sid string, vars []*value.Value, e *edge, p *plan) (*inputDraw, error) {
	if len(p.reads) == 0 {
		levels, entries, err := pl.joinedLevels(sid, vars, e, p, nil)
		if err != nil {
			return nil, err
		}
		return &inputDraw{p: p, levels: levels, asked: []askedInputs{{entries: entries}}}, nil
	}
	last := slices.Max(p.reads)
	var first []step
	for _, s := range p.steps[:p.inside] {
		if s.depth <= last+1 {
			first = append(first, s)
		}
	}
	out := &inputDraw{p: p, levels: map[int]levelFn{}}
	at := func(read []*value.Value) (map[int]levelFn, error) {
		if i := slices.IndexFunc(out.asked, func(a askedInputs) bool { return slices.EqualFunc(a.read, read, value.Equal) }); i >= 0 {
			return out.asked[i].levels, nil
		}
		params := map[string]*value.Value{}
		for i, d := range p.reads {
			params[p.levels[d].name.name] = read[i]
		}
		levels, entries, err := pl.joinedLevels(sid, vars, e, p, params)
		if err != nil {
			return nil, err
		}
		out.asked = append(out.asked, askedInputs{read: read, levels: levels, entries: entries})
		return levels, nil
	}
	level := func(prefix []*value.Value, d int) ([]*value.Value, error) {
		_, ok, err := pl.stepsHold(sid, vars, e, p, prefix[:last+1], map[string]*value.Value{}, first, func() {})
		if err != nil || !ok {
			return nil, err
		}
		read := make([]*value.Value, len(p.reads))
		for i, r := range p.reads {
			read[i] = prefix[r]
		}
		levels, err := at(read)
		if err != nil {
			return nil, err
		}
		return levels[d](prefix)
	}
	for _, g := range p.given {
		for _, d := range g.levels {
			out.levels[d] = func(prefix []*value.Value) ([]*value.Value, error) { return level(prefix, d) }
		}
	}
	return out, nil
}

// inputDraw is what the input functions of a plan p gave at a state: the
// levels of the fields they give, and what they were asked so far, the
// values of the fields their inputs read and the entries of the join.
type inputDraw struct {
	p      *plan
	levels map[int]levelFn
	asked  []askedInputs
}

type askedInputs struct {
	read    []*value.Value
	levels  map[int]levelFn
	entries []map[int]*value.Value
}

// count is how many valuations the input functions gave in all, summed
// over the values of the fields their inputs read.
func (in *inputDraw) count() int {
	n := 0
	for _, a := range in.asked {
		n += len(a.entries)
	}
	return n
}

// agreeing is how many of the valuations agree with prefix on the
// levels it gives: of the fields the inputs read and those the
// valuations give.
func (in *inputDraw) agreeing(prefix []*value.Value) int {
	n := 0
	for _, a := range in.asked {
		agree := true
		for i, r := range in.p.reads {
			if r < len(prefix) && !value.Equal(a.read[i], prefix[r]) {
				agree = false
				break
			}
		}
		if !agree {
			continue
		}
		for _, x := range a.entries {
			if agreesWith(x, prefix) {
				n++
			}
		}
	}
	return n
}

// joinedLevels are the levels of the fields the @inputs of p give, of the
// valuations their functions return of the state sid holding vars and the
// received fields params, joined (joined), and the entries of the join.
func (pl *planner) joinedLevels(sid string, vars []*value.Value, e *edge, p *plan, params map[string]*value.Value) (map[int]levelFn, []map[int]*value.Value, error) {
	var given []givenValuations
	var drawn []int
	for _, g := range p.given {
		got, err := pl.valuations(sid, vars, e, g.b, params)
		if err != nil {
			return nil, nil, err
		}
		given = append(given, givenValuations{depths: g.levels, valuations: got})
		for _, d := range g.levels {
			if !slices.Contains(drawn, d) {
				drawn = append(drawn, d)
			}
		}
	}
	entries := joined(given)
	values := map[int][]*value.Value{}
	for _, d := range drawn {
		values[d] = []*value.Value{}
		for _, x := range entries {
			if !slices.ContainsFunc(values[d], func(v *value.Value) bool { return value.Equal(v, x[d]) }) {
				values[d] = append(values[d], x[d])
			}
		}
	}
	return entryLevels(values, entries), entries, nil
}

// valuations are the valuations the input function of b returns of the
// state sid holding vars, each of a value of its field's type; a value
// outside it, or a valuation of another number of values, breaches the
// precondition an input function is under (docs/NEXT_STATE_FUNCTIONS.md,
// Precondition), and stops the walk (csdfbmc/explore.py, _valuations).
func (pl *planner) valuations(sid string, vars []*value.Value, e *edge, b builtin, params map[string]*value.Value) ([][]*value.Value, error) {
	ins, err := pl.ev.values(b.ins(), scope{before: pl.m.before(sid, vars, params)})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.describe(), err)
	}
	got, err := pl.ev.atoms.inputs(b.function, ins)
	if err != nil {
		return nil, err
	}
	outs := b.outs()
	for _, v := range got {
		if len(v) != len(outs) {
			names := make([]string, len(outs))
			for i, f := range outs {
				names[i] = f.(clause.Free).Name
			}
			return nil, fmt.Errorf("%s: the input function %s returned %s, %d values for the %d fields %s",
				e.describe(), b.function, value.PythonList(v), len(v), len(outs), strings.Join(names, ", "))
		}
		for i, x := range v {
			f := outs[i].(clause.Free).Name
			ok, err := pl.inType(e, f, x, nil)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, fmt.Errorf("%s: the input function %s returned the value %s of the field %s, which is no value of its type %s; an input function returns values of its fields' types",
					e.describe(), b.function, value.PythonEncodedRepr(x), f, e.fieldType(f))
			}
		}
	}
	return got, nil
}

// mapAt is the value of the term m over the state when it is a map; nil
// when it is not one, or reading it reads an entry its map has not or
// fails as a term (TermError); any other error is the caller's.
func (pl *planner) mapAt(sid string, vars []*value.Value, m clause.Term) (*value.Value, error) {
	v, err := pl.ev.value(m, scope{before: pl.m.before(sid, vars, nil)})
	var te *TermError
	if errors.Is(err, errMissing) || errors.As(err, &te) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if v.Kind() != value.KindMap {
		return nil, nil
	}
	return v, nil
}

// drawn is the level dr.level drawn from the map dr.m is at: its values
// the map has as keys, in their order; the whole level when the term is no
// map.
func (pl *planner) drawn(sid string, vars []*value.Value, p *plan, dr draw) (levelFn, error) {
	vs := p.levels[dr.level].values
	mv, err := pl.mapAt(sid, vars, dr.m)
	if err != nil {
		return nil, err
	}
	if mv == nil {
		return func([]*value.Value) ([]*value.Value, error) { return vs, nil }, nil
	}
	kept := keysAmong(vs, mv)
	return func([]*value.Value) ([]*value.Value, error) { return kept, nil }, nil
}

// keyedLevels are the levels of the parts of k's field drawn from the keys
// of its map; none when the term is no map. It asks no input function:
// offers makes these levels before it tells a dead edge, and asks the
// input functions (inputLevels) only after.
func (pl *planner) keyedLevels(sid string, vars []*value.Value, p *plan, k *keyedDraw) (map[int]levelFn, error) {
	mv, err := pl.mapAt(sid, vars, k.m)
	if err != nil {
		return nil, err
	}
	if mv == nil {
		return nil, nil
	}
	var entries []map[int]*value.Value
	for key := range mv.Entries() {
		if key.Kind() != value.KindMap {
			continue
		}
		e := map[int]*value.Value{}
		ok := true
		for i, d := range k.levels {
			v, has := key.Get(k.keys[i])
			if !has {
				ok = false
				break
			}
			e[d] = v
		}
		if ok {
			entries = append(entries, e)
		}
	}
	values := map[int][]*value.Value{}
	for _, d := range k.levels {
		values[d] = p.levels[d].values
	}
	return entryLevels(values, entries), nil
}

// witnessed are the levels wd binds drawn from the entries of its map;
// none when the term is no map, the type has no carrier, or a term fails
// as a term (TermError); an unlistable type and any other error are the
// caller's.
func (pl *planner) witnessed(sid string, vars []*value.Value, p *plan, wd *witnessDraw) (map[int]levelFn, error) {
	before := pl.m.before(sid, vars, nil)
	mv, err := pl.mapAt(sid, vars, wd.m)
	if err != nil {
		return nil, err
	}
	if mv == nil {
		return nil, nil
	}
	js, err := pl.ev.carrier(wd.typ)
	var unlistable *UnlistableError
	if errors.As(err, &unlistable) {
		return nil, err
	}
	if err != nil {
		return nil, nil
	}
	var entries []map[int]*value.Value
	for _, j := range js {
		if _, ok := mv.Get(j); !ok {
			continue
		}
		e := map[int]*value.Value{}
		missing := false
		for i, t := range wd.terms {
			v, err := pl.ev.value(t, scope{before: before, bound: []*value.Value{j}})
			if errors.Is(err, errMissing) {
				missing = true
				break
			}
			var te *TermError
			if errors.As(err, &te) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			e[wd.levels[i]] = v
		}
		if !missing {
			entries = append(entries, e)
		}
	}
	values := map[int][]*value.Value{}
	for _, d := range wd.levels {
		values[d] = p.levels[d].values
	}
	return entryLevels(values, entries), nil
}

// agreesWith says whether the entry x of a join gives the values prefix
// gives at the depths of both.
func agreesWith(x map[int]*value.Value, prefix []*value.Value) bool {
	for d, v := range x {
		if d < len(prefix) && !value.Equal(v, prefix[d]) {
			return false
		}
	}
	return true
}
