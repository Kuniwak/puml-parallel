package ircover_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/guard"
	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func TestUniverseListsEachLeafOfAGuardTrueAndFalse(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader(forked))
	guards := [][]guardtree.Tree{{guardtree.Leaf(), guardtree.Or(guardtree.Leaf(), guardtree.Not(guardtree.Leaf()))}, nil, nil}

	// Execute
	got := ircover.NewWithGuards(d, guards).Universe()

	// Assert
	want := []cover.Key{
		{Criterion: "edge", Item: "A --> B : p (test.puml:L6)"},
		{Criterion: "edge", Item: "A --> C : p (test.puml:L7)"},
		{Criterion: "edge", Item: "C --> A : tau (test.puml:L8)"},
		{Criterion: "start-end", Item: "[*] --> A (test.puml:L5)"},
		{Criterion: "refusal", Item: "A refuses ✓"},
		{Criterion: "refusal", Item: "B refuses p"},
		{Criterion: "refusal", Item: "B refuses ✓"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 0 / leaf : true"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 0 / leaf : false"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 1 / or.0 : true"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 1 / or.0 : false"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 1 / or.1/not : true"},
		{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 1 / or.1/not : false"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}

func TestGuardRowsNameTheItemsEveryRunCoversAndThoseSomeDo(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, "test.puml", strings.NewReader(forked))
	all := []guard.Item{{Edge: 1, Conjunct: 0, Leaf: "leaf", Value: true}}
	some := []guard.Item{{Edge: 0, Conjunct: 2, Leaf: "or.0", Value: false}}

	// Execute
	rows, partial := ircover.New(d).GuardRows("t.json", all, some)

	// Assert
	wantRows := []cover.Row{{Candidate: "t.json", Criterion: "guard", Item: "A --> C : p (test.puml:L7) / conjunct 0 / leaf : true"}}
	if diff := cmp.Diff(wantRows, rows); diff != "" {
		t.Errorf("rows (-want +got):\n%s", diff)
	}
	wantPartial := []cover.Key{{Criterion: "guard", Item: "A --> B : p (test.puml:L6) / conjunct 2 / or.0 : false"}}
	if diff := cmp.Diff(wantPartial, partial); diff != "" {
		t.Errorf("partial (-want +got):\n%s", diff)
	}
}
