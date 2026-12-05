package ircover_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ircover"
	"github.com/google/go-cmp/cmp"
)

func leaf() glue.Tree               { return glue.Tree{Leaf: &glue.Leaf{}} }
func or(ts ...glue.Tree) glue.Tree  { return glue.Tree{Or: ts} }
func and(ts ...glue.Tree) glue.Tree { return glue.Tree{And: ts} }
func not(t glue.Tree) glue.Tree     { return glue.Tree{Not: &t} }

func TestLeafPathsNamesEachLeafByItsPathFromTheRoot(t *testing.T) {
	testCases := map[string]struct {
		Tree glue.Tree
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
