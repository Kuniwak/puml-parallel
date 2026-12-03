package checks

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v13/csdf/glue"
)

func ids() Domain { return Listed(value.String("a"), value.String("b")) }

func aModule() Module {
	return Module{
		Types: map[string]Domain{
			"ID":   ids(),
			"N":    Sample(Listed(value.Int(0), value.Int(1)), Listed(value.Int(2))),
			"R":    Record(Field{Name: "id", Domain: ids()}, Field{Name: "n", Domain: Listed(value.Int(0))}),
			"Big":  OnDemandRecord(Field{Name: "id", Domain: ids()}),
			"ID⇸N": PartialMap(ids(), Listed(value.Int(0)), -1),
		},
		Ghosts: []Ghost{{Name: "served", Initial: value.Int(0), Updates: map[string]Update{
			"serve": {Reads: []string{"served"}, Fn: func(b glue.Binding) *value.Value { return b["served"] }},
		}}},
		Invariants: []Invariant{{Name: "ok", ReadsAll: true, Holds: func(glue.Binding) bool { return true }}},
		Environment: map[string]Given{
			"$_0 holds": Decide(func(...*value.Value) bool { return true }),
			"f($_0)":    Apply(func(args ...*value.Value) *value.Value { return args[0] }),
			"it rains":  Truth(false),
			"it snows":  Leave(),
		},
		Symmetric: []string{"ID"},
	}
}

func TestCheckTakesAModuleOfTheShapesOfCsdfbmcValues(t *testing.T) {
	if err := aModule().Check(); err != nil {
		t.Errorf("Check() = %v, want nil", err)
	}
}

func TestCheckRefusesWhatCsdfbmcRefuses(t *testing.T) {
	cases := []struct {
		name   string
		change func(m *Module)
		want   string
	}{
		{"a sample with nothing beyond", func(m *Module) { m.Types["N"] = Sample(ids(), Listed()) }, "beyond"},
		{"a sample with a value of it beyond", func(m *Module) { m.Types["N"] = Sample(ids(), Listed(value.String("a"))) }, "beyond"},
		{"a sample of records with a record of it beyond", func(m *Module) {
			m.Types["N"] = Sample(Record(Field{Name: "id", Domain: ids()}), Record(Field{Name: "id", Domain: Listed(value.String("b"), value.String("c"))}))
		}, "beyond"},
		{"a sample of an on_demand_record", func(m *Module) {
			m.Types["N"] = Sample(OnDemandRecord(Field{Name: "id", Domain: ids()}), Listed(value.Int(9)))
		}, "on_demand_record"},
		{"a sample with an on_demand_record beyond", func(m *Module) { m.Types["N"] = Sample(ids(), OnDemandRecord(Field{Name: "id", Domain: ids()})) }, "on_demand_record"},
		{"a record with a field given twice", func(m *Module) {
			m.Types["R"] = Record(Field{Name: "id", Domain: ids()}, Field{Name: "id", Domain: ids()})
		}, "id"},
		{"an on_demand_record with a field given twice", func(m *Module) {
			m.Types["Big"] = OnDemandRecord(Field{Name: "id", Domain: ids()}, Field{Name: "id", Domain: ids()})
		}, "id"},
		{"a record of an on_demand_record", func(m *Module) { m.Types["R"] = Record(Field{Name: "x", Domain: OnDemandRecord()}) }, "on_demand_record"},
		{"a partial map of an on_demand_record", func(m *Module) { m.Types["M"] = PartialMap(OnDemandRecord(), ids(), -1) }, "on_demand_record"},
		{"the type any", func(m *Module) { m.Types["any"] = ids() }, "any"},
		{"a symmetric type TYPES has not", func(m *Module) { m.Symmetric = []string{"Nope"} }, "Nope"},
		{"a ghost update with no function", func(m *Module) { m.Ghosts[0].Updates["serve"] = Update{} }, "served"},
		{"an update that says not what it reads", func(m *Module) {
			u := m.Ghosts[0].Updates["serve"]
			u.Reads = nil
			m.Ghosts[0].Updates["serve"] = u
		}, "served"},
		{"an update that reads names and every name", func(m *Module) {
			u := m.Ghosts[0].Updates["serve"]
			u.ReadsAll = true
			m.Ghosts[0].Updates["serve"] = u
		}, "served"},
		{"an invariant that says not what it reads", func(m *Module) { m.Invariants[0].ReadsAll = false }, "ok"},
		{"an invariant with no function", func(m *Module) { m.Invariants[0].Holds = nil }, "ok"},
		{"a function given by nothing", func(m *Module) { m.Environment["x"] = Given{} }, "x"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := aModule()
			c.change(&m)
			err := m.Check()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Check() = %v, want an error naming %s", err, c.want)
			}
		})
	}
}
