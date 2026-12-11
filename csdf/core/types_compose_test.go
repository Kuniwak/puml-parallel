package core_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core/coretest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/types"

	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

func TestComposeKeepsTheTypesOfBothSides(t *testing.T) {
	// Setup
	l := coretest.Typed(coretest.OneState(t, "p", []string{"x"}, "$x' = 0", coretest.Loop(t, "p", coretest.Ev("put", coretest.Send("x")), "", "$x' = $x")),
		map[string]types.Type{"x": types.Named("N")}, map[string][]types.Type{"put": {types.Named("N")}})
	r := coretest.Typed(coretest.OneState(t, "c", []string{"x"}, "$x' = 0", coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "$x' = $v"),
		coretest.Loop(t, "c", coretest.Ev("stop"), "", "$x' = $x")),
		map[string]types.Type{"x": types.Named("M")}, map[string][]types.Type{"put": {types.Named("N")}, "stop": {}})

	// Execute
	got, err := core.Compose(l, r, []string{"put"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]types.Type{"x": types.Named("N"), "x2": types.Named("M")}, got.Types); diff != "" {
		t.Errorf("Types (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(map[string][]types.Type{"put": {types.Named("N")}, "stop": {}}, got.Channels); diff != "" {
		t.Errorf("Channels (-want +got):\n%s", diff)
	}
}

func TestComposeRefusesAChannelTheSidesDeclareApart(t *testing.T) {
	// Setup
	l := coretest.Typed(coretest.OneState(t, "p", nil, "", coretest.Loop(t, "p", coretest.Ev("put", coretest.Send("x")), "", "")), nil, map[string][]types.Type{"put": {types.Named("N")}})
	r := coretest.Typed(coretest.OneState(t, "c", nil, "", coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "")), nil, map[string][]types.Type{"put": {types.Named("M")}})

	// Execute
	_, err := core.Compose(l, r, []string{"put"})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the channel put is declared put : N on one side and put : M on the other") {
		t.Errorf("Compose: got %v, want a refusal of the two declarations of put", err)
	}
}

func TestHideBindsAFieldByTheTypeOfItsChannel(t *testing.T) {
	// Setup
	d := coretest.Typed(coretest.OneState(t, "c", []string{"got"}, "$got' = 0", coretest.Loop(t, "c", coretest.Ev("put", coretest.Recv("v")), "", "$got' = $v")),
		map[string]types.Type{"got": types.Named("N")}, map[string][]types.Type{"put": {types.Named("N")}, "keep": {}})

	// Execute
	got, err := core.Hide(d, []string{"put"})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if want := "@exists(v : N) ($got' = $v)"; printed(t, got.Edges[0].Post) != want {
		t.Errorf("the post is %s, want %s", printed(t, got.Edges[0].Post), want)
	}
	if diff := cmp.Diff(map[string][]types.Type{"keep": {}}, got.Channels); diff != "" {
		t.Errorf("Channels (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(d.Types, got.Types); diff != "" {
		t.Errorf("Types (-want +got):\n%s", diff)
	}
}

func printed(t *testing.T, f clause.And) string {
	t.Helper()
	s, err := clause.Print(f)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
