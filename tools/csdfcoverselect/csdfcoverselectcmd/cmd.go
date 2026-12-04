package csdfcoverselectcmd

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/cover"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

type wireKey struct {
	Criterion string `json:"criterion"`
	Item      string `json:"item"`
}

type wireChoice struct {
	Rank      int       `json:"rank"`
	Candidate string    `json:"candidate"`
	Gain      float64   `json:"gain"`
	New       []wireKey `json:"new"`
}

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		for _, c := range unusedCriteria(opts.Weights, opts.Rows) {
			fmt.Fprintf(inout.Stderr, "warning: -weights names %q, which no row has\n", c)
		}
		chosen, err := cover.Select(opts.Rows, opts.Weights, opts.Budget)
		if err != nil {
			return fmt.Errorf("csdfcoverselectcmd.NewMainFunc: %w", err)
		}
		if err := printChoices(inout, chosen, opts.JSON); err != nil {
			return fmt.Errorf("csdfcoverselectcmd.NewMainFunc: %w", err)
		}
		universe := opts.Universe
		for _, r := range opts.Rows {
			universe = append(universe, cover.Key{Criterion: r.Criterion, Item: r.Item})
		}
		for _, r := range cover.Coverage(universe, chosen) {
			fmt.Fprintf(inout.Stderr, "%s: %d/%d\n", r.Criterion, r.Covered, r.Total)
		}
		return nil
	}
}

func printChoices(inout *cli.ProcInout, chosen []cover.Choice, asJSON bool) error {
	if !asJSON {
		fmt.Fprintln(inout.Stdout, "rank\tcandidate\tgain")
		for i, c := range chosen {
			fmt.Fprintf(inout.Stdout, "%d\t%s\t%g\n", i+1, c.Candidate, c.Gain)
		}
		return nil
	}
	for i, c := range chosen {
		w := wireChoice{Rank: i + 1, Candidate: c.Candidate, Gain: c.Gain, New: []wireKey{}}
		for _, k := range c.New {
			w.New = append(w.New, wireKey(k))
		}
		raw, err := json.Marshal(w)
		if err != nil {
			return err
		}
		fmt.Fprintln(inout.Stdout, string(raw))
	}
	return nil
}

func unusedCriteria(weights cover.Weights, rows []cover.Row) []string {
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.Criterion] = true
	}
	var out []string
	for c := range weights {
		if !seen[c] {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}
