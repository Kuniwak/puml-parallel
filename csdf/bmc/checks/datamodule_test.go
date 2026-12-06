package checks

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

func someFunctions() Functions {
	return Functions{
		"added":    {Params: []string{"total", "n"}, Value: func(args ...*value.Value) *value.Value { return value.Tuple(args...) }},
		"is_small": {Params: []string{"total"}, Truth: func(args ...*value.Value) bool { return value.Equal(args[0], value.Int(0)) }},
		"fits":     {Params: []string{"x"}, Truth: func(args ...*value.Value) bool { return true }},
		"f":        {Params: []string{"x"}, Value: func(args ...*value.Value) *value.Value { return args[0] }},
	}
}

func someData(t *testing.T) *Data {
	t.Helper()
	d, err := ReadData([]byte(`{"csdf-checks": 1, "types": {"ID": {"values": ["a"]}}, "symmetric": ["ID"],
	  "ghosts": [{"name": "total", "initial": 0, "updates": {"add": "added"}}],
	  "invariants": [{"name": "small", "holds": "is_small"}],
	  "environment": {"$_0 is open": true, "$_0 is fine": null, "$_0 fits": {"decide": "fits"}, "f($_0)": {"apply": "f"}}}`))
	if err != nil {
		t.Fatalf("ReadData: %v", err)
	}
	return d
}

func TestModuleCallsTheFunctionsTheDataNamesWithTheNamesTheyRead(t *testing.T) {
	m, err := someData(t).Module(someFunctions())
	if err != nil {
		t.Fatalf("Module: %v", err)
	}
	after, err := m.GhostsAfter("add", glue.Binding{"total": value.Int(1), "n": value.Int(2), "other": value.Int(3)})
	if err != nil || !value.Equal(after[0], value.Tuple(value.Int(1), value.Int(2))) {
		t.Errorf("GhostsAfter = %v, %v", after, err)
	}
	broken, err := m.Broken(glue.Binding{"total": value.Int(1)})
	if err != nil || !reflect.DeepEqual(broken, []string{"small"}) {
		t.Errorf("Broken = %v, %v", broken, err)
	}
	decided, err := m.Decide("$_0 fits", []*value.Value{value.Int(1)})
	if err != nil || decided == nil || !*decided {
		t.Errorf("Decide = %v, %v", decided, err)
	}
	applied, err := m.Apply("f($_0)", []*value.Value{value.Int(1)})
	if err != nil || !value.Equal(applied, value.Int(1)) {
		t.Errorf("Apply = %v, %v", applied, err)
	}
	if leave, err := m.Decide("$_0 is fine", nil); err != nil || leave != nil {
		t.Errorf("Decide of null = %v, %v", leave, err)
	}
	if !reflect.DeepEqual(m.Symmetric, []string{"ID"}) || !value.Equal(m.Ghosts[0].Initial, value.Int(0)) {
		t.Errorf("Module = %#v", m)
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
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := someFunctions()
			c.change(fs)
			_, err := someData(t).Module(fs)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Module = %v, want an error naming %q", err, c.want)
			}
		})
	}
}

func TestModuleOfIsTheModuleOfTheDataRead(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"data read", `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "small", "holds": "is_small"}]}`, ""},
		{"data malformed", `{"csdf-checks": 2, "types": {}}`, "csdf-checks 2"},
		{"a function not given", `{"csdf-checks": 1, "types": {}, "invariants": [{"name": "small", "holds": "none"}]}`, "none"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Setup
			fs := someFunctions()

			// Execute
			m, err := ModuleOf([]byte(c.data), fs)

			// Assert
			if c.want == "" && (err != nil || len(m.Invariants) != 1 || m.Invariants[0].Name != "small") {
				t.Errorf("ModuleOf = %#v, %v, want the invariant small", m, err)
			}
			if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Errorf("ModuleOf = %v, want an error naming %q", err, c.want)
			}
		})
	}
}
