package godriver

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/witness"
)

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

// mainWitness searches the witnesses of m and writes them under dir; the
// exit status: 0 when written, 2 when m lacks the edge labels or the search
// failed.
func mainWitness(o *options, stdout, stderr io.Writer, m model.Model) int {
	labels, ok := m.(model.EdgeLabels)
	if !ok {
		fmt.Fprintln(stderr, "--witness: the model has no part of the edge labels")
		return 2
	}
	if err := prepareDir(o.witness); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	w, err := witness.Search(m, labels, o.maxStates, o.jobs)
	if err == nil {
		err = witness.Write(o.witness, w, labels.Edges(), o.maxStates, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}
