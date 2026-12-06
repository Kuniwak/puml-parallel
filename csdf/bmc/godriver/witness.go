package godriver

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/witness"
)

// witnessRefusals are csdfirbmc's options the witness search does not
// take.
var witnessRefusals = slices.Concat([]refusal{
	{name: "json", isBool: true, why: ofDriver(checker)},
	{name: "avoid", why: notYet}, {name: "within", why: notYet}, {name: "first", isBool: true, why: notYet}, {name: "all", isBool: true, why: notYet},
	cone,
	{name: "por", isBool: true, why: notYet}, {name: "symmetry", isBool: true, why: notYet},
	{name: "stats", isBool: true, why: notYet}, {name: "progress", why: notYet}, {name: "checkpoint", why: notYet}, {name: "checkpoint-every", why: notYet}, {name: "resume", why: notYet},
}, randomWalk)

// witnessOptions are the witness search's.
type witnessOptions struct {
	common
	dir string
}

// parseWitness reads the witness search's options.
func parseWitness(args []string, stderr io.Writer) (*witnessOptions, error) {
	o := &witnessOptions{}
	err := parse("witness", args, stderr, func(fs *flag.FlagSet) {
		o.declare(fs)
		fs.StringVar(&o.dir, "witness", "", "write under this directory, new or empty, a shortest trace covering each edge and each end, as csdftracechk reads a trace; needs the edge labels")
	}, witnessRefusals)
	if err != nil {
		return nil, err
	}
	if o.dir == "" {
		return nil, errors.New("--witness: no directory given")
	}
	if err := o.check(); err != nil {
		return nil, err
	}
	return o, nil
}

// prepareDir makes dir, refusing one that is there and not empty.
func prepareDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) > 0 {
		return fmt.Errorf("--witness: %s is not empty", dir)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("--witness: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("--witness: %w", err)
	}
	return nil
}

// mainWitness is the witness search: it searches the witnesses of m by
// args and writes them under the directory --witness gives, listing them
// on stdout (witness.Write); the exit status: 0 when written, 2 when m
// lacks the edge labels or the search failed.
func mainWitness(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	o, err := parseWitness(args, stderr)
	if err == nil {
		m, err = needs.Prepare(m, o.env)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	labels, ok := m.(model.EdgeLabels)
	if !ok {
		fmt.Fprintln(stderr, "--witness: the model has no part of the edge labels")
		return 2
	}
	if err := prepareDir(o.dir); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	w, err := witness.Search(m, labels, o.maxStates, o.jobs)
	if err == nil {
		err = witness.Write(o.dir, w, labels.Edges(), o.maxStates, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
