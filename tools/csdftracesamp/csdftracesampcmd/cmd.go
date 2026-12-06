package csdftracesampcmd

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"syscall"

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
		walk, err := walkOf(opts, s, drawSeed, inout.Stderr)
		if err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}
		if err := tracedir.Prepare(opts.Out); err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: -o %w", err)
		}

		w := &sampleWriter{w: tracedir.NewWriter(opts.Out, inout.Stdout), count: opts.Count}
		if opts.Complement {
			alphabet := opts.Alphabet
			if alphabet == nil {
				alphabet = s.Alphabet()
			}
			walk(s.SelectComplement(opts.Distinct, alphabet, w.write))
		} else {
			walk(s.Select(opts.Distinct, w.write))
		}
		if w.err == nil {
			w.err = w.w.Flush()
		}
		if w.err != nil {
			return quietOnClosedPipe(fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", w.err))
		}
		return nil
	}
}

// walkOf is the walk of s opts asks for, taking a visit. For random walks it
// draws a seed by drawSeed when opts gives none and says it on stderr.
func walkOf(opts *Options, s *tracesamp.Sampler, drawSeed func() int64, stderr io.Writer) (func(func(tracesamp.Node) tracesamp.Verdict), error) {
	switch opts.Strategy {
	case StrategyDFS:
		return func(visit func(tracesamp.Node) tracesamp.Verdict) { s.DFS(opts.Depth, visit) }, nil
	case StrategyRandom:
		weight, err := s.WeightByChannel(opts.Weights)
		if err != nil {
			return nil, err
		}
		var seed int64
		if opts.Seed != nil {
			seed = *opts.Seed
		} else {
			seed = drawSeed()
			fmt.Fprintf(stderr, "seed: %d\n", seed)
		}
		rng := rand.New(rand.NewPCG(uint64(seed), 0))
		return func(visit func(tracesamp.Node) tracesamp.Verdict) {
			for range opts.Count {
				if visit(s.Walk(opts.Depth, rng, weight)) == tracesamp.Stop {
					return
				}
			}
		}, nil
	default:
		return func(visit func(tracesamp.Node) tracesamp.Verdict) { s.BFS(opts.Depth, visit) }, nil
	}
}

// sampleWriter writes each sample through w, until count samples (0 for no
// bound) or an error, kept in err.
type sampleWriter struct {
	w     *tracedir.Writer
	count int
	n     int
	err   error
}

func (w *sampleWriter) write(trace []string) bool {
	w.n++
	if err := w.w.Write(tracedir.SeqName(w.n), tracechk.Trace{Events: trace}); err != nil {
		w.err = err
		return false
	}
	return w.count == 0 || w.n < w.count
}

// quietOnClosedPipe is nil when err is a write to a closed pipe, as when the
// reader of the output, such as head, has read all it wants; else err.
func quietOnClosedPipe(err error) error {
	if errors.Is(err, syscall.EPIPE) {
		return nil
	}
	return err
}
