package godriver

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/witness"
	"github.com/Kuniwak/puml-parallel/v14/csdf/tracedir"
)

// witnessRefusals are csdfirbmc's options the witness search does not
// take.
var witnessRefusals = slices.Concat(
	ofAnother(checker, append([]refusal{{name: "json", isBool: true}}, checkerOptions...)),
	notPlanned, []refusal{cone}, randomWalk)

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

// mainWitness is the witness search: it searches the witnesses of m by
// args and writes them under the directory --witness gives, listing them
// on stdout (witness.Write), warning on stderr of what has no witness
// (witness.Witnesses.Warnings); the exit status: 0 when written, 2 when m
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
	if err := tracedir.Prepare(o.dir); err != nil {
		fmt.Fprintf(stderr, "--witness: %v\n", err)
		return 2
	}
	w, err := witness.Search(m, labels, o.maxStates, o.jobs)
	if err == nil {
		err = witness.Write(o.dir, w, stdout)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	for _, line := range w.Warnings(labels.Edges(), o.maxStates) {
		fmt.Fprintln(stderr, line)
	}
	return 0
}
