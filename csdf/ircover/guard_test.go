package ircover_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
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
