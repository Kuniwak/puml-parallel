package csdftracesampcmd

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"syscall"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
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
		if err := prepareDir(opts.Out); err != nil {
			return fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err)
		}

		w := &sampleWriter{dir: opts.Out, stdout: inout.Stdout, count: opts.Count}
		if _, err := fmt.Fprintln(inout.Stdout, tracechk.TraceListHeader); err != nil {
			return quietOnClosedPipe(fmt.Errorf("csdftracesampcmd.NewMainFunc: %w", err))
		}
		if opts.Complement {
			alphabet := opts.Alphabet
			if alphabet == nil {
				alphabet = s.Alphabet()
			}
			walk(s.SelectComplement(opts.Distinct, alphabet, w.write))
		} else {
			walk(s.Select(opts.Distinct, w.write))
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

// prepareDir makes dir if missing and refuses it unless it is empty, so that
// the files listed are all and only the samples.
func prepareDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("-o: %w", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("-o: %w", err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("-o %s: the directory is not empty", dir)
	}
	return nil
}

// sampleWriter writes each sample into dir as a trace TSV and lists its path
// on stdout, until count samples (0 for no bound) or an error, kept in err.
type sampleWriter struct {
	dir    string
	stdout io.Writer
	count  int
	n      int
	err    error
}

func (w *sampleWriter) write(trace []string) bool {
	w.n++
	path := filepath.Join(w.dir, fmt.Sprintf("t%06d.tsv", w.n))
	if err := os.WriteFile(path, traceTSV(trace), 0o644); err != nil {
		w.err = err
		return false
	}
	if _, err := fmt.Fprintln(w.stdout, path); err != nil {
		w.err = err
		return false
	}
	return w.count == 0 || w.n < w.count
}

// traceTSV is trace as a trace TSV: the header "event" and an event a row.
func traceTSV(trace []string) []byte {
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	cw.Comma = '\t'
	_ = cw.Write([]string{tracechk.TSVHeader})
	for _, e := range trace {
		_ = cw.Write([]string{e})
	}
	cw.Flush()
	return buf.Bytes()
}

// quietOnClosedPipe is nil when err is a write to a closed pipe, as when the
// reader of the output, such as head, has read all it wants; else err.
func quietOnClosedPipe(err error) error {
	if errors.Is(err, syscall.EPIPE) {
		return nil
	}
	return err
}
