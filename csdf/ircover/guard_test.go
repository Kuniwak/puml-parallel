package ircover_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"

	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/google/go-cmp/cmp"
)

func leaf() ircover.Tree                  { return ircover.Tree{Leaf: true} }
func or(ts ...ircover.Tree) ircover.Tree  { return ircover.Tree{Or: ts} }
func and(ts ...ircover.Tree) ircover.Tree { return ircover.Tree{And: ts} }
func not(t ircover.Tree) ircover.Tree     { return ircover.Tree{Not: &t} }

func TestLeafPathsNamesEachLeafByItsPathFromTheRoot(t *testing.T) {
	testCases := map[string]struct {
		Tree ircover.Tree
		Want []string
	}{
		"a single leaf":     {Tree: leaf(), Want: []string{"leaf"}},
		"a negated leaf":    {Tree: not(leaf()), Want: []string{"not"}},
		"nested or and and": {Tree: or(leaf(), and(leaf(), not(leaf()))), Want: []string{"or.0", "or.1/and.0", "or.1/and.1/not"}},
		"a repeated structure": {
			Tree: and(or(leaf(), leaf()), or(leaf(), leaf())),
			Want: []string{"and.0/or.0", "and.0/or.1", "and.1/or.0", "and.1/or.1"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := ircover.LeafPaths(tc.Tree)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecideSaysWhichLeavesDetermineTheGuardUnderMaskingMCDC(t *testing.T) {
	testCases := map[string]struct {
		Trees     []ircover.Tree
		Values    [][]bool
		Want      bool
		WantDeter [][]bool
	}{
		"a single leaf":                        {Trees: []ircover.Tree{leaf()}, Values: [][]bool{{true}}, Want: true, WantDeter: [][]bool{{true}}},
		"and masks a leaf by a false sibling":  {Trees: []ircover.Tree{and(leaf(), leaf())}, Values: [][]bool{{true, false}}, Want: false, WantDeter: [][]bool{{false, true}}},
		"or masks a leaf by a true sibling":    {Trees: []ircover.Tree{or(leaf(), leaf())}, Values: [][]bool{{true, false}}, Want: true, WantDeter: [][]bool{{true, false}}},
		"or of two true leaves masks both":     {Trees: []ircover.Tree{or(leaf(), leaf())}, Values: [][]bool{{true, true}}, Want: true, WantDeter: [][]bool{{false, false}}},
		"not passes the determination through": {Trees: []ircover.Tree{not(leaf())}, Values: [][]bool{{true}}, Want: false, WantDeter: [][]bool{{true}}},
		"a false conjunct masks the others": {
			Trees:     []ircover.Tree{leaf(), or(leaf(), not(leaf()))},
			Values:    [][]bool{{false}, {true, true}},
			Want:      false,
			WantDeter: [][]bool{{true}, {false, false}},
		},
		"a repeated structure": {
			Trees:     []ircover.Tree{and(or(leaf(), leaf()), or(leaf(), leaf()))},
			Values:    [][]bool{{true, false, false, false}},
			Want:      false,
			WantDeter: [][]bool{{false, false, true, true}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, deter, err := ircover.Decide(tc.Trees, tc.Values)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Want {
				t.Errorf("want %v, got %v", tc.Want, got)
			}
			if diff := cmp.Diff(tc.WantDeter, deter); diff != "" {
				t.Errorf("determines (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDecideRefusesValuesOrTreesThatDoNotFit(t *testing.T) {
	testCases := map[string]struct {
		Trees   []ircover.Tree
		Values  [][]bool
		WantErr string
	}{
		"values for fewer conjuncts":    {Trees: []ircover.Tree{leaf(), leaf()}, Values: [][]bool{{true}}, WantErr: "values for 1 conjuncts, not 2"},
		"too few values for a conjunct": {Trees: []ircover.Tree{or(leaf(), leaf())}, Values: [][]bool{{true}}, WantErr: "conjunct 0 has 2 leaves, but 1 values"},
		"a tree of no kind":             {Trees: []ircover.Tree{{}}, Values: [][]bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
		"a tree of two kinds":           {Trees: []ircover.Tree{{Leaf: true, Or: []ircover.Tree{leaf()}}}, Values: [][]bool{{true}}, WantErr: "a tree is one of or, and, not and leaf"},
		"an empty and":                  {Trees: []ircover.Tree{not(ircover.Tree{And: []ircover.Tree{}})}, Values: [][]bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := ircover.Decide(tc.Trees, tc.Values)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
				t.Errorf("want an error holding %q, got %v", tc.WantErr, err)
			}
		})
	}
}

func TestUniverseListsEachLeafOfAGuardTrueAndFalse(t *testing.T) {
	// Setup
	d := step2test.MustRead(t, forked)
	guards := [][]ircover.Tree{{leaf(), or(leaf(), not(leaf()))}, nil, nil}

	// Execute
	got := ircover.NewWithGuards(d, guards).Universe()

	// Assert
	want := []cover.Key{
		{Criterion: "edge", Item: "A --> B : p (L6)"},
		{Criterion: "edge", Item: "A --> C : p (L7)"},
		{Criterion: "edge", Item: "C --> A : tau (L8)"},
		{Criterion: "start-end", Item: "[*] --> A (L5)"},
		{Criterion: "refusal", Item: "B refuses p"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 0 / leaf : true"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 0 / leaf : false"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 1 / or.0 : true"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 1 / or.0 : false"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 1 / or.1/not : true"},
		{Criterion: "guard", Item: "A --> B : p (L6) / conjunct 1 / or.1/not : false"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("(-want +got):\n%s", diff)
	}
}
