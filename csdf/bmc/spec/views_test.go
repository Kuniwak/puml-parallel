package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"
)

func idleInstance() *value.Value {
	return value.Instance(Dict(Str("n"), Int(1)), []string{"READY"}, []string{"READY", "BUSY"})
}

func TestAtSaysWhetherAnInstanceIsAtOneOfViews(t *testing.T) {
	idle := idleInstance()
	cases := []struct {
		name  string
		views []string
		want  bool
	}{
		{"its view", []string{"READY"}, true},
		{"another view", []string{"BUSY"}, false},
		{"one of views", []string{"BUSY", "READY"}, true},
		{"no view", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := At(idle, c.views...); got != c.want {
				t.Errorf("At(%v, %v) = %v, want %v", idle, c.views, got, c.want)
			}
		})
	}
}

func TestAtRaisesOfWhatIsNoInstanceOrNoViewOfIt(t *testing.T) {
	cases := []struct {
		name string
		r    *value.Value
		view string
	}{
		{"a map", Dict(), "READY"},
		{"a view of no family of the instance", idleInstance(), "OTHER"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := raised(func() { At(c.r, c.view) }); !IsKind(err, ValueError) {
				t.Errorf("At(%v, %s) raised %v, want a ValueError", c.r, c.view, err)
			}
		})
	}
}

func TestAnInstanceIsReadAsTheMapOfItsFields(t *testing.T) {
	idle := idleInstance()
	if !IsInstance(idle) || !In(Str("n"), idle) || !value.Equal(Field(idle, "n"), Int(1)) || !value.Equal(Keys(idle), Tup(Str("n"))) {
		t.Errorf("the instance %v is not read as the map of its fields", idle)
	}
}
