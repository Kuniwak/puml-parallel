package explore

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/google/go-cmp/cmp"
)

func TestProductGivesEveryChoiceTheFirstLevelOutermost(t *testing.T) {
	testCases := map[string]struct {
		Levels [][]*value.Value
		Want   []string
	}{
		"two levels":      {Levels: [][]*value.Value{{value.Int(0), value.Int(1)}, {value.Int(2), value.Int(3)}}, Want: []string{"0 2", "0 3", "1 2", "1 3"}},
		"no level":        {Levels: nil, Want: []string{""}},
		"a level of none": {Levels: [][]*value.Value{{value.Int(0)}, {}}, Want: nil},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			var got []string
			for choice := range product(tc.Levels) {
				parts := make([]string, len(choice))
				for i, v := range choice {
					parts[i] = v.String()
				}
				got = append(got, strings.Join(parts, " "))
			}

			// Assert
			if d := cmp.Diff(tc.Want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

// fullProduct is the checks asked of every complete tuple of levels in
// turn, each up to the first false, duplicates removed, and the tuples all
// hold of.
func fullProduct(levels [][]*value.Value, checks []func([]*value.Value) bool) (out, asked []string) {
	for t := range product(levels) {
		ok := true
		for d, c := range checks {
			if c == nil {
				continue
			}
			key := fmt.Sprint(d, t[:d])
			if !slices.Contains(asked, key) {
				asked = append(asked, key)
			}
			if !c(t[:d]) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, fmt.Sprint(t))
		}
	}
	return out, asked
}

func TestPrunedProductAsksTheChecksTheFullProductWouldWithoutDuplicates(t *testing.T) {
	i, s := value.Int, value.String
	tests := map[string]struct {
		levels [][]*value.Value
		checks []func([]*value.Value) bool
	}{
		"no checks":                         {[][]*value.Value{{i(1), i(2)}, {s("a"), s("b")}}, []func([]*value.Value) bool{nil, nil, nil}},
		"a check of the empty prefix":       {[][]*value.Value{{i(1), i(2)}, {s("a")}}, []func([]*value.Value) bool{func([]*value.Value) bool { return true }, nil, nil}},
		"a false check of the empty prefix": {[][]*value.Value{{i(1), i(2)}, {s("a")}}, []func([]*value.Value) bool{func([]*value.Value) bool { return false }, nil, nil}},
		"mixed prefixes": {[][]*value.Value{{i(1), i(2), i(3)}, {s("a"), s("b")}, {i(0), i(1)}}, []func([]*value.Value) bool{
			nil,
			func(p []*value.Value) bool { return !value.Equal(p[0], i(2)) },
			func(p []*value.Value) bool { return value.Equal(p[1], s("b")) || value.Equal(p[0], i(3)) },
			func(p []*value.Value) bool { return value.Equal(p[2], i(1)) },
		}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var asked []string
			levels := make([]levelFn, len(tc.levels))
			for d, vs := range tc.levels {
				levels[d] = func([]*value.Value) ([]*value.Value, error) { return vs, nil }
			}
			steps := make([]stepFn, len(tc.checks))
			for d, c := range tc.checks {
				if c != nil {
					steps[d] = func(prefix []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
						asked = append(asked, fmt.Sprint(d, prefix))
						if c(prefix) {
							return bound, "", nil
						}
						return nil, "atom", nil
					}
				}
			}

			// Execute
			var out []string
			err := prunedProduct(levels, steps, func([]*value.Value, string) {}, func(_, _ []*value.Value) {}, func(prefix []*value.Value, _ map[string]*value.Value) (bool, error) {
				out = append(out, fmt.Sprint(prefix))
				return true, nil
			})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			wantOut, wantAsked := fullProduct(tc.levels, tc.checks)
			if d := cmp.Diff([][]string{wantOut, wantAsked}, [][]string{out, asked}); d != "" {
				t.Errorf("(-full +pruned):\n%s", d)
			}
		})
	}
}

func TestPrunedProductGivesEachStepWhatTheStepsBeforeItBound(t *testing.T) {
	bit := []*value.Value{value.Int(0), value.Int(1)}
	one := value.Int(1)
	testCases := map[string]struct {
		First    stepFn // the step of the prefixes of length 1
		WantSeen []string
		WantGot  []string
	}{
		"a step that binds nothing": {
			First: func(_ []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
				return bound, "", nil
			},
			WantSeen: []string{"[0 0] map[]", "[0 1] map[]", "[1 0] map[]", "[1 1] map[]"},
			WantGot:  []string{"[0 0] map[]", "[0 1] map[y:1]", "[1 0] map[]", "[1 1] map[y:1]"},
		},
		"a step that rejects 0": {
			First: func(prefix []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
				if !value.Equal(prefix[0], one) {
					return nil, "atom", nil
				}
				return bound, "", nil
			},
			WantSeen: []string{"[1 0] map[]", "[1 1] map[]"},
			WantGot:  []string{"[1 0] map[]", "[1 1] map[y:1]"},
		},
		"a step that binds x": {
			First: func(prefix []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
				bound["x"] = prefix[0]
				return bound, "", nil
			},
			WantSeen: []string{"[0 0] map[x:0]", "[0 1] map[x:0]", "[1 0] map[x:1]", "[1 1] map[x:1]"},
			WantGot:  []string{"[0 0] map[x:0]", "[0 1] map[x:0 y:1]", "[1 0] map[x:1]", "[1 1] map[x:1 y:1]"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: the step of the whole tuple binds y when the second
			// value is 1, and sees what the first step bound.
			var seen []string
			second := func(prefix []*value.Value, bound map[string]*value.Value) (map[string]*value.Value, string, error) {
				seen = append(seen, fmt.Sprint(prefix, " ", bound))
				if value.Equal(prefix[1], one) {
					bound["y"] = one
				}
				return bound, "", nil
			}
			levels := []levelFn{
				func([]*value.Value) ([]*value.Value, error) { return bit, nil },
				func([]*value.Value) ([]*value.Value, error) { return bit, nil },
			}

			// Execute
			var got []string
			err := prunedProduct(levels, []stepFn{nil, tc.First, second}, func([]*value.Value, string) {}, func(_, _ []*value.Value) {}, func(prefix []*value.Value, bound map[string]*value.Value) (bool, error) {
				got = append(got, fmt.Sprint(prefix, " ", bound))
				return true, nil
			})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if d := cmp.Diff(tc.WantSeen, seen); d != "" {
				t.Errorf("seen by the second step (-want +got):\n%s", d)
			}
			if d := cmp.Diff(tc.WantGot, got); d != "" {
				t.Errorf("yielded (-want +got):\n%s", d)
			}
		})
	}
}

func TestEntryLevelsGiveTheValuesTheEntriesAgreeingWithThePrefixGive(t *testing.T) {
	i, s := value.Int, value.String
	values := map[int][]*value.Value{1: {i(1), i(2), i(3)}, 2: {s("a"), s("b")}}
	e := func(a, b *value.Value) map[int]*value.Value { return map[int]*value.Value{1: a, 2: b} }
	tests := map[string]struct {
		entries []map[int]*value.Value
		depth   int
		prefix  []*value.Value
		want    []*value.Value
	}{
		"the first level":                   {[]map[int]*value.Value{e(i(3), s("a")), e(i(1), s("b"))}, 1, []*value.Value{i(0)}, []*value.Value{i(1), i(3)}},
		"a later level after the prefix":    {[]map[int]*value.Value{e(i(3), s("a")), e(i(3), s("b")), e(i(1), s("a"))}, 2, []*value.Value{i(0), i(3)}, []*value.Value{s("a"), s("b")}},
		"an entry outside the values":       {[]map[int]*value.Value{e(i(9), s("a")), e(i(2), s("c")), e(i(2), s("b"))}, 1, []*value.Value{i(0)}, []*value.Value{i(2)}},
		"a value of another kind":           {[]map[int]*value.Value{e(value.Bool(true), s("a"))}, 1, []*value.Value{i(0)}, []*value.Value{i(1)}},
		"no entry":                          {nil, 1, []*value.Value{i(0)}, []*value.Value{i(1)}},
		"no entry agreeing with the prefix": {[]map[int]*value.Value{e(i(3), s("a"))}, 2, []*value.Value{i(0), i(1)}, []*value.Value{s("a")}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := entryLevels(values, tc.entries)[tc.depth](tc.prefix)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(got, tc.want, value.Equal) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
