package explore

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v12/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v12/csdf/clause"
	"github.com/google/go-cmp/cmp"
)

// The tests of csdfbmc/tests/test_determine.py, ported.

// keyLits are the literals of the keys the tests write, each a string.
var keyLits = func() map[string]*value.Value {
	out := map[string]*value.Value{}
	for _, k := range []string{"a", "b", "c", "d", "e", "k", "u", "x", "y", "z", "id"} {
		out[strconv.Quote(k)] = value.String(k)
	}
	return out
}()

var (
	tv, tw, tn = free("v"), free("w"), free("n")
	tm, tr     = free("m"), free("r")
	j0         = clause.Bound{Index: 0}
)

// part is f[k], or f[k][j]… for more keys, with literal keys.
func part(f string, keys ...string) clause.Term {
	var t clause.Term = free(f)
	for _, k := range keys {
		t = clause.Index{Map: t, Key: clause.Lit{Text: strconv.Quote(k)}}
	}
	return t
}

func fld(t clause.Term, name string) clause.Term { return clause.Field{Of: t, Name: name} }
func idx(m, k clause.Term) clause.Term           { return clause.Index{Map: m, Key: k} }
func app(fn string, args ...clause.Term) clause.Term {
	return clause.App{Fn: fn, Args: args}
}
func in(t, m clause.Term) formula    { return builtin{op: clause.OpIn, args: []clause.Term{t, m}} }
func notIn(t, m clause.Term) formula { return builtin{op: clause.OpNotIn, args: []clause.Term{t, m}} }

// other is a conjunct that reads ts and binds nothing.
func other(ts ...clause.Term) formula {
	return builtin{op: clause.OpAt, args: ts, states: []string{"s"}}
}

// reading is a conjunct that reads ts and binds nothing, as a membership.
func reading(ts ...clause.Term) formula { return builtin{op: clause.OpIn, args: ts} }

func some(typ string, body ...formula) formula { return exists{typ: typ, body: body} }

// lv is the level of the field f, or of its part at keys.
func lv(f string, keys ...string) read {
	r := read{name: f}
	for _, k := range keys {
		r = r.with(value.String(k))
	}
	return r
}

// termText is t as the tests write it, a bound index as $x.
func termText(t clause.Term) string {
	switch t := t.(type) {
	case clause.Bound:
		return "$x"
	case clause.Index:
		return termText(t.Map) + "[" + termText(t.Key) + "]"
	case clause.Field:
		return termText(t.Of) + "." + t.Name
	case clause.App:
		args := make([]string, len(t.Args))
		for i, a := range t.Args {
			args[i] = termText(a)
		}
		return t.Fn + "(" + strings.Join(args, ", ") + ")"
	}
	return show(t)
}

func bindText(b *bind) string {
	if b == nil {
		return "-"
	}
	var keys []string
	for _, k := range b.path {
		keys = append(keys, k.Str())
	}
	return b.field + "/" + strings.Join(keys, ".") + "=" + termText(b.term)
}

func bindsText(binds []*bind) map[int]string {
	out := map[int]string{}
	for i, b := range binds {
		if b != nil {
			out[i] = bindText(b)
		}
	}
	return out
}

func readsText(s readSet) []string {
	var out []string
	for _, r := range s {
		var keys []string
		for _, k := range r.path {
			keys = append(keys, k.Str())
		}
		out = append(out, strings.Join(append([]string{r.name}, keys...), "."))
	}
	slices.Sort(out)
	return out
}

func set(names ...string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out
}

func TestDetermineGivesTheEqualitiesThatBindAFieldByTheirPlaces(t *testing.T) {
	bv := func(keys []string, term clause.Term) string {
		return bindText(&bind{field: "v", path: lv("v", keys...).path, term: term})
	}
	bw := func(term clause.Term) string { return bindText(&bind{field: "w", term: term}) }
	tests := map[string]struct {
		guard []formula
		want  map[int]string
	}{
		"an equality over the state":                 {[]formula{eq(tv, tn)}, map[int]string{0: bv(nil, tn)}},
		"either side":                                {[]formula{eq(tn, tv)}, map[int]string{0: bv(nil, tn)}},
		"after a conjunct over the state":            {[]formula{other(tn), eq(tv, tn)}, map[int]string{1: bv(nil, tn)}},
		"after a conjunct over a later field":        {[]formula{other(tw), eq(tv, tn)}, map[int]string{1: bv(nil, tn)}},
		"after a conjunct that reads the field":      {[]formula{other(tv), eq(tv, tn)}, map[int]string{1: bv(nil, tn)}},
		"a field read before, bound":                 {[]formula{other(tw), eq(tv, tw)}, map[int]string{1: bw(tv)}},
		"a term over the field itself":               {[]formula{eq(tv, idx(tv, tn))}, map[int]string{}},
		"a term over a value after the step":         {[]formula{eq(tv, primed("n"))}, map[int]string{}},
		"a term over an unknown name":                {[]formula{eq(tv, free("z"))}, map[int]string{}},
		"two fields, the later bound to the earlier": {[]formula{eq(tv, tw)}, map[int]string{0: bw(tv)}},
		"the first equality of a field":              {[]formula{eq(tv, tn), eq(tv, tw)}, map[int]string{0: bv(nil, tn), 1: bw(tv)}},
		"a field bound reads as bound":               {[]formula{eq(tv, tn), eq(tw, tv)}, map[int]string{0: bv(nil, tn), 1: bw(tv)}},
		"parts": {[]formula{eq(part("v", "x"), tn), eq(part("v", "y"), tn)},
			map[int]string{0: bv([]string{"x"}, tn), 1: bv([]string{"y"}, tn)}},
		"parts apart by a conjunct over others": {[]formula{eq(part("v", "x"), tn), other(tn, tw), eq(part("v", "y"), tn)},
			map[int]string{0: bv([]string{"x"}, tn), 2: bv([]string{"y"}, tn)}},
		"a part after a conjunct that reads the field": {[]formula{eq(part("v", "x"), tn), other(tv), eq(part("v", "y"), tn)},
			map[int]string{0: bv([]string{"x"}, tn), 2: bv([]string{"y"}, tn)}},
		"parts written as fields": {[]formula{eq(fld(tv, "x"), tn), eq(part("v", "y"), tn)},
			map[int]string{0: bv([]string{"x"}, tn), 1: bv([]string{"y"}, tn)}},
		"a key bound once":          {[]formula{eq(part("v", "x"), tn), eq(part("v", "x"), tn)}, map[int]string{0: bv([]string{"x"}, tn)}},
		"the whole after its parts": {[]formula{eq(part("v", "x"), tn), eq(tv, tn)}, map[int]string{0: bv([]string{"x"}, tn)}},
		"a part over another part": {[]formula{eq(part("v", "y"), idx(tn, part("v", "x")))},
			map[int]string{0: bv([]string{"y"}, idx(tn, part("v", "x")))}},
		"a part over itself": {[]formula{eq(part("v", "x"), idx(tn, part("v", "x")))}, map[int]string{}},
		"a part after a conjunct that reads another part": {[]formula{reading(part("v", "x")), eq(part("v", "y"), tn)},
			map[int]string{1: bv([]string{"y"}, tn)}},
		"a part after a conjunct that reads it": {[]formula{reading(part("v", "x")), eq(part("v", "x"), tn)}, map[int]string{1: bv([]string{"x"}, tn)}},
		"a part a binding read before": {[]formula{eq(part("v", "y"), part("v", "x")), eq(part("v", "x"), tn)},
			map[int]string{0: bv([]string{"y"}, part("v", "x"))}},
		"the whole after a conjunct that reads a part": {[]formula{reading(part("v", "x")), eq(tv, tn)}, map[int]string{1: bv(nil, tn)}},
		"a field a binding read before":                {[]formula{eq(tw, tv), eq(tv, tn)}, map[int]string{0: bw(tv)}},
		"a part of a part":                             {[]formula{eq(part("v", "x", "y"), tn)}, map[int]string{0: bv([]string{"x", "y"}, tn)}},
		"a part of a part written as fields":           {[]formula{eq(fld(fld(tv, "x"), "y"), tn)}, map[int]string{0: bv([]string{"x", "y"}, tn)}},
		"parts of a part": {[]formula{eq(part("v", "x", "y"), tn), eq(part("v", "x", "z"), tn), eq(part("v", "u"), tn)},
			map[int]string{0: bv([]string{"x", "y"}, tn), 1: bv([]string{"x", "z"}, tn), 2: bv([]string{"u"}, tn)}},
		"a part of a part over another": {[]formula{eq(part("v", "x", "y"), part("v", "x", "z"))},
			map[int]string{0: bv([]string{"x", "y"}, part("v", "x", "z"))}},
		"a part of a part over the part":  {[]formula{eq(part("v", "x", "y"), idx(tn, part("v", "x")))}, map[int]string{}},
		"a part after a part of it":       {[]formula{eq(part("v", "x", "y"), tn), eq(part("v", "x"), tn)}, map[int]string{0: bv([]string{"x", "y"}, tn)}},
		"a part of a part after the part": {[]formula{eq(part("v", "x"), tn), eq(part("v", "x", "y"), tn)}, map[int]string{0: bv([]string{"x"}, tn)}},
		"a part of a part a binding read before": {[]formula{eq(part("v", "u"), part("v", "x", "y")), eq(part("v", "x", "y"), tn)},
			map[int]string{0: bv([]string{"u"}, part("v", "x", "y"))}},
		"a part of a part a binding before reads the part of": {[]formula{eq(part("v", "u"), part("v", "x")), eq(part("v", "x", "y"), tn)},
			map[int]string{0: bv([]string{"u"}, part("v", "x"))}},
		"three keys deep":                         {[]formula{eq(part("v", "x", "y", "z"), tn)}, map[int]string{0: bv([]string{"x", "y", "z"}, tn)}},
		"a part of a part with a key not literal": {[]formula{eq(idx(part("v", "x"), tn), tn)}, map[int]string{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := determine(tc.guard, []string{"v", "w"}, set("n"), nil, keyLits)

			// Assert
			if d := cmp.Diff(tc.want, bindsText(got)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestDetermineBindsNoFieldThatRanges(t *testing.T) {
	// Execute
	got := determine([]formula{eq(tv, tn)}, []string{"v"}, set("n"), set("v"), keyLits)

	// Assert
	if d := cmp.Diff(map[int]string{}, bindsText(got)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func stepsText(steps []step) []string {
	out := make([]string, len(steps))
	for i, s := range steps {
		out[i] = fmt.Sprintf("%d %d %s", s.depth, s.place, bindText(s.b))
	}
	return out
}

func TestPlaceMakesEachConjunctAStepAtTheShallowestDepthWhatItReadsAllows(t *testing.T) {
	x := &bind{field: "v", path: lv("v", "x").path, term: tn}
	y := &bind{field: "v", path: lv("v", "y").path, term: tw}
	vw := &bind{field: "v", term: tw}
	vn := &bind{field: "v", term: tn}
	wv := &bind{field: "w", term: tv}
	tk := free("k")
	kv := &bind{field: "k", term: tv}
	xw := &bind{field: "v", path: lv("v", "x").path, term: tw}
	yn := &bind{field: "v", path: lv("v", "y").path, term: tn}
	tests := map[string]struct {
		guard  []formula
		binds  map[int]*bind
		levels []read
		want   []string
		inside int
	}{
		"no levels, so the caller's":               {[]formula{other(tn)}, nil, nil, []string{"0 0 -"}, 0},
		"the depth of the field read":              {[]formula{other(tn), other(tw)}, nil, []read{lv("v"), lv("w")}, []string{"0 0 -", "2 1 -"}, 1},
		"a shallower conjunct before a deeper one": {[]formula{other(tw), other(tv)}, nil, []read{lv("v"), lv("w")}, []string{"1 1 -", "2 0 -"}, 1},
		"a binding from a shallow field before a deeper conjunct": {[]formula{other(tw), eq(tk, tv), other(tk)}, map[int]*bind{1: kv}, []read{lv("v"), lv("w")},
			[]string{"1 1 " + bindText(kv), "1 2 -", "2 0 -"}, 2},
		"a term over a field a deeper binding binds, after it": {[]formula{eq(tv, tw), eq(tk, tv)}, map[int]*bind{0: vw, 1: kv}, []read{lv("n"), lv("w")},
			[]string{"2 0 " + bindText(vw), "2 1 " + bindText(kv)}, 2},
		"the last part after a deeper part": {[]formula{eq(part("v", "x"), tw), eq(part("v", "y"), tn)}, map[int]*bind{0: xw, 1: yn}, []read{lv("w")},
			[]string{"1 0 " + bindText(xw), "1 1 " + bindText(yn)}, 2},
		"a binding at the last depth is asked": {[]formula{other(tw), eq(tv, tw), other(tv)}, map[int]*bind{1: vw}, []read{lv("w")},
			[]string{"1 0 -", "1 1 " + bindText(vw), "1 2 -"}, 2},
		"a term over a field bound before": {[]formula{eq(tv, tn), eq(tw, tv)}, map[int]*bind{0: vn, 1: wv}, nil,
			[]string{"0 0 " + bindText(vn), "0 1 " + bindText(wv)}, 2},
		"a conjunct reading a field bound later, after the binding": {[]formula{other(tv), eq(tv, tn)}, map[int]*bind{1: vn}, nil,
			[]string{"0 1 " + bindText(vn), "0 0 -"}, 1},
		"a conjunct reading a part bound later, after the binding": {[]formula{reading(part("v", "x")), other(tn), eq(part("v", "x"), tn)},
			map[int]*bind{2: x}, []read{lv("v", "z")}, []string{"0 1 -", "1 2 " + bindText(x), "1 0 -"}, 2},
		"the last part reads the parts that range": {[]formula{eq(part("v", "x"), tn), eq(part("v", "y"), tw)}, map[int]*bind{0: x, 1: y},
			[]read{lv("w"), lv("v", "z")}, []string{"0 0 " + bindText(x), "2 1 " + bindText(y)}, 2},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			binds := make([]*bind, len(tc.guard))
			for i, b := range tc.binds {
				binds[i] = b
			}

			// Execute
			steps, inside := place(tc.guard, binds, tc.levels, keyLits)

			// Assert
			if d := cmp.Diff(tc.want, stepsText(steps)); d != "" || inside != tc.inside {
				t.Errorf("inside %d, want %d; steps (-want +got):\n%s", inside, tc.inside, d)
			}
		})
	}
}

func TestUnaskedGivesAConjunctAfterTheEqualityBindingWhatItReadsBeyondTheStepsTheProductAsks(t *testing.T) {
	// Setup: the binding of v is asked first and alone, so other(tv) is the caller's.
	guard := []formula{other(tv), eq(tv, tn)}
	steps, inside := place(guard, []*bind{nil, {field: "v", term: tn}}, nil, keyLits)

	// Execute
	got := unasked(guard, steps[:inside])

	// Assert
	if !reflect.DeepEqual(got, guard[:1]) {
		t.Errorf("got %d conjuncts, want only the first of the guard", len(got))
	}
}

func TestPartReadsReadAPartWithLiteralKeysAsThePartAndAnythingElseAsTheWhole(t *testing.T) {
	tests := map[string]struct {
		parts []read
		term  clause.Term
		want  []string
	}{
		"a field":                         {[]read{lv("r", "a"), lv("r", "b")}, fld(tr, "a"), []string{"r.a"}},
		"an entry with a literal key":     {[]read{lv("r", "a"), lv("r", "b")}, part("r", "a"), []string{"r.a"}},
		"an entry with a key not literal": {[]read{lv("r", "a"), lv("r", "b")}, idx(tr, free("x")), []string{"r", "x"}},
		"a part of a part":                {[]read{lv("r", "a"), lv("r", "b")}, fld(fld(tr, "a"), "c"), []string{"r.a"}},
		"a key not among the parts":       {[]read{lv("r", "a"), lv("r", "b")}, fld(tr, "z"), []string{"r"}},
		"the variable after the step":     {[]read{lv("r", "a"), lv("r", "b")}, fld(primed("r"), "a"), nil},
		"the whole variable":              {[]read{lv("r", "a"), lv("r", "b")}, tr, []string{"r"}},
		"a part of another variable":      {[]read{lv("r", "a"), lv("r", "b")}, fld(free("s"), "a"), []string{"s"}},
		"a part of a part as fields":      {[]read{lv("r", "a", "c"), lv("r", "a", "d")}, fld(fld(tr, "a"), "c"), []string{"r.a.c"}},
		"a part of a part as entries":     {[]read{lv("r", "a", "c"), lv("r", "a", "d")}, part("r", "a", "c"), []string{"r.a.c"}},
		"a part of it":                    {[]read{lv("r", "a", "c"), lv("r", "a", "d")}, fld(fld(fld(tr, "a"), "c"), "e"), []string{"r.a.c"}},
		"the outer part, not among them":  {[]read{lv("r", "a", "c"), lv("r", "a", "d")}, fld(tr, "a"), []string{"r"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := partReads(tc.term, readSetOf(tc.parts...), keyLits)

			// Assert
			if d := cmp.Diff(tc.want, readsText(got)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestDecidesEarlyOnlyWhenAStepReadsAPartBeforeTheLast(t *testing.T) {
	levels := []read{lv("w"), lv("r", "a"), lv("r", "b")}
	readsA, readsB := other(fld(tr, "a")), other(fld(tr, "b"))
	tests := map[string]struct {
		guard []formula
		steps []step
		want  bool
	}{
		"a part before the last":      {[]formula{readsA}, []step{{2, 0, nil}}, true},
		"the last part":               {[]formula{readsB}, []step{{3, 0, nil}}, false},
		"a part read after the whole": {[]formula{other(tr), readsA}, []step{{3, 0, nil}, {3, 1, nil}}, false},
		"no step reads a part":        {[]formula{other(tw)}, []step{{1, 0, nil}}, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := decidesEarly(tc.guard, levels, tc.steps, "r", keyLits)

			// Assert
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func drawsText(ds []draw) map[int]string {
	out := map[int]string{}
	for _, d := range ds {
		out[d.level] = termText(d.m)
	}
	return out
}

func TestDrawsDrawALevelALeadingMembershipDecidesFromTheMap(t *testing.T) {
	k := fld(tr, "k")
	levels := []read{lv("v"), lv("r", "k"), lv("r", "a"), lv("r", "a", "c")}
	tests := map[string]struct {
		guard []formula
		want  map[int]string
	}{
		"a field":                                   {[]formula{in(tv, tm)}, map[int]string{0: "m"}},
		"a part read as a field":                    {[]formula{in(k, tm)}, map[int]string{1: "m"}},
		"a part read as an entry":                   {[]formula{in(part("r", "k"), tm)}, map[int]string{1: "m"}},
		"after a conjunct over earlier levels":      {[]formula{other(tv), in(k, tm)}, map[int]string{1: "m"}},
		"the first membership of a level":           {[]formula{in(tv, tm), in(tv, tn)}, map[int]string{0: "m"}},
		"a map over a field":                        {[]formula{in(k, tv)}, map[int]string{}},
		"a map after the step":                      {[]formula{in(tv, primed("m"))}, map[int]string{}},
		"not a level":                               {[]formula{in(tn, tm)}, map[int]string{}},
		"a part of a part":                          {[]formula{in(fld(k, "z"), tm)}, map[int]string{}},
		"a non-membership":                          {[]formula{notIn(tv, tm)}, map[int]string{}},
		"a part of a part that is a level":          {[]formula{in(fld(fld(tr, "a"), "c"), tm)}, map[int]string{3: "m"}},
		"after a conjunct reading the level":        {[]formula{other(k), in(k, tm)}, map[int]string{1: "m"}},
		"after a conjunct reading the whole record": {[]formula{other(tr), in(k, tm)}, map[int]string{1: "m"}},
		"after a conjunct reading a later level":    {[]formula{other(fld(tr, "a")), in(k, tm)}, map[int]string{1: "m"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := draws(tc.guard, levels, set("m", "n"), keyLits)

			// Assert
			if d := cmp.Diff(tc.want, drawsText(got)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func witnessText(w *witnessDraw) string {
	if w == nil {
		return "none"
	}
	var ts []string
	for _, t := range w.terms {
		ts = append(ts, termText(t))
	}
	return fmt.Sprintf("%d %v %s %s %v", w.place, w.levels, termText(w.m), w.typ, ts)
}

func TestWitnessDrawsTheLevelsAnEntryOfAMapDecidesFromItsEntries(t *testing.T) {
	k, a, b := fld(tr, "k"), fld(tr, "a"), fld(tr, "b")
	idk, x := fld(idx(tm, j0), "id"), fld(idx(tm, j0), "x")
	levels := []read{lv("v"), lv("r", "k"), lv("r", "a"), lv("r", "b"), lv("r", "c", "d")}
	someK := func(body ...formula) formula { return some("K", append([]formula{in(j0, tm)}, body...)...) }
	tests := map[string]struct {
		guard []formula
		want  string
	}{
		"parts by entries":                            {[]formula{someK(eq(k, idk), eq(a, x))}, "0 [1 2] m K [m[$x].id m[$x].x]"},
		"either side":                                 {[]formula{someK(eq(idk, k))}, "0 [1] m K [m[$x].id]"},
		"a field":                                     {[]formula{someK(eq(tv, idk))}, "0 [0] m K [m[$x].id]"},
		"after a conjunct over earlier levels":        {[]formula{other(tv), someK(eq(k, idk))}, "1 [1] m K [m[$x].id]"},
		"the levels in the guard's order":             {[]formula{someK(eq(a, x), eq(k, idk))}, "0 [2 1] m K [m[$x].x m[$x].id]"},
		"levels apart":                                {[]formula{someK(eq(k, idk), eq(b, x))}, "none"},
		"a level twice":                               {[]formula{someK(eq(k, idk), eq(k, x))}, "none"},
		"no membership first":                         {[]formula{some("K", eq(k, idk), in(j0, tm))}, "none"},
		"a membership of another bound name":          {[]formula{some("K", in(clause.Bound{Index: 1}, tm), eq(k, idk))}, "none"},
		"a map applying a function":                   {[]formula{some("K", in(j0, app("f", tm, tn)), eq(k, idk))}, "0 [1] f(m, n) K [m[$x].id]"},
		"a map over a field":                          {[]formula{some("K", in(j0, tv), eq(k, idk))}, "none"},
		"a map applying a function to a field":        {[]formula{some("K", in(j0, app("f", tv)), eq(k, idk))}, "none"},
		"a map applying a function to the bound name": {[]formula{some("K", in(j0, app("f", j0)), eq(k, idk))}, "none"},
		"a term over a field":                         {[]formula{someK(eq(k, idx(tv, j0)))}, "none"},
		"a term applying a function":                  {[]formula{someK(eq(k, app("f", j0, tm)))}, "0 [1] m K [f($x, m)]"},
		"a term applying a function to a field":       {[]formula{someK(eq(k, app("f", j0, tv)))}, "none"},
		"a term after the step":                       {[]formula{someK(eq(k, idx(primed("m"), j0)))}, "none"},
		"a conjunct not an equality":                  {[]formula{someK(eq(k, idk), other(tn))}, "none"},
		"no equality":                                 {[]formula{someK()}, "none"},
		"after a conjunct reading a level it binds":   {[]formula{other(k), someK(eq(k, idk))}, "1 [1] m K [m[$x].id]"},
		"after a conjunct reading a later level":      {[]formula{other(b), someK(eq(k, idk))}, "1 [1] m K [m[$x].id]"},
		"a part of a part":                            {[]formula{someK(eq(fld(fld(tr, "c"), "d"), x))}, "0 [4] m K [m[$x].x]"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := witness(tc.guard, levels, set("m", "n"), keyLits)

			// Assert
			if g := witnessText(got); g != tc.want {
				t.Errorf("got %s, want %s", g, tc.want)
			}
		})
	}
}

func keyedText(k *keyedDraw) string {
	if k == nil {
		return "none"
	}
	var keys []string
	for _, x := range k.keys {
		keys = append(keys, x.Str())
	}
	return fmt.Sprintf("%d %s %v %v %s", k.place, k.field, k.levels, keys, termText(k.m))
}

func TestKeyedDrawsThePartsOfARecordAMapIsReadAtFromItsKeys(t *testing.T) {
	at := func(t clause.Term) formula { return other(t) }
	tests := map[string]struct {
		guard  []formula
		levels []read
		want   string
	}{
		"an entry read by the record":              {[]formula{at(idx(tm, tr))}, nil, "0 r [1 2] [k a] m"},
		"a membership of the record":               {[]formula{in(tr, tm)}, nil, "0 r [1 2] [k a] m"},
		"an entry read inside a term":              {[]formula{eq(fld(idx(tm, tr), "x"), tn)}, nil, "0 r [1 2] [k a] m"},
		"after a conjunct over earlier levels":     {[]formula{other(tv), at(idx(tm, tr))}, nil, "1 r [1 2] [k a] m"},
		"after a conjunct reading a part":          {[]formula{eq(fld(tr, "k"), tn), at(idx(tm, tr))}, nil, "1 r [1 2] [k a] m"},
		"a map over a field":                       {[]formula{at(idx(tv, tr))}, nil, "none"},
		"a map after the step":                     {[]formula{at(idx(primed("m"), tr))}, nil, "none"},
		"a field not split":                        {[]formula{at(idx(tm, tv))}, nil, "none"},
		"an entry read under an ∃":                 {[]formula{some("K", at(idx(tm, tr)))}, nil, "none"},
		"a field a part of a part of which ranges": {[]formula{in(tr, tm)}, []read{lv("v"), lv("r", "a", "c"), lv("r", "d")}, "none"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			levels := tc.levels
			if levels == nil {
				levels = []read{lv("v"), lv("r", "k"), lv("r", "a")}
			}

			// Execute
			got := keyed(tc.guard, levels, set("m", "n"))

			// Assert
			if g := keyedText(got); g != tc.want {
				t.Errorf("got %s, want %s", g, tc.want)
			}
		})
	}
}

func TestBoundFirstAsksAConjunctAfterTheEqualityBindingWhatItReads(t *testing.T) {
	x := &bind{field: "v", path: lv("v", "x").path, term: tn}
	tests := map[string]struct {
		guard []formula
		binds map[int]*bind
		want  []int
	}{
		"no bind":                       {[]formula{other(tv), other(tn)}, nil, []int{0, 1}},
		"a field bound later":           {[]formula{other(tv), eq(tv, tn)}, map[int]*bind{1: {field: "v", term: tn}}, []int{1, 0}},
		"a part bound later":            {[]formula{reading(part("v", "x")), eq(part("v", "x"), tn)}, map[int]*bind{1: x}, []int{1, 0}},
		"the whole after its last part": {[]formula{other(tv), eq(part("v", "x"), tn)}, map[int]*bind{1: x}, []int{1, 0}},
		"bound before":                  {[]formula{eq(tv, tn), other(tv)}, map[int]*bind{0: {field: "v", term: tn}}, []int{0, 1}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			binds := make([]*bind, len(tc.guard))
			for i, b := range tc.binds {
				binds[i] = b
			}

			// Execute
			got := boundFirst(tc.guard, binds, lastParts(binds), keyLits)

			// Assert
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
