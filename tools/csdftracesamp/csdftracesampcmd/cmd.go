package csdftracesampcmd

import (
	"fmt"
	"io"
	"math/rand/v2"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

// DrawSeed draws the seed of the random walks when -seed is absent.
func DrawSeed() int64 { return rand.Int64() }

// NewMainFunc is the main function of csdftracesamp, drawing a seed by
// drawSeed when random walks are asked for without -seed.
func NewMainFunc(drawSeed func() int64) cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		d, err := toolglue.ReadBytesLifted(opts.Glue, inout, opts.Diagram)
		if err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}
		s := tracesamp.New(d)
		var random tracesamp.RandomParams
		if opts.Strategy == tracesamp.StrategyRandom {
			random = tracesamp.RandomParams{Count: opts.Count, Seed: seedOf(opts, drawSeed, inout.Stderr), Weights: opts.Weights}
		}
		walk, err := s.WalkOf(opts.Strategy, opts.Depth, random)
		if err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}
		if err := tracedir.Prepare(opts.Out); err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: -o %w", err)
		}

		w := tracedir.NewWriter(opts.Out, inout.Stdout)
		sw := tracedir.NewSeqEmitter(w)
		emit := tracesamp.Bounded(opts.Count, sw.Emit)
		if opts.Complement {
			walk(s.SelectComplement(opts.Distinct, opts.Alphabet.Of(d), emit))
		} else {
			walk(s.Select(opts.Distinct, emit))
		}
		err = sw.Err()
		if err == nil {
			err = w.Flush()
		}
		if err != nil {
			return tools.QuietOnClosedPipe(fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err))
		}
		return nil
	}
}

// seedOf is the seed of the random walks opts asks for: -seed, else one
// drawn by drawSeed and said on stderr.
func seedOf(opts *Options, drawSeed func() int64, stderr io.Writer) int64 {
	if opts.Seed != nil {
		return *opts.Seed
	}
	seed := drawSeed()
	fmt.Fprintf(stderr, "seed: %d\n", seed)
	return seed
}
