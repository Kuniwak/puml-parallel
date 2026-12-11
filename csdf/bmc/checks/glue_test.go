package checks

import (
	"errors"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func vs(xs ...*value.Value) *[]*value.Value { return &xs }

func rec(kvs ...any) *value.Value {
	var es []value.Entry
	for i := 0; i < len(kvs); i += 2 {
		es = append(es, value.Entry{Key: value.String(kvs[i].(string)), Val: kvs[i+1].(*value.Value)})
	}
	return value.Map(es...)
}

func TestGlueTypesListTheValuesOfEachTypeAsTheChecksRequestDoes(t *testing.T) {
	a, b, zero, one, two := value.String("a"), value.String("b"), value.Int(0), value.Int(1), value.Int(2)
	tests := map[string]struct {
		domain Domain
		want   protocol.Type
	}{
		"listed": {domain: Listed(a, b), want: protocol.Type{Domain: protocol.Domain{Values: vs(a, b)}}},
		"a sample": {domain: Sample(Listed(zero), Listed(one)), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(zero), Beyond: []*value.Value{one}},
			Wider:  &protocol.Domain{Values: vs(zero, one)},
		}},
		"a record, its fields in the order they are given": {domain: Record(Field{Name: "n", Domain: Listed(zero, one)}, Field{Name: "id", Domain: Listed(a)}), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(rec("n", zero, "id", a), rec("n", one, "id", a)),
				Record: map[string]protocol.Domain{"id": {Values: vs(a)}, "n": {Values: vs(zero, one)}}, Parts: []string{"n", "id"}},
		}},
		"a sample of records, records beyond it": {domain: Sample(Record(Field{Name: "n", Domain: Listed(zero)}), Record(Field{Name: "n", Domain: Listed(one, two)})), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(rec("n", zero)), Beyond: []*value.Value{rec("n", one), rec("n", two)}},
			Wider:  &protocol.Domain{Values: vs(rec("n", zero), rec("n", one), rec("n", two))},
		}},
		"a sample beyond by a partial map": {domain: Sample(Listed(rec("a", one)), PartialMap(Listed(a), Listed(zero), 1)), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(rec("a", one)), Beyond: []*value.Value{rec(), rec("a", zero)}},
			Wider:  &protocol.Domain{Values: vs(rec("a", one), rec(), rec("a", zero))},
		}},
		"an on_demand_record": {domain: OnDemandRecord(Field{Name: "id", Domain: Listed(a)}), want: protocol.Type{
			Domain: protocol.Domain{OnDemandRecord: map[string]protocol.Domain{"id": {Values: vs(a)}}, Parts: []string{"id"}},
		}},
		"a partial map, by size, then keys, then values": {domain: PartialMap(Listed(a, b), Listed(zero, one), 1), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(rec(), rec("a", zero), rec("a", one), rec("b", zero), rec("b", one))},
		}},
		"a record of a sample, wider by the values beyond it": {domain: Record(Field{Name: "n", Domain: Sample(Listed(zero), Listed(two))}), want: protocol.Type{
			Domain: protocol.Domain{Values: vs(rec("n", zero)), Record: map[string]protocol.Domain{"n": {Values: vs(zero), Beyond: []*value.Value{two}}}, Parts: []string{"n"}},
			Wider:  &protocol.Domain{Values: vs(rec("n", zero), rec("n", two)), Record: map[string]protocol.Domain{"n": {Values: vs(zero, two)}}, Parts: []string{"n"}},
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			m := Module{Types: map[string]Domain{"T": tc.domain}}

			// Execute
			got, err := m.Glue()

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, got.Types["T"], cmp.Comparer(value.Equal)); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestGlueGivesTheGhostsInvariantsEnvironmentAndSymmetricTypes(t *testing.T) {
	// Setup
	yes, no := true, false
	reads := func(ns ...string) *[]string { return &ns }
	m := aModule()
	m.Ghosts[0].Updates["serve"] = Update{Reads: []string{"served", "a"}, Fn: m.Ghosts[0].Updates["serve"].Fn}
	m.Invariants = append(m.Invariants, Invariant{Name: "small", Reads: []string{"z", "served"}, Holds: func(protocol.Binding) bool { return true }})
	m.Environment["it shines"] = Truth(true)

	// Execute
	got, err := m.Glue()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := protocol.Checks{
		Symmetric:  []string{"ID"},
		Ghosts:     []protocol.Ghost{{Name: "served", Initial: value.Int(0), Updates: map[string]*[]string{"serve": reads("a", "served")}}},
		Invariants: []protocol.Invariant{{Name: "ok"}, {Name: "small", Reads: reads("served", "z")}},
		Environment: map[string]protocol.Given{
			"$_0 holds": {Function: true}, "f($_0)": {Function: true},
			"it rains": {Truth: &no}, "it shines": {Truth: &yes},
		},
	}
	got.Types = nil
	if d := cmp.Diff(want, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestTheModuleAnswersTheGhostsAndInvariantsOfABinding(t *testing.T) {
	m := Module{
		Ghosts: []Ghost{
			{Name: "total", Initial: value.Int(0), Updates: map[string]Update{
				"add": {Reads: []string{"total", "n"}, Fn: func(b protocol.Binding) *value.Value {
					return value.Int(b["total"].BigInt().Int64() + b["n"].BigInt().Int64())
				}},
			}},
			{Name: "count", Initial: value.Int(0)},
		},
		Invariants: []Invariant{
			{Name: "small", Reads: []string{"total"}, Holds: func(b protocol.Binding) bool { return b["total"].BigInt().Int64() < 3 }},
			{Name: "never", Reads: []string{"unbound"}, Holds: func(protocol.Binding) bool { return false }},
			{Name: "nothing", ReadsAll: true, Holds: func(b protocol.Binding) bool { return len(b) == 0 }},
		},
	}
	b := protocol.Binding{"total": value.Int(2), "n": value.Int(5), "count": value.Int(7)}

	t.Run("ghosts", func(t *testing.T) {
		got, err := m.GhostsAfter("add", b)
		if err != nil {
			t.Fatal(err)
		}
		if d := cmp.Diff([]*value.Value{value.Int(7), value.Int(7)}, got, cmp.Comparer(value.Equal)); d != "" {
			t.Errorf("(-want +got):\n%s", d)
		}
	})
	t.Run("a ghost update reading what the step does not bind", func(t *testing.T) {
		_, err := m.GhostsAfter("add", protocol.Binding{"total": value.Int(0), "count": value.Int(0)})
		var unbound *UnboundError
		if !errors.As(err, &unbound) || unbound.Name != "n" {
			t.Errorf("err = %v, want an UnboundError of n", err)
		}
	})
	t.Run("invariants", func(t *testing.T) {
		got, err := m.Broken(protocol.Binding{"total": value.Int(3)})
		if err != nil {
			t.Fatal(err)
		}
		if d := cmp.Diff([]string{"small", "nothing"}, got); d != "" {
			t.Errorf("(-want +got):\n%s", d)
		}
	})
	t.Run("a panic of an update", func(t *testing.T) {
		m := Module{Ghosts: []Ghost{{Name: "g", Updates: map[string]Update{"e": {ReadsAll: true, Fn: func(protocol.Binding) *value.Value { panic("boom") }}}}}}
		if _, err := m.GhostsAfter("e", protocol.Binding{}); err == nil || !strings.Contains(err.Error(), "boom") {
			t.Errorf("err = %v, want the panic as an error", err)
		}
	})
}

func TestTheModuleNamesTheUpdateOrInvariantThatPanicsAsCsdfbmcDoes(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]struct {
		ask  func() error
		want string
	}{
		"an update": {ask: func() error {
			m := Module{Ghosts: []Ghost{{Name: "g", Updates: map[string]Update{"e": {ReadsAll: true, Fn: func(protocol.Binding) *value.Value { panic(boom) }}}}}}
			_, err := m.GhostsAfter("e", protocol.Binding{})
			return err
		}, want: "the update of ghost 'g' on e: boom"},
		"an invariant": {ask: func() error {
			m := Module{Invariants: []Invariant{{Name: "inv", ReadsAll: true, Holds: func(protocol.Binding) bool { panic(boom) }}}}
			_, err := m.Broken(protocol.Binding{})
			return err
		}, want: "the invariant 'inv': boom"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			err := tc.ask()

			// Assert
			if !errors.Is(err, boom) || err.Error() != tc.want {
				t.Errorf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestTheModuleAnswersTheFunctionsOfTheEnvironment(t *testing.T) {
	m := aModule()
	yes, no := true, false
	tests := map[string]struct {
		fn   string
		want *bool
	}{
		"decided": {fn: "$_0 holds", want: &yes},
		"a truth": {fn: "it rains", want: &no},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := m.Decide(tc.fn, []*value.Value{value.Int(1)})
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
	t.Run("applied", func(t *testing.T) {
		got, err := m.Apply("f($_0)", []*value.Value{value.Int(4)})
		if err != nil || !value.Equal(got, value.Int(4)) {
			t.Errorf("Apply = %v, %v; want 4", got, err)
		}
	})
	t.Run("undeclared", func(t *testing.T) {
		var undeclared *UndeclaredError
		if _, err := m.Decide("no such", nil); !errors.As(err, &undeclared) {
			t.Errorf("err = %v, want an UndeclaredError", err)
		}
		if _, err := m.Apply("it rains", nil); !errors.As(err, &undeclared) {
			t.Errorf("err = %v, want an UndeclaredError", err)
		}
	})
	t.Run("given nothing", func(t *testing.T) {
		m := aModule()
		m.Environment["it snows"] = Given{}
		got, err := m.Decide("it snows", nil)
		if err == nil || !strings.Contains(err.Error(), "ENVIRONMENT gives it snows by nothing") {
			t.Errorf("Decide = %v, %v; want an error saying ENVIRONMENT gives it by nothing", got, err)
		}
	})
}

func TestTheDataGivesTheTypesGivenItsSymmetricTypesAndEnvironmentAsTheChecksRequestDoes(t *testing.T) {
	// Setup
	yes := true
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"ID": "Ids"}, "symmetric": ["ID"],
		"environment": {"it shines": true, "f($_0)": {"apply": "F"}, "$_0 holds": {"decide": "Holds"}}}`))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	got, err := d.Glue(map[string]Domain{"ID": Listed(value.String("a"), value.String("b"))})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	ids := []*value.Value{value.String("a"), value.String("b")}
	want := protocol.Checks{
		Types:       map[string]protocol.Type{"ID": {Domain: protocol.Domain{Values: &ids}}},
		Symmetric:   []string{"ID"},
		Environment: map[string]protocol.Given{"it shines": {Truth: &yes}, "f($_0)": {Function: true}, "$_0 holds": {Function: true}},
	}
	if diff := cmp.Diff(want, got, cmp.Comparer(value.Equal)); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestValuesAreTheFunctionsGivingWhatTheGluesChecksAnswerGives(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"L": "Lamps"}, "ghosts": [{"name": "g", "initial": "Zero", "updates": {}}, {"name": "h", "initial": "One", "updates": {}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	answer := protocol.DataChecks{Types: []byte(`{"L": {"values": ["l0"]}}`),
		Ghosts: []protocol.Ghost{{Name: "h", Initial: value.Int(1)}, {Name: "g", Initial: value.Int(0)}}}

	// Execute
	fs, err := d.Values(answer)

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if got := fs["Lamps"].Domain(); !cmp.Equal(Listed(value.String("l0")), got, cmp.AllowUnexported(Domain{}), cmp.Comparer(value.Equal)) {
		t.Errorf("Lamps() = %v, want the listed l0", got)
	}
	if !value.Equal(fs["Zero"].Value(), value.Int(0)) || !value.Equal(fs["One"].Value(), value.Int(1)) {
		t.Errorf("Zero() = %v, One() = %v; want each ghost's initial value by its name", fs["Zero"].Value(), fs["One"].Value())
	}
}

func TestValuesRefuseAnAnswerMissingAGhost(t *testing.T) {
	// Setup
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {}, "ghosts": [{"name": "g", "initial": "Zero", "updates": {}}]}`))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = d.Values(protocol.DataChecks{Types: []byte(`{}`)})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "ghost g") {
		t.Errorf("err = %v, want one naming the ghost g", err)
	}
}
