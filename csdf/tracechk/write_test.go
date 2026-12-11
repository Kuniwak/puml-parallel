package tracechk_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestWriteTraceListTSVIsReadBackAsTheSamePaths(t *testing.T) {
	// Setup
	paths := []string{"w/start.tsv", "a\tb.tsv"}
	var buf bytes.Buffer

	// Execute
	if err := tracechk.WriteTraceListTSV(&buf, paths); err != nil {
		t.Fatal(err)
	}

	// Verify
	if diff := cmp.Diff("path\nw/start.tsv\n\"a\tb.tsv\"\n", buf.String()); diff != "" {
		t.Errorf("written (-want +got):\n%s", diff)
	}
	back, err := tracechk.ReadTraceListTSV(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(paths, back); diff != "" {
		t.Errorf("read back (-written +read):\n%s", diff)
	}
}

func TestWriteSingleColumnTSVIsReadBackAsTheSameFields(t *testing.T) {
	// Setup
	fields := []string{"insert?coin", "a\tb", "say \"hi\""}
	var buf bytes.Buffer

	// Execute
	if err := tracechk.WriteSingleColumnTSV(&buf, "event", fields); err != nil {
		t.Fatal(err)
	}

	// Verify
	if diff := cmp.Diff("event\ninsert?coin\n\"a\tb\"\n\"say \"\"hi\"\"\"\n", buf.String()); diff != "" {
		t.Errorf("written (-want +got):\n%s", diff)
	}
	back, err := tracechk.ReadSingleColumnTSV(&buf, "event")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(fields, back); diff != "" {
		t.Errorf("read back (-written +read):\n%s", diff)
	}
}

func TestTraceListWriterIsReadBackAsTheSamePaths(t *testing.T) {
	tests := map[string][]string{
		"no path":                                {},
		"paths a TSV quotes, written one by one": {"w/t000001.tsv", "a\tb.tsv", "c\nd.tsv", `e"f.tsv`},
	}
	for name, paths := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer
			w := tracechk.NewTraceListWriter(&buf)

			// Execute
			for _, p := range paths {
				if err := w.Write(p); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Flush(); err != nil {
				t.Fatal(err)
			}

			// Verify
			back, err := tracechk.ReadTraceListTSV(&buf)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(paths, back); diff != "" {
				t.Errorf("read back (-written +read):\n%s", diff)
			}
		})
	}
}

func TestTraceListWriterWritesEachPathAsItIsGiven(t *testing.T) {
	// Setup
	var buf bytes.Buffer
	w := tracechk.NewTraceListWriter(&buf)

	// Execute
	err := w.Write("t/t000001.tsv")

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff("path\nt/t000001.tsv\n", buf.String()); diff != "" {
		t.Errorf("written (-want +got):\n%s", diff)
	}
}

// failingWriter fails every write with err.
type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestTraceListWriterReturnsTheErrorOfTheWriter(t *testing.T) {
	// Setup
	broken := errors.New("broken")
	w := tracechk.NewTraceListWriter(failingWriter{broken})

	// Execute
	err := w.Write("t/t000001.tsv")

	// Verify
	if !errors.Is(err, broken) {
		t.Errorf("want %v, got %v", broken, err)
	}
}
