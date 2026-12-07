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

func TestDecideSaysWhichLeavesDetermineTheGuardUnderMaskingMCDC(t *testing.T) {
	testCases := map[string]struct {
		Trees     []guardtree.Tree
		Values    [][]bool
		Want      bool
		WantDeter [][]bool
	}{
		"a single leaf":                        {Trees: []guardtree.Tree{guardtree.Leaf()}, Values: [][]bool{{true}}, Want: true, WantDeter: [][]bool{{true}}},
		"and masks a leaf by a false sibling":  {Trees: []guardtree.Tree{guardtree.And(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]bool{{true, false}}, Want: false, WantDeter: [][]bool{{false, true}}},
		"or masks a leaf by a true sibling":    {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]bool{{true, false}}, Want: true, WantDeter: [][]bool{{true, false}}},
		"or of two true leaves masks both":     {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]bool{{true, true}}, Want: true, WantDeter: [][]bool{{false, false}}},
		"not passes the determination through": {Trees: []guardtree.Tree{guardtree.Not(guardtree.Leaf())}, Values: [][]bool{{true}}, Want: false, WantDeter: [][]bool{{true}}},
		"a false conjunct masks the others": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Or(guardtree.Leaf(), guardtree.Not(guardtree.Leaf()))},
			Values:    [][]bool{{false}, {true, true}},
			Want:      false,
			WantDeter: [][]bool{{true}, {false, false}},
		},
		"a repeated structure": {
			Trees:     []guardtree.Tree{guardtree.And(guardtree.Or(guardtree.Leaf(), guardtree.Leaf()), guardtree.Or(guardtree.Leaf(), guardtree.Leaf()))},
			Values:    [][]bool{{true, false, false, false}},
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
		Values  [][]bool
		WantErr string
	}{
		"values for fewer conjuncts":    {Trees: []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}, Values: [][]bool{{true}}, WantErr: "values for 1 conjuncts, not 2"},
		"too few values for a conjunct": {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Values: [][]bool{{true}}, WantErr: "conjunct 0 has 2 leaves, but 1 values"},
		"a tree of no kind":             {Trees: []guardtree.Tree{{}}, Values: [][]bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
		"a tree of two kinds":           {Trees: []guardtree.Tree{{Leaf: true, Or: []guardtree.Tree{guardtree.Leaf()}}}, Values: [][]bool{{true}}, WantErr: "a tree is one of or, and, not and leaf"},
		"an empty and":                  {Trees: []guardtree.Tree{guardtree.Not(guardtree.Tree{And: []guardtree.Tree{}})}, Values: [][]bool{{}}, WantErr: "a tree is one of or, and, not and leaf"},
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
