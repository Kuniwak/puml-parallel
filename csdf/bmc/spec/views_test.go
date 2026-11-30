package spec

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v9/csdf/bmc/value"
)

func someViews() *Views {
	return NewViews(map[string]Place{
		"idle": {At: []string{"READY"}, Of: []string{"READY", "BUSY"}},
		"run":  {At: []string{"BUSY"}, Of: []string{"READY", "BUSY"}},
	})
}

func TestAtSaysWhetherAnInstanceIsAtOneOfViews(t *testing.T) {
	vs := someViews()
	idle := value.Rec("idle", Dict())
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
			if got := vs.At(idle, c.views...); got != c.want {
				t.Errorf("At(%v, %v) = %v, want %v", idle, c.views, got, c.want)
			}
		})
	}
}

func TestAtRaisesOfWhatIsNoInstance(t *testing.T) {
	if err := raised(func() { someViews().At(Dict(), "READY") }); !IsKind(err, TypeError) {
		t.Errorf("At of a map raised %v, want a TypeError", err)
	}
}

func TestAtRaisesWhatIsNoViewOfAnInstance(t *testing.T) {
	vs := someViews()
	cases := []struct {
		name string
		r    *value.Value
		view string
	}{
		{"an instance at a state with no views", value.Rec("gone", Dict()), "READY"},
		{"a view of no family of the instance", value.Rec("idle", Dict()), "OTHER"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := raised(func() { vs.At(c.r, c.view) }); !IsKind(err, ValueError) {
				t.Errorf("At(%v, %s) raised %v, want a ValueError", c.r, c.view, err)
			}
		})
	}
}
