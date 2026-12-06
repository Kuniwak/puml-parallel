package csdftracesampcmd

import (
	"fmt"
	"io"
	"math/rand/v2"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracesamp"
	"github.com/Kuniwak/puml-parallel/v14/tools"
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

		d, err := tools.ReadBytesLifted(opts.Glue, inout, opts.Diagram)
		if err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}
		s := tracesamp.New(d)
		walk, err := s.WalkOf(opts.Strategy, opts.Depth, opts.Count, seedOf(opts, drawSeed, inout.Stderr), opts.Weights)
		if err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}
		if err := tracedir.Prepare(opts.Out); err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: -o %w", err)
		}

		w := &sampleWriter{w: tracedir.NewWriter(opts.Out, inout.Stdout)}
		emit := tracesamp.Bounded(opts.Count, w.write)
		if opts.Complement {
			walk(s.SelectComplement(opts.Distinct, opts.Alphabet.Of(d), emit))
		} else {
			walk(s.Select(opts.Distinct, emit))
		}
		if w.err == nil {
			w.err = w.w.Flush()
		}
		if w.err != nil {
			return tools.QuietOnClosedPipe(fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", w.err))
		}
		return nil
	}
}

// seedOf is the seed of the random walks opts asks for: -seed, else, for
// -strategy random, one drawn by drawSeed and said on stderr, else 0, which
// no walk draws from.
func seedOf(opts *Options, drawSeed func() int64, stderr io.Writer) int64 {
	if opts.Seed != nil {
		return *opts.Seed
	}
	if opts.Strategy != tracesamp.StrategyRandom {
		return 0
	}
	seed := drawSeed()
	fmt.Fprintf(stderr, "seed: %d\n", seed)
	return seed
}

// sampleWriter writes each sample through w, numbered in order, until an
// error, kept in err.
type sampleWriter struct {
	w   *tracedir.Writer
	n   int
	err error
}

func (w *sampleWriter) write(trace []string) bool {
	w.n++
	if err := w.w.Write(tracedir.SeqName(w.n), tracechk.Trace{Events: trace}); err != nil {
		w.err = err
		return false
	}
	return true
}
