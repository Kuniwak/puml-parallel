package guardtree_test

import (
	"encoding/json"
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
		Conjuncts []guardtree.Conjunct
		Want      bool
		WantDeter [][]bool
	}{
		"a single leaf":                        {Trees: []guardtree.Tree{guardtree.Leaf()}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes)}, Want: true, WantDeter: [][]bool{{true}}},
		"and masks a leaf by a false sibling":  {Trees: []guardtree.Tree{guardtree.And(guardtree.Leaf(), guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, no)}, Want: false, WantDeter: [][]bool{{false, true}}},
		"or masks a leaf by a true sibling":    {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, no)}, Want: true, WantDeter: [][]bool{{true, false}}},
		"or of two true leaves masks both":     {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, yes)}, Want: true, WantDeter: [][]bool{{false, false}}},
		"not passes the determination through": {Trees: []guardtree.Tree{guardtree.Not(guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes)}, Want: false, WantDeter: [][]bool{{true}}},
		"a false conjunct masks the others": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Or(guardtree.Leaf(), guardtree.Not(guardtree.Leaf()))},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(no), guardtree.EvaluatedOf(yes, yes)},
			Want:      false,
			WantDeter: [][]bool{{true}, {false, false}},
		},
		"a null leaf after a true one of or determines nothing, nor masks it": {
			Trees:     []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, null)},
			Want:      true,
			WantDeter: [][]bool{{true, false}},
		},
		"a null conjunct after a false one determines nothing": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Not(guardtree.Leaf())},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(no), guardtree.EvaluatedOf(null)},
			Want:      false,
			WantDeter: [][]bool{{true}, {false}},
		},
		"a conjunct not evaluated after a false one determines nothing": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(no), {Status: guardtree.NotEvaluated}},
			Want:      false,
			WantDeter: [][]bool{{true}, {false}},
		},
		"a failed conjunct after a true one is false, no leaf determining it": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf(), guardtree.Leaf()},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes), {Status: guardtree.Failed}, {Status: guardtree.NotEvaluated}},
			Want:      false,
			WantDeter: [][]bool{{false}, {false}, {false}},
		},
		"a repeated structure": {
			Trees:     []guardtree.Tree{guardtree.And(guardtree.Or(guardtree.Leaf(), guardtree.Leaf()), guardtree.Or(guardtree.Leaf(), guardtree.Leaf()))},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, no, no, no)},
			Want:      false,
			WantDeter: [][]bool{{false, false, true, true}},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, deter, err := guardtree.Decide(tc.Trees, tc.Conjuncts)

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
		Trees     []guardtree.Tree
		Conjuncts []guardtree.Conjunct
		WantErr   string
	}{
		"values for fewer conjuncts":             {Trees: []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes)}, WantErr: "1 conjuncts evaluated, but the guard has 2"},
		"too few values for a conjunct":          {Trees: []guardtree.Tree{guardtree.Or(guardtree.Leaf(), guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes)}, WantErr: "conjunct 0 has 2 leaves, but 1 values"},
		"a tree of no kind":                      {Trees: []guardtree.Tree{{}}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf()}, WantErr: "a tree is one of or, and, not and leaf"},
		"a tree of two kinds":                    {Trees: []guardtree.Tree{{Leaf: true, Or: []guardtree.Tree{guardtree.Leaf()}}}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes)}, WantErr: "a tree is one of or, and, not and leaf"},
		"a null leaf no operand decides without": {Trees: []guardtree.Tree{guardtree.And(guardtree.Leaf(), guardtree.Leaf())}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes, null)}, WantErr: "leaves not evaluated leave the guard of no value"},
		"a conjunct of no status":                {Trees: []guardtree.Tree{guardtree.Leaf()}, Conjuncts: []guardtree.Conjunct{{Status: 9}}, WantErr: "of no status 9"},
		"a conjunct of the zero status":          {Trees: []guardtree.Tree{guardtree.Leaf()}, Conjuncts: []guardtree.Conjunct{{}}, WantErr: "of no status 0"},
		"an empty and":                           {Trees: []guardtree.Tree{guardtree.Not(guardtree.Tree{And: []guardtree.Tree{}})}, Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf()}, WantErr: "a tree is one of or, and, not and leaf"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, _, err := guardtree.Decide(tc.Trees, tc.Conjuncts)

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

func TestDeterminedAreTheItemsTheLeavesDeterminingTheGuardCover(t *testing.T) {
	testCases := map[string]struct {
		Trees     []guardtree.Tree
		Conjuncts []guardtree.Conjunct
		Want      []guardtree.Item
	}{
		"a conjunct not evaluated after a false one": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf()},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(no), {Status: guardtree.NotEvaluated}},
			Want:      []guardtree.Item{{Conjunct: 0, Leaf: "leaf", Value: false}},
		},
		"a failed conjunct after a true one": {
			Trees:     []guardtree.Tree{guardtree.Leaf(), guardtree.Leaf(), guardtree.Leaf()},
			Conjuncts: []guardtree.Conjunct{guardtree.EvaluatedOf(yes), {Status: guardtree.Failed}, {Status: guardtree.NotEvaluated}},
			Want:      nil,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := guardtree.Determined(tc.Trees, tc.Conjuncts)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("Determined (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAConjunctIsWrittenAsJSONOfItsStatusAsTextAndReadBack(t *testing.T) {
	testCases := map[string]struct {
		Conjunct guardtree.Conjunct
		Want     string
	}{
		"not evaluated": {Conjunct: guardtree.Conjunct{Status: guardtree.NotEvaluated}, Want: `{"status":"not-evaluated","leaves":null}`},
		"failed":        {Conjunct: guardtree.Conjunct{Status: guardtree.Failed}, Want: `{"status":"failed","leaves":null}`},
		"evaluated":     {Conjunct: guardtree.EvaluatedOf(yes, null), Want: `{"status":"evaluated","leaves":[true,null]}`},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := json.Marshal(tc.Conjunct)
			var back guardtree.Conjunct
			err2 := json.Unmarshal(got, &back)

			// Assert
			if err != nil || err2 != nil {
				t.Fatal(err, err2)
			}
			if string(got) != tc.Want {
				t.Errorf("want %s, got %s", tc.Want, got)
			}
			if diff := cmp.Diff(tc.Conjunct, back); diff != "" {
				t.Errorf("read back (-want +got):\n%s", diff)
			}
		})
	}
}

func TestAConjunctStatusOfNoNameIsRefused(t *testing.T) {
	for _, text := range []string{"", "Evaluated", "unknown"} {
		t.Run(text, func(t *testing.T) {
			// Execute
			var s guardtree.ConjunctStatus
			err := s.UnmarshalText([]byte(text))

			// Assert
			if err == nil {
				t.Errorf("want an error, got %v", s)
			}
		})
	}
}
