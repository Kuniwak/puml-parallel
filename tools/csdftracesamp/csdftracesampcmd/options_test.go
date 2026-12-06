package csdftracesampcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/google/go-cmp/cmp"
)

func entries(t *testing.T, texts ...string) []tracesamp.Entry {
	t.Helper()
	es := make([]tracesamp.Entry, 0, len(texts))
	for _, text := range texts {
		e, err := tracesamp.ParseEntry(text)
		if err != nil {
			t.Fatal(err)
		}
		es = append(es, e)
	}
	return es
}

func TestNewParseOptionsFuncOK(t *testing.T) {
	type testCase struct {
		Stdin    string
		Args     []string
		Expected func(defaults Options) *Options
	}

	puml := filepath.Join("testdata", "a.puml")
	diagram, err := os.ReadFile(puml)
	if err != nil {
		t.Fatal(err)
	}
	seed := int64(7)

	testCases := map[string]testCase{
		"-h (representative value)": {
			Args:     []string{"-h"},
			Expected: func(Options) *Options { return &Options{Common: tools.CommonOptionsHelp} },
		},
		"-v (representative value)": {
			Args:     []string{"-v"},
			Expected: func(Options) *Options { return &Options{Common: tools.CommonOptionsVersion} },
		},
		"the defaults": {
			Args:     []string{"-o", "out", puml},
			Expected: func(d Options) *Options { return &d },
		},
		"the diagram from standard input": {
			Stdin:    string(diagram),
			Args:     []string{"-o", "out"},
			Expected: func(d Options) *Options { return &d },
		},
		"-match prefix": {
			Args: []string{"-o", "out", "-match", "prefix", puml},
			Expected: func(d Options) *Options {
				d.Match = tracechk.MatchNamePrefix
				return &d
			},
		},
		"dfs, a depth, a count and state sets": {
			Args: []string{"-o", "out", "-strategy", "dfs", "-depth", "3", "-count", "5", "-distinct", "stateset", puml},
			Expected: func(d Options) *Options {
				d.Strategy, d.Depth, d.Count, d.Distinct = tracesamp.StrategyDFS, 3, 5, tracesamp.ByStateSet
				return &d
			},
		},
		"random takes 100 walks by default": {
			Args: []string{"-o", "out", "-strategy", "random", puml},
			Expected: func(d Options) *Options {
				d.Strategy, d.Count = tracesamp.StrategyRandom, 100
				return &d
			},
		},
		"random with a seed and weights": {
			Args: []string{"-o", "out", "-strategy", "random", "-seed", "7", "-weight-tsv", filepath.Join("testdata", "weights.tsv"), puml},
			Expected: func(d Options) *Options {
				d.Strategy, d.Count, d.Seed, d.Weights = tracesamp.StrategyRandom, 100, &seed, map[string]float64{"insert": 2}
				return &d
			},
		},
		"the complement against the diagram's events": {
			Args: []string{"-o", "out", "-complement", puml},
			Expected: func(d Options) *Options {
				d.Complement = true
				return &d
			},
		},
		"the complement against the union of -alphabet and -alphabet-tsv": {
			Stdin: "event\nreset\ninsert?x\n",
			Args:  []string{"-o", "out", "-complement", "-alphabet", "insert;stop", "-alphabet-tsv", "-", puml},
			Expected: func(d Options) *Options {
				d.Complement, d.Alphabet = true, tracesamp.Given(entries(t, "insert", "stop", "reset", "insert?x"))
				return &d
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))
			defaults := Options{
				Common: tools.NewCommonOptionsDefault(), Diagram: diagram, Out: "out",
				Strategy: tracesamp.StrategyBFS, Depth: 10, Distinct: tracesamp.ByTrace, Match: tracechk.MatchNameExact,
			}

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New())
			if err != nil {
				t.Log(spy.Stderr.String())
				t.Fatalf("want nil, got %#v", err)
			}

			// Assert
			if diff := cmp.Diff(testCase.Expected(defaults), opts, cmp.AllowUnexported(tracesamp.Entry{})); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestNewParseOptionsFuncNG(t *testing.T) {
	type testCase struct {
		Stdin string
		Args  []string
	}

	puml := filepath.Join("testdata", "a.puml")
	weights := filepath.Join("testdata", "weights.tsv")
	testCases := map[string]testCase{
		"no -o":                         {Args: []string{puml}},
		"two diagrams":                  {Args: []string{"-o", "out", puml, puml}},
		"an unknown strategy":           {Args: []string{"-o", "out", "-strategy", "bogus", puml}},
		"an unknown match rule":         {Args: []string{"-o", "out", "-match", "bogus", puml}},
		"an unknown distinct":           {Args: []string{"-o", "out", "-distinct", "bogus", puml}},
		"a negative depth":              {Args: []string{"-o", "out", "-depth", "-1", puml}},
		"a negative count":              {Args: []string{"-o", "out", "-count", "-1", puml}},
		"random with a count of 0":      {Args: []string{"-o", "out", "-strategy", "random", "-count", "0", puml}},
		"-seed without random":          {Args: []string{"-o", "out", "-seed", "1", puml}},
		"-weight-tsv without random":    {Args: []string{"-o", "out", "-weight-tsv", weights, puml}},
		"a malformed weight":            {Args: []string{"-o", "out", "-strategy", "random", "-weight-tsv", puml, puml}},
		"-alphabet without -complement": {Args: []string{"-o", "out", "-alphabet", "a", puml}},
		"-alphabet-tsv without -complement": {
			Args: []string{"-o", "out", "-alphabet-tsv", filepath.Join("testdata", "alphabet.tsv"), puml},
		},
		"an alphabet entry that is no event": {Args: []string{"-o", "out", "-complement", "-alphabet", "a?", puml}},
		"an -alphabet of no element":         {Args: []string{"-o", "out", "-complement", "-alphabet", "", puml}},
		"an -alphabet-tsv of no element": {
			Stdin: "event\n",
			Args:  []string{"-o", "out", "-complement", "-alphabet-tsv", "-", puml},
		},
		"an alphabet TSV of another header": {
			Stdin: "path\na\n",
			Args:  []string{"-o", "out", "-complement", "-alphabet-tsv", "-", puml},
		},
		"the diagram and -alphabet-tsv both from standard input": {
			Stdin: "event\na\n",
			Args:  []string{"-o", "out", "-complement", "-alphabet-tsv", "-", "-"},
		},
		"the diagram from standard input by default and -alphabet-tsv too": {
			Stdin: "event\na\n",
			Args:  []string{"-o", "out", "-complement", "-alphabet-tsv", "-"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			parseOptions := NewParseOptionsFunc()
			spy := cli.SpyProcInout()
			spy.Stdin = cli.StubStdin(strings.NewReader(testCase.Stdin))

			// Execute
			opts, err := parseOptions(testCase.Args, spy.New())

			// Assert
			if err == nil {
				t.Errorf("want an error, got %#v", opts)
			}
		})
	}
}
