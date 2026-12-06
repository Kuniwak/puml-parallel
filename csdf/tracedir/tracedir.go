// Package tracedir writes traces into a directory, a trace TSV per file, and
// lists their paths as a trace list TSV, the shape csdftracechk -traces
// reads.
package tracedir

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// NewOrEmpty refuses dir unless it does not exist or is an empty directory,
// so that what is written into it is all it holds.
func NewOrEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("%s: %w; give a directory new or empty", dir, err)
	case len(entries) > 0:
		return fmt.Errorf("%s is not empty; give a directory new or empty", dir)
	}
	return nil
}

// Prepare makes dir, refusing it as NewOrEmpty does.
func Prepare(dir string) error {
	if err := NewOrEmpty(dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o755)
}

// SeqName is the name of the i-th trace of a sequence, counted from 1:
// t000001.tsv, zero-padded so that the names sort as the traces do up to
// the millionth.
func SeqName(i int) string { return fmt.Sprintf("t%06d.tsv", i) }

// WriteFile writes t to the file path as tracechk.WriteTrace writes it.
func WriteFile(path string, t tracechk.Trace) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return tracechk.WriteTrace(f, t)
}

// Writer writes each trace given into a directory and lists its path, the
// directory joined with its name, on a trace list as it goes.
type Writer struct {
	dir  string
	list *tracechk.SingleColumnWriter
}

// NewWriter is a Writer into dir listing on list.
func NewWriter(dir string, list io.Writer) *Writer {
	return &Writer{dir: dir, list: tracechk.NewTraceListWriter(list)}
}

// Write writes t into the file name of the directory, then lists its path.
func (w *Writer) Write(name string, t tracechk.Trace) error {
	path := filepath.Join(w.dir, name)
	if err := WriteFile(path, t); err != nil {
		return fmt.Errorf("tracedir.Writer.Write: %w", err)
	}
	if err := w.list.Write(path); err != nil {
		return fmt.Errorf("tracedir.Writer.Write: %w", err)
	}
	return nil
}

// Flush ends the list, writing its header if no trace was written.
func (w *Writer) Flush() error {
	if err := w.list.Flush(); err != nil {
		return fmt.Errorf("tracedir.Writer.Flush: %w", err)
	}
	return nil
}

// SeqEmitter writes each trace emitted through a Writer, named by SeqName in
// order, until an error, which Err keeps.
type SeqEmitter struct {
	w   *Writer
	n   int
	err error
}

// NewSeqEmitter is a SeqEmitter writing through w.
func NewSeqEmitter(w *Writer) *SeqEmitter { return &SeqEmitter{w: w} }

// Emit writes trace as the next file, and says whether to go on: false once
// a write fails.
func (e *SeqEmitter) Emit(trace []string) bool {
	e.n++
	if err := e.w.Write(SeqName(e.n), tracechk.Trace{Events: trace}); err != nil {
		e.err = err
		return false
	}
	return true
}

// Err is the error of the write that failed, else nil.
func (e *SeqEmitter) Err() error { return e.err }
