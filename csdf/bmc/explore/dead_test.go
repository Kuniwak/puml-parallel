package explore

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v13/csdf/clause"
)

func TestAStateTestSaysWhetherSomeValuePassesIt(t *testing.T) {
	k1, k2 := value.String("k1"), value.String("k2")
	at := func(s string) *value.Value { return value.Rec(s, value.Map()) }
	m := func(entries ...value.Entry) *value.Value { return value.Map(entries...) }
	tests := map[string]struct {
		test      stateTest
		m         *value.Value
		alive, ok bool
	}{
		"in, a value a key":                {test: stateTest{op: clause.OpIn}, m: m(value.Entry{Key: k2, Val: value.Int(0)}), alive: true, ok: true},
		"in, no value a key":               {test: stateTest{op: clause.OpIn}, m: m(), alive: false, ok: true},
		"notin, a value no key":            {test: stateTest{op: clause.OpNotIn}, m: m(value.Entry{Key: k1, Val: value.Int(0)}), alive: true, ok: true},
		"notin, every value a key":         {test: stateTest{op: clause.OpNotIn}, m: m(value.Entry{Key: k1, Val: value.Int(0)}, value.Entry{Key: k2, Val: value.Int(0)}), alive: false, ok: true},
		"at, an entry at a state tested":   {test: stateTest{op: clause.OpAt, states: []string{"s", "u"}}, m: m(value.Entry{Key: k2, Val: at("u")}), alive: true, ok: true},
		"at, entries at no state tested":   {test: stateTest{op: clause.OpAt, states: []string{"s"}}, m: m(value.Entry{Key: k1, Val: at("t")}, value.Entry{Key: k2, Val: at("t")}), alive: false, ok: true},
		"at, every key missing":            {test: stateTest{op: clause.OpAt, states: []string{"s"}}, m: m(), alive: false, ok: true},
		"at, an entry no instance":         {test: stateTest{op: clause.OpAt, states: []string{"s"}}, m: m(value.Entry{Key: k1, Val: value.Int(5)}), ok: false},
		"at, an entry no instance, after":  {test: stateTest{op: clause.OpAt, states: []string{"s"}}, m: m(value.Entry{Key: k1, Val: at("s")}, value.Entry{Key: k2, Val: value.Int(5)}), ok: false},
		"the value of the map is no map":   {test: stateTest{op: clause.OpIn}, m: value.Int(3), ok: false},
		"at, the value of the map no map":  {test: stateTest{op: clause.OpAt, states: []string{"s"}}, m: value.String("x"), ok: false},
		"a key outside the values ignored": {test: stateTest{op: clause.OpIn}, m: m(value.Entry{Key: value.String("k3"), Val: value.Int(0)}), alive: false, ok: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			alive, ok := tc.test.passes([]*value.Value{k1, k2}, tc.m)

			// Assert
			if alive != tc.alive || ok != tc.ok {
				t.Errorf("got (alive %v, ok %v), want (alive %v, ok %v)", alive, ok, tc.alive, tc.ok)
			}
		})
	}
}

func TestAnEdgeIsDeadWhenATellingTestNoValuePasses(t *testing.T) {
	k1 := value.String("k1")
	empty, notMap := value.Map(), value.Int(3)
	in := func(at int, telling bool) stateTest {
		return stateTest{op: clause.OpIn, level: 0, at: at, telling: telling}
	}
	notin := func(at int) stateTest { return stateTest{op: clause.OpNotIn, level: 0, at: at, telling: true} }
	tests := map[string]struct {
		tests []stateTest
		vars  []*value.Value
		want  bool
	}{
		"no test":                               {vars: []*value.Value{empty}, want: false},
		"a test no value passes":                {tests: []stateTest{in(0, true)}, vars: []*value.Value{empty}, want: true},
		"a test no value passes, not telling":   {tests: []stateTest{in(0, false)}, vars: []*value.Value{empty}, want: false},
		"a test passed, then one not":           {tests: []stateTest{notin(0), in(0, true)}, vars: []*value.Value{empty}, want: true},
		"a test that fails with an error first": {tests: []stateTest{in(1, true), in(0, true)}, vars: []*value.Value{empty, notMap}, want: false},
		"a test some value passes":              {tests: []stateTest{in(0, true)}, vars: []*value.Value{value.Map(value.Entry{Key: k1, Val: value.Int(0)})}, want: false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			p := &plan{levels: []level{{values: []*value.Value{k1}}}, tests: tc.tests}

			// Execute
			got := p.dead(tc.vars)

			// Assert
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
