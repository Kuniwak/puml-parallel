package checks

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

func someFunctions() Functions {
	return Functions{
		"added":    {Params: []string{"total", "n"}, Value: func(args ...*value.Value) *value.Value { return value.Tuple(args...) }},
		"is_small": {Params: []string{"total"}, Truth: func(args ...*value.Value) bool { return value.Equal(args[0], value.Int(0)) }},
		"fits":     {Params: []string{"x"}, Truth: func(args ...*value.Value) bool { return true }},
		"f":        {Params: []string{"x"}, Value: func(args ...*value.Value) *value.Value { return args[0] }},
		"Ids":      {Domain: func() Domain { return Listed(value.String("a")) }},
		"Zero":     {Value: func(...*value.Value) *value.Value { return value.Int(0) }},
	}
}

func someData(t *testing.T) *Data {
	t.Helper()
	d, err := ReadData(strings.NewReader(`{"csdf-checks": 2, "types": {"ID": "Ids"}, "symmetric": ["ID"],
	  "ghosts": [{"name": "total", "initial": "Zero", "updates": {"add": "added"}}],
	  "invariants": [{"name": "small", "holds": "is_small"}],
	  "environment": {"$_0 is open": true, "$_0 fits": {"decide": "fits"}, "f($_0)": {"apply": "f"}}}`))

	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}
	return d
}

func TestModuleCallsTheFunctionsTheDataNamesWithTheNamesTheyRead(t *testing.T) {
	yes := true
	cases := []struct {
		name   string
		answer func(m Module) (any, error)
		want   any
	}{
		{"an update", func(m Module) (any, error) {
			return m.GhostsAfter("add", protocol.Binding{"total": value.Int(1), "n": value.Int(2), "other": value.Int(3)})
		}, []*value.Value{value.Tuple(value.Int(1), value.Int(2))}},
		{"an invariant", func(m Module) (any, error) { return m.Broken(protocol.Binding{"total": value.Int(1)}) }, []string{"small"}},
		{"a decision", func(m Module) (any, error) { return m.Decide("$_0 fits", []*value.Value{value.Int(1)}) }, &yes},
		{"an application", func(m Module) (any, error) { return m.Apply("f($_0)", []*value.Value{value.Int(1)}) }, value.Int(1)},
		{"a decision of a truth value", func(m Module) (any, error) { return m.Decide("$_0 is open", nil) }, &yes},
		{"the symmetric types", func(m Module) (any, error) { return m.Symmetric, nil }, []string{"ID"}},
		{"an initial value", func(m Module) (any, error) { return m.Ghosts[0].Initial, nil }, value.Int(0)},
		{"the types", func(m Module) (any, error) { return m.Types, nil }, map[string]Domain{"ID": Listed(value.String("a"))}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			m, err := someData(t).Module(someFunctions())
			if err != nil {
				t.Fatalf("Module: %v", err)
			}

			// Execute
			got, err := c.answer(m)

			// Assert
			if err != nil || !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, %v, want %#v", got, err, c.want)
			}
		})
	}
}

func TestModuleRefusesAFunctionTheFunctionsDoNotGiveAsNamed(t *testing.T) {
	cases := []struct {
		name   string
		change func(fs Functions)
		want   string
	}{
		{"an update not defined", func(fs Functions) { delete(fs, "added") }, "added"},
		{"an update of a truth", func(fs Functions) { fs["added"] = Function{Params: []string{"n"}, Truth: fs["is_small"].Truth} }, "added"},
		{"an invariant of a value", func(fs Functions) { fs["is_small"] = Function{Params: []string{"n"}, Value: fs["f"].Value} }, "is_small"},
		{"a decision of a value", func(fs Functions) { fs["fits"] = fs["f"] }, "fits"},
		{"an application of a truth", func(fs Functions) { fs["f"] = fs["fits"] }, "f"},
		{"a type not defined", func(fs Functions) { delete(fs, "Ids") }, "Ids"},
		{"a type of a value", func(fs Functions) { fs["Ids"] = fs["Zero"] }, "Ids"},
		{"a type of a parameter", func(fs Functions) { fs["Ids"] = Function{Params: []string{"n"}, Domain: fs["Ids"].Domain} }, "Ids"},
		{"an initial value not defined", func(fs Functions) { delete(fs, "Zero") }, "Zero"},
		{"an initial value of a parameter", func(fs Functions) { fs["Zero"] = fs["f"] }, "Zero"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			fs := someFunctions()
			c.change(fs)
			d := someData(t)

			// Execute
			_, err := d.Module(fs)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Module = %v, want an error naming %q", err, c.want)
			}
		})
	}
}

func TestModuleOfGivesTheModuleOfTheDataRead(t *testing.T) {
	// Setup
	raw := []byte(`{"csdf-checks": 2, "types": {}, "invariants": [{"name": "small", "holds": "is_small"}]}`)
	fs := someFunctions()

	// Execute
	m, err := ModuleOf(bytes.NewReader(raw), fs)

	// Assert
	if err != nil {
		t.Fatalf("ModuleOf: %v", err)
	}
	var names []string
	for _, inv := range m.Invariants {
		names = append(names, inv.Name)
	}
	if !reflect.DeepEqual(names, []string{"small"}) {
		t.Errorf("the invariants = %v, want small alone", names)
	}
}

func TestModuleOfRefusesWhatReadDataOrModuleRefuses(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"data malformed", `{"csdf-checks": 1, "types": {}}`, "csdf-checks 1"},
		{"a function not given", `{"csdf-checks": 2, "types": {}, "invariants": [{"name": "small", "holds": "none"}]}`, "none"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			fs := someFunctions()

			// Execute
			_, err := ModuleOf(strings.NewReader(c.data), fs)

			// Assert
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("ModuleOf = %v, want an error naming %q", err, c.want)
			}
		})
	}
}
