package core_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coresem"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lts"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ltsrefine"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"
)

// The denotation of a promotion is written by hand below, independently of
// Promote and Expand (docs/CLAUSE_DESIGN.md): each instance is an LTS of its
// own, at 0 while it does not exist, which is the local start state, its events renamed e to e.i and a sync's local events to
// the sync's labels, and the instances run in alphabetised parallel
// (lts.Parallel). The labels are written as Expand writes them: the channel,
// then the IDs, then the fields, joined by ".".

// location: OPEN creates it with one item in stock of room for two; DEPART
// takes q away, ARRIVE brings q, and CLOSE deletes it once it is empty.
func location(t *testing.T) *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "open"},
		Vars:   map[string][]string{"open": {"stock"}},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "open", Event: coretest.Ev("OPEN"), Post: coretest.MustParse(t, "$stock' = 1")},
			{Src: "open", Dst: "open", Event: coretest.Ev("DEPART", coretest.Recv("q")), Guard: coretest.MustParse(t, "$stock >= $q"), Post: coretest.MustParse(t, "$stock' = $stock - $q")},
			{Src: "open", Dst: "open", Event: coretest.Ev("ARRIVE", coretest.Recv("q")), Guard: coretest.MustParse(t, "$stock + $q <= 2"), Post: coretest.MustParse(t, "$stock' = $stock + $q")},
			{Src: "open", Dst: "none", Event: coretest.Ev("CLOSE"), Guard: coretest.MustParse(t, "$stock = 0")},
		},
	}
}

// shipment: NEW creates it waiting; it is moved, and BACK returns it to
// waiting.
func shipment(t *testing.T) *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "waiting", "moved"},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "waiting", Event: coretest.Ev("NEW")},
			{Src: "waiting", Dst: "moved", Event: coretest.Ev("MOVE", coretest.Recv("q"))},
			{Src: "moved", Dst: "waiting", Event: coretest.Ev("BACK")},
		},
	}
}

// door: NEW creates it shut; it opens and shuts, coming back to shut, and
// GONE deletes it while shut, leading back to the start state.
func door() *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "shut", "wide"},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "shut", Event: coretest.Ev("NEW")},
			{Src: "shut", Dst: "wide", Event: coretest.Ev("OPENS")},
			{Src: "wide", Dst: "shut", Event: coretest.Ev("SHUTS")},
			{Src: "shut", Dst: "none", Event: coretest.Ev("GONE")},
		},
	}
}

// doorInstance is the door x by hand: 0 is absent, 1 shut, 2 wide.
func doorInstance(x string) *lts.LTS {
	return coretest.HandLTS(coretest.Tr(0, "NEW."+x, 1), coretest.Tr(1, "OPENS."+x, 2), coretest.Tr(2, "SHUTS."+x, 1), coretest.Tr(1, "GONE."+x, 0))
}

// key: CUT creates it held, and LOST deletes it.
func key() *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "held"},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "held", Event: coretest.Ev("CUT")},
			{Src: "held", Dst: "none", Event: coretest.Ev("LOST")},
		},
	}
}

// fittedDoor is the door x by hand when INSTALL creates it together with a
// key and SCRAP deletes it together with one: 0 is absent, 1 shut, 2 wide.
func fittedDoor(x string) *lts.LTS {
	l := coretest.HandLTS(coretest.Tr(1, "OPENS."+x, 2), coretest.Tr(2, "SHUTS."+x, 1))
	for _, k := range shipIDs {
		l.Add(0, "INSTALL."+x+"."+k, 1)
		l.Add(1, "SCRAP."+x+"."+k, 0)
	}
	return l
}

// fittedKey is the key k by hand: 0 is absent, 1 held.
func fittedKey(k string) *lts.LTS {
	l := lts.New(0)
	for _, x := range locIDs {
		l.Add(0, "INSTALL."+x+"."+k, 1)
		l.Add(1, "SCRAP."+x+"."+k, 0)
	}
	return l
}

var (
	locIDs  = []string{"a", "b"}
	shipIDs = []string{"s1"}
)

// locationInstance is the location x by hand: 0 is absent, 1+k open with k
// in stock.
func locationInstance(x string) *lts.LTS { return readingLocation(x, noReads) }

// reads are the suffixes a label of MOVE carries for what a global clause
// reads of the instances (docs/CLAUSE_DESIGN.md): given the role the
// instance plays and its stock, the suffixes it offers.
type reads func(role string, stock int) []string

func noReads(string, int) []string { return []string{""} }

func readingLocation(x string, r reads) *lts.LTS {
	l := coretest.HandLTS(coretest.Tr(0, "OPEN."+x, 2), coretest.Tr(1, "CLOSE."+x, 0))
	for _, s := range shipIDs {
		for _, other := range locIDs {
			if other == x {
				continue
			}
			for k := 0; k <= 2; k++ {
				for _, suffix := range r("from", k) {
					if k >= 1 {
						l.Add(1+k, "MOVE."+s+"."+x+"."+other+".1"+suffix, k)
					}
				}
				for _, suffix := range r("to", k) {
					if k+1 <= 2 {
						l.Add(1+k, "MOVE."+s+"."+other+"."+x+".1"+suffix, 2+k)
					}
				}
			}
		}
	}
	return l
}

// shipmentInstance is the shipment s by hand: 0 is absent, 1 waiting, 2
// moved.
func shipmentInstance(s string) *lts.LTS { return readingShipment(s, []string{""}) }

func readingShipment(s string, suffixes []string) *lts.LTS {
	l := coretest.HandLTS(coretest.Tr(0, "NEW."+s, 1), coretest.Tr(2, "BACK."+s, 1))
	for _, from := range locIDs {
		for _, to := range locIDs {
			if from == to {
				continue
			}
			for _, suffix := range suffixes {
				l.Add(1, "MOVE."+s+"."+from+"."+to+".1"+suffix, 2)
			}
		}
	}
	return l
}

// mentions says a label names the ID x among its values.
func mentions(x string) func(string) bool {
	return func(label string) bool {
		parts := strings.Split(label, ".")
		for _, p := range parts[1:] {
			if p == x {
				return true
			}
		}
		return false
	}
}

func stock(t *testing.T, families ...core.Family) core.Env {
	t.Helper()
	types := map[string][]core.Value{"stock": {0, 1, 2}, "q": {1}}
	for _, id := range locIDs {
		types["loc"] = append(types["loc"], id)
	}
	types["from"], types["to"] = types["loc"], types["loc"]
	for _, id := range shipIDs {
		types["s"] = append(types["s"], id)
	}
	env := core.Env{
		Types: types,
		Atoms: map[string]func([]core.Value) bool{
			"#0 = 1":       func(a []core.Value) bool { return a[0] == 1 },
			"#0 = 0":       func(a []core.Value) bool { return a[0] == 0 },
			"#0 >= #1":     func(a []core.Value) bool { return a[0].(int) >= a[1].(int) },
			"#0 = #1 - #2": func(a []core.Value) bool { return a[0] == a[1].(int)-a[2].(int) },
			"#0 + #1 <= 2": func(a []core.Value) bool { return a[0].(int)+a[1].(int) <= 2 },
			"#0 = #1 + #2": func(a []core.Value) bool { return a[0] == a[1].(int)+a[2].(int) },
		},
	}
	return envWith(t, env, families...)
}

// envWith is env with the type of each family's map, over the IDs env gives
// the family's ID variable.
func envWith(t *testing.T, env core.Env, families ...core.Family) core.Env {
	t.Helper()
	for _, f := range families {
		f = familyByName(f)
		m, err := core.MapType(f, env.Types[f.ID], env)
		if err != nil {
			t.Fatal(err)
		}
		env.Types[types.MapOf(f.Key, f.Val).String()] = m
	}
	return env
}

// beacon is a local diagram of one state on besides its start state none,
// with edges on it.
func beacon(edges ...core.Edge) *core.Diagram {
	return &core.Diagram{States: []string{"none", "on"}, Init: "none",
		Edges: append([]core.Edge{{Src: "none", Dst: "on", Event: coretest.Ev("NEW")}}, edges...)}
}

func TestPromoteRefuses(t *testing.T) {
	locations := core.Family{Map: "locations", ID: "loc", Local: location(t)}
	cases := []struct {
		name string
		p    core.Promotion
		want string
	}{
		{"one instance in two roles", promotion(locations, core.Sync{Event: "MOVE", Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}, {Map: "locations", ID: "from", Event: "ARRIVE"}}}), "twice"},
		{"one local event taken twice", promotion(locations, core.Sync{Event: "MOVE", Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}, {Map: "locations", ID: "to", Event: "DEPART"}}}), "DEPART"},
		{"a sync on tau", promotion(locations, core.Sync{Event: core.Tau, Targets: []core.Target{{Map: "locations", ID: "loc", Event: "DEPART"}}}), "tau"},
		{"a target without its local event", promotion(locations, core.Sync{Event: "MOVE", Targets: []core.Target{{Map: "locations", ID: "loc"}}}), "names no local event"},
		{"a sync clause reading an instance the sync does not bind", promotion(locations, core.Sync{Event: "MOVE", Guard: coretest.MustParse(t, "${locations[loc].stock} = 0"), Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}}}), "locations[loc]"},
		{"a sync clause reading a name that is no map, target or field", promotion(locations, core.Sync{Event: "MOVE", Guard: coretest.MustParse(t, "$z = 0"), Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}}}), "z"},
		{"a target taking a local internal event", promotion(core.Family{Map: "lamps", ID: "l", Local: lamp()}, core.Sync{Event: "SEE", Targets: []core.Target{
			{Map: "lamps", ID: "l", Event: core.Tau}}}), "internal"},
		{"a local edge sending what its instance does not hold", promotion(core.Family{Map: "beacons", ID: "b", Local: beacon(
			core.Edge{Src: "on", Dst: "on", Event: coretest.Ev("PING", coretest.Send("code"))})}), "code"},
		{"a local internal edge with fields", promotion(core.Family{Map: "beacons", ID: "b", Local: beacon(
			core.Edge{Src: "on", Dst: "on", Event: coretest.Ev(core.Tau, coretest.Recv("code"))})}), "fields"},
		{"a sync clause that is not well formed", promotion(locations, core.Sync{Event: "MOVE",
			Guard:   clause.And{Conjuncts: []clause.Formula{clause.Builtin{Op: clause.OpNe, Args: []clause.Term{clause.Free{Name: "from"}}}}},
			Targets: []core.Target{{Map: "locations", ID: "from", Event: "DEPART"}}}), "clause.WellFormed"},
		{"a start state holding variables", promotion(core.Family{Map: "beacons", ID: "b", Local: &core.Diagram{
			States: []string{"none", "on"}, Vars: map[string][]string{"none": {"code"}}, Init: "none",
			Edges: []core.Edge{{Src: "none", Dst: "on", Event: coretest.Ev("NEW")}}}}), "holds no state variables"},
		{"a self-loop on the start state", promotion(core.Family{Map: "beacons", ID: "b", Local: beacon(
			core.Edge{Src: "none", Dst: "none", Event: coretest.Ev("PING")})}), "self-loop"},
		{"a constrain matching no generated edge", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("NOPE", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$loc is a")}}}, "no generated edge"},
		{"a constrain with a sent field", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("DEPART", coretest.Recv("loc"), coretest.Send("q")), Guard: coretest.MustParse(t, "$q = 1")}}}, "every field of a global event is ?"},
		{"a constrain reading a primed name", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("OPEN", coretest.Recv("loc")), Guard: coretest.MustParse(t, "${locations'} = 0")}}}, "primed"},
		{"a constrain with an empty guard", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("OPEN", coretest.Recv("loc"))}}}, "empty guard"},
		{"a constrain whose channel has edges of another shape", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("DEPART", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$loc = 0")}}}, "another shape"},
		{"a constrain reading a name that is no map and no field", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Constrains: []core.Constrain{{Event: coretest.Ev("OPEN", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$z = 0")}}}, "z"},
		{"a hand-written edge into no mode", modes(locations, core.Edge{Src: "G", Dst: "Z", Event: coretest.Ev("HALT")}), "no mode Z"},
		{"a hand-written edge on an instance's channel", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("OPEN")}), "channel of its own"},
		{"a hand-written edge with a post other than the frame", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT"), Post: coretest.MustParse(t, "@empty(locations')")}), "other than the frame"},
		{"a hand-written edge sending a field", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT", coretest.Send("why"))}), "holds nothing to send"},
		{"a hand-written edge reading a primed name", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "@empty(locations')")}), "primed"},
		{"a hand-written edge reading a name that is no map and no field", modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "$z = 0")}), "z"},
		{"a family frozen in no mode", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{{Map: "locations", ID: "loc", Local: location(t), Frozen: []string{"Z"}}}}, "frozen in Z"},
		{"a local diagram assuming", promotion(core.Family{Map: "beacons", ID: "b", Local: func() *core.Diagram {
			d := beacon()
			d.Assumes = []core.Assumption{{ID: "a1", Text: "it is lit"}}
			return d
		}()}), "about the whole system"},
		{"a global start post saying more than that every map is empty", func() core.Promotion {
			p := promotion(locations)
			p.InitPost = coretest.MustParse(t, "locations は空")
			return p
		}(), "global start edge"},
		{"a controller variable named like a map", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Vars: map[string][]string{"G": {"locations"}}}, "named like a map"},
		{"a controller variable named like an instance ID", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Vars: map[string][]string{"G": {"loc"}}}, "named like an instance ID"},
		{"a controller variable named like a field of a local event", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Vars: map[string][]string{"G": {"q"}}}, "named like a field"},
		{"a controller variable declared twice in a mode", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Vars: map[string][]string{"G": {"halted", "halted"}}}, "twice"},
		{"a controller variable of no mode", core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations},
			Vars: map[string][]string{"Z": {"halted"}}}, "no mode Z"},
		{"a hand-written edge priming a map other than by the frame", func() core.Promotion {
			p := modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT"), Post: coretest.MustParse(t, "$halted' = 1 ∧ @empty(locations')")})
			p.Vars = map[string][]string{"G": {"halted"}, "H": {"halted"}}
			return p
		}(), "other than the frame"},
		{"a hand-written edge writing a variable its target does not hold", func() core.Promotion {
			p := modes(locations, core.Edge{Src: "G", Dst: "H", Event: coretest.Ev("HALT"), Post: coretest.MustParse(t, "$halted' = 1")})
			p.Vars = map[string][]string{"G": {"halted"}}
			return p
		}(), "halted'"},
		{"a constrain reading a controller variable a mode of its edges lacks", func() core.Promotion {
			p := modes(locations)
			p.Vars = map[string][]string{"G": {"halted"}}
			p.Constrains = []core.Constrain{{Event: coretest.Ev("OPEN", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$halted = 0")}}
			return p
		}(), "halted"},
		{"a global start post reading a map", func() core.Promotion {
			p := promotion(locations)
			p.Vars = map[string][]string{"G": {"halted"}}
			p.InitPost = coretest.MustParse(t, "$halted' = $locations")
			return p
		}(), "global start edge"},
		{"an end edge", promotion(core.Family{Map: "beacons", ID: "b", Local: &core.Diagram{
			States: []string{"none", "on"}, Init: "none",
			Edges: []core.Edge{{Src: "none", Dst: "on", Event: coretest.Ev("NEW")}}, Ends: []core.End{{Src: "on"}}}}), "end edge"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			_, _, err := promote(c.p)

			// Assert
			coretest.AssertErrorContains(t, err, c.want)
		})
	}
}

func TestPromoteWarnsOfAPostItDrops(t *testing.T) {
	cases := []struct {
		name  string
		local func(t *testing.T) *core.Diagram
		want  []core.Warning
	}{
		{"none", func(*testing.T) *core.Diagram { return door() }, nil},
		{"the post of the start edge", func(t *testing.T) *core.Diagram {
			d := door()
			d.InitPost = coretest.MustParse(t, "nothing is there")
			return d
		}, []core.Warning{{Map: "doors", Event: "[*]", Text: "the post of the start edge says nothing: the start state means that the instance does not exist"}}},
		{"the post of a deletion", func(t *testing.T) *core.Diagram {
			d := door()
			for i, e := range d.Edges {
				if e.Event.Channel == "GONE" {
					d.Edges[i].Post = coretest.MustParse(t, "it is gone")
				}
			}
			return d
		}, []core.Warning{{Map: "doors", Event: "GONE", Text: "the post of a deletion says nothing: the instance no longer exists"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			p := promotion(core.Family{Map: "doors", ID: "d", Local: c.local(t)})

			// Execute
			_, got, err := promote(p)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("warnings (-want +got):\n%s", diff)
			}
		})
	}
}

// modes is a promotion of f in the modes G and H, with edges between them.
func modes(f core.Family, edges ...core.Edge) core.Promotion {
	return core.Promotion{Modes: []string{"G", "H"}, Init: "G", Families: []core.Family{f}, Edges: edges}
}

func TestPromoteAcceptsAGlobalStartPostSayingEveryMapIsEmpty(t *testing.T) {
	// Setup
	p := promotion(core.Family{Map: "doors", ID: "loc", Local: door()})
	p.InitPost = coretest.MustParse(t, "@empty(doors')")

	// Execute
	got, warnings, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if diff := cmp.Diff(coretest.MustParse(t, "@empty(doors')"), got.InitPost); diff != "" {
		t.Errorf("start post (-want +got):\n%s", diff)
	}
}

func TestPromoteReportsAFrozenFamilyAsInfo(t *testing.T) {
	// Setup
	p := core.Promotion{Modes: []string{"run", "maint"}, Init: "run",
		Families: []core.Family{{Map: "doors", ID: "loc", Local: door(), Frozen: []string{"maint"}}}}

	// Execute
	_, got, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := []core.Warning{{Level: core.Info, Map: "doors", Text: "frozen in maint: it takes no event there"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("warnings (-want +got):\n%s", diff)
	}
}

func TestPromoteComparesAHandWrittenChannelWithTheGlobalOnes(t *testing.T) {
	// Setup: DEPART is taken only through the sync MOVE, so the global
	// diagram has no edge on DEPART.
	p := core.Promotion{Modes: []string{"G", "H"}, Init: "G",
		Families: []core.Family{{Map: "locations", ID: "loc", Local: location(t)}},
		Syncs: []core.Sync{{Event: "MOVE", Targets: []core.Target{
			{Map: "locations", ID: "from", Event: "DEPART"}, {Map: "locations", ID: "to", Event: "ARRIVE"}}}},
		Edges: []core.Edge{{Src: "G", Dst: "H", Event: coretest.Ev("DEPART")}}}

	// Execute
	_, _, err := promote(p)

	// Assert
	if err != nil {
		t.Errorf("Promote: %v, want a hand-written edge on a channel no global edge carries", err)
	}
}

func TestPromoteWritesAGeneratedEdgeOnlyInTheModesItsFamiliesMoveIn(t *testing.T) {
	cases := []struct {
		name    string
		p       core.Promotion
		channel string
		want    []string
	}{
		{"a sync is skipped where one of its families is frozen", core.Promotion{Modes: []string{"run", "maint"}, Init: "run",
			Families: []core.Family{
				{Map: "doors", ID: "loc", Local: door(), Frozen: []string{"maint"}},
				{Map: "keys", ID: "s", Local: key()},
			},
			Syncs: []core.Sync{{Event: "INSTALL", Targets: []core.Target{{Map: "doors", ID: "loc", Event: "NEW"}, {Map: "keys", ID: "s", Event: "CUT"}}}},
		}, "INSTALL", []string{"run"}},
		{"a family's own edge is skipped where it is frozen", core.Promotion{Modes: []string{"run", "maint"}, Init: "run",
			Families: []core.Family{{Map: "keys", ID: "s", Local: key(), Frozen: []string{"run"}}},
		}, "CUT", []string{"maint"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Execute
			d, _, err := promote(c.p)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, e := range d.Edges {
				if e.Event.Channel == c.channel {
					got = append(got, e.Src)
				}
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("modes of %s (-want +got):\n%s", c.channel, diff)
			}
		})
	}
}

func TestPromoteLeavesAHandWrittenEdgeToItsOwnGuard(t *testing.T) {
	// Setup: a constrain on NEW, and a hand-written edge of its own.
	halt := coretest.MustParse(t, "@empty(doors)")
	p := core.Promotion{Modes: []string{"run", "maint"}, Init: "run",
		Families:   []core.Family{{Map: "doors", ID: "loc", Local: door()}},
		Constrains: []core.Constrain{{Event: coretest.Ev("NEW", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$loc is a")}},
		Edges:      []core.Edge{{Src: "run", Dst: "maint", Event: coretest.Ev("HALT"), Guard: halt}}}

	// Execute
	d, _, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range d.Edges {
		if e.Event.Channel == "HALT" {
			if diff := cmp.Diff(halt, e.Guard); diff != "" {
				t.Errorf("HALT's guard (-want +got):\n%s", diff)
			}
		}
	}
}

func TestPromoteCarriesTheAssumptions(t *testing.T) {
	// Setup
	p := promotion(core.Family{Map: "doors", ID: "loc", Local: door()})
	p.Assumes = []core.Assumption{{ID: "fair", Text: "every door is eventually shut"}}

	// Execute
	got, _, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(p.Assumes, got.Assumes); diff != "" {
		t.Errorf("assumptions (-want +got):\n%s", diff)
	}
}

func TestPromoteCarriesTheLabelsOfTheModes(t *testing.T) {
	// Setup
	p := promotion(core.Family{Map: "doors", ID: "loc", Local: door()})
	p.Labels = map[string]string{"G": "稼働中"}

	// Execute
	got, _, err := promote(p)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(p.Labels, got.Labels); diff != "" {
		t.Errorf("labels (-want +got):\n%s", diff)
	}
}

func promotion(f core.Family, syncs ...core.Sync) core.Promotion {
	return core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{f}, Syncs: syncs}
}

// lamp: NEW creates it at a; from a it may go to c on GO or move to b
// internally, where DONE shows it.
func lamp() *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "a", "b", "c"},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "a", Event: coretest.Ev("NEW")},
			{Src: "a", Dst: "b", Event: coretest.Ev(core.Tau)},
			{Src: "a", Dst: "c", Event: coretest.Ev("GO")},
			{Src: "b", Dst: "b", Event: coretest.Ev("DONE")},
		},
	}
}

// lampInstance is one lamp, x, written by hand.
func lampInstance(x string) *lts.LTS {
	return coretest.HandLTS(
		coretest.Tr(0, "NEW."+x, 1),
		coretest.Tr(1, lts.Tau, 2),
		coretest.Tr(1, "GO."+x, 3),
		coretest.Tr(2, "DONE."+x, 2),
	)
}

func TestMapTypeIsEveryPartialMap(t *testing.T) {
	// Setup: one ID, absent (at the start state o) or at one of two states,
	// one holding a bit.
	f := core.Family{Map: "m", ID: "i", Local: &core.Diagram{
		States: []string{"o", "p", "q"}, Vars: map[string][]string{"q": {"bit"}}, Init: "o",
	}}
	env := core.Env{Types: map[string][]core.Value{"bit": {0, 1}}}

	// Execute
	got, err := core.MapType(familyByName(f), []core.Value{"x"}, env)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	for _, v := range got {
		keys[core.Key(v)] = true
	}
	want := []string{"{}", `{"x"↦⟨p|⟩}`, `{"x"↦⟨q|bit=0⟩}`, `{"x"↦⟨q|bit=1⟩}`}
	if len(keys) != len(want) {
		t.Errorf("MapType = %v, want %v", keys, want)
	}
	for _, k := range want {
		if !keys[k] {
			t.Errorf("MapType lacks %s: %v", k, keys)
		}
	}
}

// tank: NEW creates it empty; FILL fills it; LOOK and SHOW send its level.
func tank(t *testing.T) *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "t"},
		Vars:   map[string][]string{"t": {"level"}},
		Init:   "none",
		Edges: []core.Edge{
			{Src: "none", Dst: "t", Event: coretest.Ev("NEW"), Post: coretest.MustParse(t, "$level' = 0")},
			{Src: "t", Dst: "t", Event: coretest.Ev("FILL"), Post: coretest.MustParse(t, "$level' = 1")},
			{Src: "t", Dst: "t", Event: coretest.Ev("LOOK", coretest.Send("level")), Post: coretest.MustParse(t, "$level' = $level")},
			{Src: "t", Dst: "t", Event: coretest.Ev("SHOW", coretest.Send("level")), Post: coretest.MustParse(t, "$level' = $level")},
		},
	}
}

// gauge: MAKE creates it; it receives a level on SHOW.
func gauge() *core.Diagram {
	return &core.Diagram{
		States: []string{"none", "g"},
		Init:   "none",
		Edges: []core.Edge{{Src: "none", Dst: "g", Event: coretest.Ev("MAKE")},
			{Src: "g", Dst: "g", Event: coretest.Ev("SHOW", coretest.Recv("level"))}},
	}
}

// tankInstance is the tank t1 by hand: 1 holds level 0, 2 level 1; show
// gives the label of SHOW for a level.
func tankInstance(show func(level string) string) *lts.LTS {
	return coretest.HandLTS(coretest.Tr(0, "NEW.t1", 1), coretest.Tr(1, "FILL.t1", 2), coretest.Tr(2, "FILL.t1", 2),
		coretest.Tr(1, "LOOK.t1.0", 1), coretest.Tr(2, "LOOK.t1.1", 2), coretest.Tr(1, show("0"), 1), coretest.Tr(2, show("1"), 2))
}

// gaugeInstance is the gauge g1 by hand.
func gaugeInstance(show func(level string) string) *lts.LTS {
	return coretest.HandLTS(coretest.Tr(0, "MAKE.g1", 1), coretest.Tr(1, show("0"), 1), coretest.Tr(1, show("1"), 1))
}

// tankEnv gives the tank and gauge examples their types and atoms.
func tankEnv(t *testing.T, families ...core.Family) core.Env {
	return envWith(t, core.Env{Types: map[string][]core.Value{"k": {"t1"}, "g": {"g1"}, "level": {0, 1}},
		Atoms: map[string]func([]core.Value) bool{
			"#0 = 0":  func(a []core.Value) bool { return a[0] == 0 },
			"#0 = 1":  func(a []core.Value) bool { return a[0] == 1 },
			"#0 = #1": func(a []core.Value) bool { return a[0] == a[1] },
		}}, families...)
}

// glancer: a gauge receiving a level on PEEK and on GLANCE.
func glancer() *core.Diagram {
	return &core.Diagram{States: []string{"none", "g"}, Init: "none", Edges: []core.Edge{
		{Src: "none", Dst: "g", Event: coretest.Ev("MAKE")},
		{Src: "g", Dst: "g", Event: coretest.Ev("PEEK", coretest.Recv("level"))},
		{Src: "g", Dst: "g", Event: coretest.Ev("GLANCE", coretest.Recv("level"))},
	}}
}

// glancerInstance is the gauge x by hand, peeking with y in either role.
func glancerInstance(x, y string) *lts.LTS {
	return coretest.HandLTS(coretest.Tr(0, "MAKE."+x, 1),
		coretest.Tr(1, "PEEK."+x+"."+y+".0", 1), coretest.Tr(1, "PEEK."+x+"."+y+".1", 1),
		coretest.Tr(1, "PEEK."+y+"."+x+".0", 1), coretest.Tr(1, "PEEK."+y+"."+x+".1", 1))
}

// readingDenotation is the denotation of a MOVE taken only into an empty
// location, by hand: the instance bound to to offers MOVE carrying its
// stock, the others offer every value; the global clause takes only 0; and
// a many-to-one renaming forgets what was carried (#79).
func readingDenotation(t *testing.T) *lts.LTS {
	carry := func(k int) string { return "|to.stock=" + string(rune('0'+k)) }
	any := []string{carry(0), carry(1), carry(2)}
	r := func(role string, k int) []string {
		if role == "to" {
			return []string{carry(k)}
		}
		return any
	}
	global := lts.New(0)
	for _, from := range locIDs {
		for _, to := range locIDs {
			if from != to {
				global.Add(0, "MOVE.s1."+from+"."+to+".1"+carry(0), 0)
			}
		}
	}
	carried := func(label string) bool { return strings.Contains(label, "|") }
	joint := lts.Parallel(
		[]*lts.LTS{readingLocation("a", r), readingLocation("b", r), readingShipment("s1", any), global},
		[]func(string) bool{mentions("a"), mentions("b"), mentions("s1"), carried})
	want, err := lts.Rename(joint, func(label string) []string {
		forgotten, _, _ := strings.Cut(label, "|")
		return []string{forgotten}
	})
	if err != nil {
		t.Fatal(err)
	}
	return want
}

// doorsWatched is doors a and b, by hand, in parallel with a watcher that
// follows every NEW and offers what it allows: the denotation of a
// constrain on NEW.
func doorsWatched(watcher *lts.LTS) *lts.LTS {
	onNew := func(label string) bool { return strings.HasPrefix(label, "NEW.") }
	return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b"), watcher},
		[]func(string) bool{mentions("a"), mentions("b"), onNew})
}

// doorMonitored is doors a and b and key s1, by hand, with a monitor
// following which doors exist (bit 1 for a, 2 for b) and offering CUT only
// while none does: the denotation of a constrain on CUT reading doors.
func doorMonitored(*testing.T) *lts.LTS {
	monitor := lts.New(0)
	for set := 0; set < 4; set++ {
		for i, x := range locIDs {
			bit := 1 << i
			if set&bit == 0 {
				monitor.Add(set, "NEW."+x, set|bit)
			} else {
				monitor.Add(set, "GONE."+x, set&^bit)
			}
		}
	}
	monitor.Add(0, "CUT.s1", 0)
	follows := func(label string) bool {
		return strings.HasPrefix(label, "NEW.") || strings.HasPrefix(label, "GONE.") || strings.HasPrefix(label, "CUT.")
	}
	keyInstance := coretest.HandLTS(coretest.Tr(0, "CUT.s1", 1), coretest.Tr(1, "LOST.s1", 0))
	return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b"), keyInstance, monitor},
		[]func(string) bool{mentions("a"), mentions("b"), mentions("s1"), follows})
}

// doorsControlled is doors a and b, by hand, in parallel with a controller
// of the modes run (0) and maint (1) that follows which doors exist (bit 1
// for a, 2 for b): HALT leaves run only while no door exists, RESUME
// returns to run, and in a mode where frozen says the doors are frozen the
// controller offers none of their events.
// doorEvents says a label is an event of the door x: one naming x that is
// not the controller's own HALT, which may name the door it halts on.
func doorEvents(x string) func(string) bool {
	return func(label string) bool { return mentions(x)(label) && !strings.HasPrefix(label, "HALT") }
}

func doorsControlled(frozen func(mode int) bool) *lts.LTS {
	return doorsHalted(frozen, func(set int) []string {
		if set == 0 {
			return []string{"HALT"}
		}
		return nil
	})
}

// doorsHalted is doorsControlled with the labels halts gives, for the set
// of doors that exist, leaving run for maint.
func doorsHalted(frozen func(mode int) bool, halts func(set int) []string) *lts.LTS {
	controller := lts.New(0)
	state := func(mode, set int) int { return mode*4 + set }
	for mode := 0; mode < 2; mode++ {
		for set := 0; set < 4; set++ {
			if !frozen(mode) {
				for i, x := range locIDs {
					bit := 1 << i
					if set&bit == 0 {
						controller.Add(state(mode, set), "NEW."+x, state(mode, set|bit))
					} else {
						controller.Add(state(mode, set), "GONE."+x, state(mode, set&^bit))
						controller.Add(state(mode, set), "OPENS."+x, state(mode, set))
						controller.Add(state(mode, set), "SHUTS."+x, state(mode, set))
					}
				}
			}
		}
	}
	for set := 0; set < 4; set++ {
		for _, h := range halts(set) {
			controller.Add(state(0, set), h, state(1, set))
		}
	}
	for set := 0; set < 4; set++ {
		controller.Add(state(1, set), "RESUME", state(0, set))
	}
	all := func(string) bool { return true }
	return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b"), controller},
		[]func(string) bool{doorEvents("a"), doorEvents("b"), all})
}

// doorsHaltedOnce is doors a and b, by hand, in parallel with a
// controller of run (0) and maint (1) that follows which doors exist and
// holds whether it has halted: HALT leaves run once only, RESUME returns.
func doorsHaltedOnce() *lts.LTS {
	controller := lts.New(0)
	state := func(mode, set, halted int) int { return mode*8 + set*2 + halted }
	for mode := 0; mode < 2; mode++ {
		for set := 0; set < 4; set++ {
			for h := 0; h < 2; h++ {
				for i, x := range locIDs {
					bit := 1 << i
					if set&bit == 0 {
						controller.Add(state(mode, set, h), "NEW."+x, state(mode, set|bit, h))
					} else {
						controller.Add(state(mode, set, h), "GONE."+x, state(mode, set&^bit, h))
						controller.Add(state(mode, set, h), "OPENS."+x, state(mode, set, h))
						controller.Add(state(mode, set, h), "SHUTS."+x, state(mode, set, h))
					}
				}
				if mode == 0 && h == 0 {
					controller.Add(state(0, set, 0), "HALT", state(1, set, 1))
				}
				if mode == 1 {
					controller.Add(state(1, set, h), "RESUME", state(0, set, h))
				}
			}
		}
	}
	all := func(string) bool { return true }
	return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b"), controller},
		[]func(string) bool{doorEvents("a"), doorEvents("b"), all})
}

// doorsShutHalted is doors a and b, by hand, in parallel with a controller
// of run (0) and maint (1) that follows each door, absent (0), shut (1) or
// wide (2): HALT.x leaves run while the door x is shut.
func doorsShutHalted() *lts.LTS {
	controller := lts.New(0)
	state := func(mode, a, b int) int { return mode*9 + a*3 + b }
	for mode := 0; mode < 2; mode++ {
		for a := 0; a < 3; a++ {
			for b := 0; b < 3; b++ {
				door := [2]int{a, b}
				for i, x := range locIDs {
					to := func(v int) int {
						d := door
						d[i] = v
						return state(mode, d[0], d[1])
					}
					switch door[i] {
					case 0:
						controller.Add(state(mode, a, b), "NEW."+x, to(1))
					case 1:
						controller.Add(state(mode, a, b), "OPENS."+x, to(2))
						controller.Add(state(mode, a, b), "GONE."+x, to(0))
						if mode == 0 {
							controller.Add(state(0, a, b), "HALT."+x, state(1, a, b))
						}
					case 2:
						controller.Add(state(mode, a, b), "SHUTS."+x, to(1))
					}
				}
				if mode == 1 {
					controller.Add(state(1, a, b), "RESUME", state(0, a, b))
				}
			}
		}
	}
	all := func(string) bool { return true }
	return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b"), controller},
		[]func(string) bool{doorEvents("a"), doorEvents("b"), all})
}

func TestPromoteIsTheParallelOfTheInstances(t *testing.T) {
	locations := core.Family{Map: "locations", ID: "loc", Local: location(t)}
	shipments := core.Family{Map: "shipments", ID: "s", Local: shipment(t)}
	doors := core.Family{Map: "doors", ID: "loc", Local: door()}
	keys := core.Family{Map: "keys", ID: "s", Local: key()}
	lamps := core.Family{Map: "lamps", ID: "l", Local: lamp()}
	tanks := core.Family{Map: "tanks", ID: "k", Local: tank(t)}
	gauges := core.Family{Map: "gauges", ID: "g", Local: gauge()}
	glancers := core.Family{Map: "gauges", ID: "g", Local: glancer()}
	tankTarget, gaugeTarget := core.Target{Map: "tanks", ID: "k", Event: "SHOW"}, core.Target{Map: "gauges", ID: "g", Event: "SHOW"}
	tankFirst := func(level string) string { return "SHOW.t1.g1." + level }
	gaugeFirst := func(level string) string { return "SHOW.g1.t1." + level }
	move := []core.Target{
		{Map: "shipments", ID: "s", Event: "MOVE"},
		{Map: "locations", ID: "from", Event: "DEPART"},
		{Map: "locations", ID: "to", Event: "ARRIVE"},
	}
	cases := []struct {
		name string
		p    core.Promotion
		env  func(t *testing.T) core.Env
		want func(t *testing.T) *lts.LTS
	}{
		{
			name: "an edge out of the start state creates an instance, and an edge into it deletes one",
			p:    core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{doors}},
			env:  func(t *testing.T) core.Env { return stock(t, doors) },
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{doorInstance("a"), doorInstance("b")}, []func(string) bool{mentions("a"), mentions("b")})
			},
		},
		{
			name: "a sync may take a creation and a deletion",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{doors, keys}, Syncs: []core.Sync{
				{Event: "INSTALL", Targets: []core.Target{{Map: "doors", ID: "loc", Event: "NEW"}, {Map: "keys", ID: "s", Event: "CUT"}}},
				{Event: "SCRAP", Targets: []core.Target{{Map: "doors", ID: "loc", Event: "GONE"}, {Map: "keys", ID: "s", Event: "LOST"}}},
			}},
			env: func(t *testing.T) core.Env { return stock(t, doors, keys) },
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{fittedDoor("a"), fittedDoor("b"), fittedKey("s1")}, []func(string) bool{mentions("a"), mentions("b"), mentions("s1")})
			},
		},
		{
			name: "a sync moves two instances of one family (#65)",
			p:    core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations, shipments}, Syncs: []core.Sync{{Event: "MOVE", Targets: move}}},
			env:  func(t *testing.T) core.Env { return stock(t, locations, shipments) },
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel(
					[]*lts.LTS{locationInstance("a"), locationInstance("b"), shipmentInstance("s1")},
					[]func(string) bool{mentions("a"), mentions("b"), mentions("s1")})
			},
		},
		{
			// With x at c and y at a, only y may move to b.
			name: "an internal event moves only an instance that can take it",
			p:    core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{lamps}},
			env: func(t *testing.T) core.Env {
				return envWith(t, core.Env{Types: map[string][]core.Value{"l": {"x", "y"}}}, lamps)
			},
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{lampInstance("x"), lampInstance("y")}, []func(string) bool{mentions("x"), mentions("y")})
			},
		},
		{
			name: "a sync's fields merged by name: a send before a receive fixes the value",
			p:    core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{tanks, gauges}, Syncs: []core.Sync{{Event: "SHOW", Targets: []core.Target{tankTarget, gaugeTarget}}}},
			env:  func(t *testing.T) core.Env { return tankEnv(t, tanks, gauges) },
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{tankInstance(tankFirst), gaugeInstance(tankFirst)}, []func(string) bool{mentions("t1"), mentions("g1")})
			},
		},
		{
			name: "a sync's fields merged by name: a receive before a send reads it",
			p:    core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{tanks, gauges}, Syncs: []core.Sync{{Event: "SHOW", Targets: []core.Target{gaugeTarget, tankTarget}}}},
			env:  func(t *testing.T) core.Env { return tankEnv(t, tanks, gauges) },
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{tankInstance(gaugeFirst), gaugeInstance(gaugeFirst)}, []func(string) bool{mentions("t1"), mentions("g1")})
			},
		},
		{
			name: "two receives of one name are one value",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{glancers}, Syncs: []core.Sync{{Event: "PEEK", Targets: []core.Target{
				{Map: "gauges", ID: "g", Event: "PEEK"}, {Map: "gauges", ID: "h", Event: "GLANCE"}}}}},
			env: func(t *testing.T) core.Env {
				return envWith(t, core.Env{Types: map[string][]core.Value{"g": {"g1", "g2"}, "h": {"g1", "g2"}, "level": {0, 1}}}, glancers)
			},
			want: func(*testing.T) *lts.LTS {
				return lts.Parallel([]*lts.LTS{glancerInstance("g1", "g2"), glancerInstance("g2", "g1")}, []func(string) bool{mentions("g1"), mentions("g2")})
			},
		},
		{
			name: "a constrain narrows the generated edges it matches",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{doors},
				Constrains: []core.Constrain{{Event: coretest.Ev("NEW", coretest.Recv("loc")), Guard: coretest.MustParse(t, "$loc is a")}}},
			env: func(t *testing.T) core.Env {
				env := stock(t, doors)
				env.Atoms["#0 is a"] = func(a []core.Value) bool { return a[0] == "a" }
				return env
			},
			want: func(*testing.T) *lts.LTS { return doorsWatched(coretest.HandLTS(coretest.Tr(0, "NEW.a", 0))) },
		},
		{
			name: "a constrain matches by position, its field renamed to the edge's own",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{doors},
				Constrains: []core.Constrain{{Event: coretest.Ev("NEW", coretest.Recv("x")), Guard: coretest.MustParse(t, "$x is a")}}},
			env: func(t *testing.T) core.Env {
				env := stock(t, doors)
				env.Atoms["#0 is a"] = func(a []core.Value) bool { return a[0] == "a" }
				return env
			},
			want: func(*testing.T) *lts.LTS { return doorsWatched(coretest.HandLTS(coretest.Tr(0, "NEW.a", 0))) },
		},
		{
			name: "a constrain's first field is the instance ID, the rest the local event's",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{tanks},
				Constrains: []core.Constrain{{Event: coretest.Ev("LOOK", coretest.Recv("t"), coretest.Recv("v")), Guard: coretest.MustParse(t, "$v = 1")}}},
			env: func(t *testing.T) core.Env { return tankEnv(t, tanks) },
			want: func(*testing.T) *lts.LTS {
				onLook := func(label string) bool { return strings.HasPrefix(label, "LOOK.") }
				return lts.Parallel([]*lts.LTS{tankInstance(func(l string) string { return "SHOW.t1." + l }), coretest.HandLTS(coretest.Tr(0, "LOOK.t1.1", 0))},
					[]func(string) bool{mentions("t1"), onLook})
			},
		},
		{
			name: "a constrain reads a map no instance of its event is in, as a monitor would",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{doors, keys},
				Constrains: []core.Constrain{{Event: coretest.Ev("CUT", coretest.Recv("s")), Guard: coretest.MustParse(t, "@empty(doors)")}}},
			env:  func(t *testing.T) core.Env { return stock(t, doors, keys) },
			want: doorMonitored,
		},
		{
			name: "a hand-written global edge switches modes, reading the maps as they are",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run", Families: []core.Family{doors},
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "@empty(doors)")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME")},
				}},
			env:  func(t *testing.T) core.Env { return stock(t, doors) },
			want: func(*testing.T) *lts.LTS { return doorsControlled(func(int) bool { return false }) },
		},
		{
			name: "a hand-written edge may write the frame as its post",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run", Families: []core.Family{doors},
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "@empty(doors)"), Post: coretest.MustParse(t, "@eq(doors', doors)")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME"), Post: coretest.MustParse(t, "@eq(doors', doors)")},
				}},
			env:  func(t *testing.T) core.Env { return stock(t, doors) },
			want: func(*testing.T) *lts.LTS { return doorsControlled(func(int) bool { return false }) },
		},
		{
			name: "a hand-written edge's guard reads its received field",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run", Families: []core.Family{doors},
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT", coretest.Recv("why")), Guard: coretest.MustParse(t, "$why is a")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME")},
				}},
			env: func(t *testing.T) core.Env {
				env := stock(t, doors)
				env.Types["why"] = []core.Value{"a", "b"}
				env.Atoms["#0 is a"] = func(a []core.Value) bool { return a[0] == "a" }
				return env
			},
			want: func(*testing.T) *lts.LTS {
				return doorsHalted(func(int) bool { return false }, func(int) []string { return []string{"HALT.a"} })
			},
		},
		{
			name: "a hand-written edge's guard reads an entry of a map",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run", Families: []core.Family{doors},
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT", coretest.Recv("loc")), Guard: coretest.MustParse(t, "@at(doors[loc], shut)")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME")},
				}},
			env:  func(t *testing.T) core.Env { return stock(t, doors) },
			want: func(*testing.T) *lts.LTS { return doorsShutHalted() },
		},
		{
			name: "a controller variable is read and written by hand-written edges, framed by generated ones",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run", Families: []core.Family{doors},
				Vars:     map[string][]string{"run": {"halted"}, "maint": {"halted"}},
				InitPost: coretest.MustParse(t, "$halted' = 0 ∧ @empty(doors')"),
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "$halted = 0"), Post: coretest.MustParse(t, "$halted' = 1")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME"), Post: coretest.MustParse(t, "@eq(halted', halted) ∧ @eq(doors', doors)")},
				}},
			env: func(t *testing.T) core.Env {
				env := stock(t, doors)
				env.Types["halted"] = []core.Value{0, 1}
				return env
			},
			want: func(*testing.T) *lts.LTS { return doorsHaltedOnce() },
		},
		{
			name: "a frozen family takes no event in its mode",
			p: core.Promotion{Modes: []string{"run", "maint"}, Init: "run",
				Families: []core.Family{{Map: "doors", ID: "loc", Local: door(), Frozen: []string{"maint"}}},
				Edges: []core.Edge{
					{Src: "run", Dst: "maint", Event: coretest.Ev("HALT"), Guard: coretest.MustParse(t, "@empty(doors)")},
					{Src: "maint", Dst: "run", Event: coretest.Ev("RESUME")},
				}},
			env:  func(t *testing.T) core.Env { return stock(t, doors) },
			want: func(*testing.T) *lts.LTS { return doorsControlled(func(mode int) bool { return mode == 1 }) },
		},
		{
			name: "what a sync clause reads is carried by the event (#79)",
			p: core.Promotion{Modes: []string{"G"}, Init: "G", Families: []core.Family{locations, shipments},
				Syncs: []core.Sync{{Event: "MOVE", Guard: coretest.MustParse(t, "${locations[to].stock} = 0"), Targets: move}}},
			env:  func(t *testing.T) core.Env { return stock(t, locations, shipments) },
			want: readingDenotation,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			env, want := c.env(t), c.want(t)

			// Execute
			promoted, _, err := promote(c.p)
			if err != nil {
				t.Fatal(err)
			}
			got, err := coresem.Expand(promoted, env)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !ltsrefine.StableFailuresEqual(got, want) {
				t.Errorf("not stable-failures equivalent: got %d states, want %d", len(got.Trans), len(want.Trans))
			}
		})
	}
}

// The order of the <<promote>> blocks is how the diagram was drawn, so the
// expansion takes the families by map name, whatever their order.
func TestPromoteTakesTheFamiliesByMapName(t *testing.T) {
	// Setup
	locations := core.Family{Map: "locations", ID: "loc", Local: location(t)}
	shipments := core.Family{Map: "shipments", ID: "s", Local: shipment(t)}
	moving := func(fs ...core.Family) core.Promotion {
		return core.Promotion{Modes: []string{"G"}, Init: "G", Families: fs, Syncs: []core.Sync{{Event: "MOVE", Targets: []core.Target{
			{Map: "shipments", ID: "s", Event: "MOVE"},
			{Map: "locations", ID: "from", Event: "DEPART"},
		}}}}
	}

	// Execute
	want, _, err := promote(moving(locations, shipments))
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := promote(moving(shipments, locations))
	if err != nil {
		t.Fatal(err)
	}

	// Assert
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Promote (-by name +reversed):\n%s", diff)
	}
}
