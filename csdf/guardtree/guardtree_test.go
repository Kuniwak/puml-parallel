package guardtree_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/guardtree"
	"github.com/google/go-cmp/cmp"
)

func TestLeafPathsNamesEachLeafByItsPathFromTheRoot(t *testing.T) {
	testCases := map[string]struct {
		Tree guardtree.Tree
		Want []string
	}{
		"a single leaf":     {Tree: guardtree.Leaf(), Want: []string{"leaf"}},
		"a negated leaf":    {Tree: guardtree.Not(guardtree.Leaf()), Want: []string{"not"}},
		"nested or and and": {Tree: guardtree.Or(guardtree.Leaf(), guardtree.And(guardtree.Leaf(), guardtree.Not(guardtree.Leaf()))), Want: []string{"or.0", "or.1/and.0", "or.1/and.1/not"}},
		"a repeated structure": {
			Tree: guardtree.And(guardtree.Or(guardtree.Leaf(), guardtree.Leaf()), guardtree.Or(guardtree.Leaf(), guardtree.Leaf())),
			Want: []string{"and.0/or.0", "and.0/or.1", "and.1/or.0", "and.1/or.1"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := guardtree.LeafPaths(tc.Tree)

			// Assert
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("(-want +got):\n%s", diff)
			}
		})
	}
}

var (
	yes, no = new(bool), new(bool)
	null    *bool
)

func init() { *yes = true }

func TestDecideSaysWhichLeavesDetermineTheGuardUnderMaskingMCDC(t *testing.T) {
	testCases := map[string]struct {
		Trees     []guardtree.Tree
		Values    [][]*bool
		Want      bool
		WantDeter [][]bool
	}{
		"a single leaf":                        {Trees: []guardtree.Tree{guardtree.Leaf()}, Values: [][]*bool{{yes}}, Want: true, WantDeter: [][]bool{{true}}},
		"and masks a leaf by a false sibling":  {Trees: []guardtree.Tree{guardtree.And(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]*bool{{yes, no}}, Want: false, WantDeter: [][]bool{{false, true}}},
		"or masks a leaf by a true sibling":    {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]*bool{{yes, no}}, Want: true, WantDeter: [][]bool{{true, false}}},
		"or of two true leaves masks both":     {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]*bool{{yes, yes}}, Want: true, WantDeter: [][]bool{{false, false}}},
		"not passes the determination through": {Trees: []guardtree.Tree{guardtree.Not(guardtree.Leaf())}, Values: [][]*bool{{yes}}, Want: false, WantDeter: [][]bool{{true}}},
		"a false conjunct masks the others": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Or(guardtree.Leaf(), guardtree.Not(guardtree.Leaf()))},
			Values:    [][]*bool{{no}, {yes, yes}},
			Want:      false,
			WantDeter: [][]bool{{true}, {false, false}},
		},
		"a null leaf after a true one of or determines nothing, nor masks it": {
			Trees:     []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())},
			Values:    [][]*bool{{yes, null}},
			Want:      true,
			WantDeter: [][]bool{{true, false}},
		},
		"a null conjunct after a false one determines nothing": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Not(guardtree.Leaf())},
			Values:    [][]*bool{{no}, {null}},
			Want:      false,
			WantDeter: [][]bool{{true}, {false}},
		},
		"a repeated structure": {
			Trees:     []guardtree.Tree{guardtree.And(guardtree.Or(guardtree.Leaf(), guardtree.Leaf()), guardtree.Or(guardtree.Leaf(), guardtree.Leaf()))},
			Values:    [][]*bool{{yes, no, no, no}},
			Want:      false,
			WantDeter: [][]bool{{false, false, true, true}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, deter, err := guardtree.Decide(tc.Trees, tc.Values)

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
		Trees   []guardtree.Tree
		Values  [][]*bool
		WantErr string
	}{
		"values for fewer conjuncts":             {Trees: []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}, Values: [][]*bool{{yes}}, WantErr: "values for 1 conjuncts, not 2"},
		"too few values for a conjunct":          {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]*bool{{yes}}, WantErr: "conjunct 0 has 2 leaves, but 1 values"},
		"a tree of no kind":                      {Trees: []guardtree.Tree{{}}, Values: [][]*bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
		"a tree of two kinds":                    {Trees: []guardtree.Tree{{Leaf: true, Or: []guardtree.Tree{guardtree.Leaf()}}}, Values: [][]*bool{{yes}}, WantErr: "a tree is one of or, and, not and leaf"},
		"a null leaf no operand decides without": {Trees: []guardtree.Tree{guardtree.And(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]*bool{{yes, null}}, WantErr: "leaves not evaluated leave the guard of no value"},
		"an empty and":                           {Trees: []guardtree.Tree{guardtree.Not(guardtree.Tree{And: []guardtree.Tree{}})}, Values: [][]*bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := guardtree.Decide(tc.Trees, tc.Values)

			// Assert
			if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
				t.Errorf("want an error holding %q, got %v", tc.WantErr, err)
			}
		})
	}
}

func TestItemsAreEachLeafOfEachConjunctTrueThenFalse(t *testing.T) {
	// Execute
	got := guardtree.Items([]guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf()), guardtree.Leaf()})

	// Verify
	want := []guardtree.Item{
		{Conjunct: 0, Leaf: "or.0", Value: true}, {Conjunct: 0, Leaf: "or.0", Value: false},
		{Conjunct: 0, Leaf: "or.1", Value: true}, {Conjunct: 0, Leaf: "or.1", Value: false},
		{Conjunct: 1, Leaf: "leaf", Value: true}, {Conjunct: 1, Leaf: "leaf", Value: false},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Items (-want +got):\n%s", diff)
	}
}

func TestDeterminedTakesANilConjunctAsNotEvaluated(t *testing.T) {
	// Execute
	got, err := guardtree.Determined([]guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}, [][]*bool{{new(false)}, nil})

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]guardtree.Item{{Conjunct: 0, Leaf: "leaf", Value: false}}, got); diff != "" {
		t.Errorf("Determined (-want +got):\n%s", diff)
	}
}

func TestDeterminedRefusesValuesNotOnePerConjunctOrNotOnePerLeaf(t *testing.T) {
	trees := []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}
	for name, values := range map[string][][]*bool{
		"a conjunct missing":  {{new(false)}},
		"a conjunct too many": {{new(false)}, nil, nil},
		"a leaf too many":     {{new(false), nil}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := guardtree.Determined(trees, values); err == nil {
				t.Error("err = nil, want an error")
			}
		})
	}
}

func TestAFailedConjunctAfterTrueOnesMakesTheGuardFalseItsLeavesAndTheirsDeterminingNothing(t *testing.T) {
	// Setup
	trees := []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf(), guardtree.Leaf()}
	values := [][]*bool{{new(true)}, guardtree.Failed(), nil}

	// Execute
	held, deter, err := guardtree.Decide(trees, [][]*bool{{new(true)}, guardtree.Failed(), {nil}})
	items, err2 := guardtree.Determined(trees, values)

	// Verify
	if err != nil || err2 != nil {
		t.Fatal(err, err2)
	}
	if held {
		t.Error("held = true, want false")
	}
	if diff := cmp.Diff([][]bool{{false}, {false}, {false}}, deter); diff != "" {
		t.Errorf("Decide (-want +got):\n%s", diff)
	}
	if len(items) != 0 {
		t.Errorf("Determined = %v, want none", items)
	}
}
