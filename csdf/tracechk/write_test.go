package tracechk_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestWriteTraceIsReadBackAsTheSameTrace(t *testing.T) {
	tests := map[string]struct {
		trace tracechk.Trace
		want  string
	}{
		"the empty trace": {trace: tracechk.Trace{Events: []string{}}, want: versionRow + "event\n"},
		"events only":     {trace: tracechk.Trace{Events: []string{"a", "put?1!x"}}, want: versionRow + "event\na\nput?1!x\n"},
		"events a TSV quotes": {trace: tracechk.Trace{Events: []string{"say?'a\tb'", `q?"x"`}},
			want: versionRow + "event\n\"say?'a\tb'\"\n\"q?\"\"x\"\"\"\n"},
		"refusals before, after and twice after an event": {
			trace: tracechk.Trace{Events: []string{"a", "b"}, Refusals: []tracechk.Refusal{
				{After: 0, Events: []string{"c"}}, {After: 1, Events: []string{"c", "d"}}, {After: 1, Events: []string{"e"}}}},
			want: versionRow + "event\trefuse\n\tc\na\tc d\n\te\nb\t\n"},
		"guards, the edges not taken after the one taken, a guard of no conjunct written -": {
			trace: tracechk.Trace{Events: []string{"a", "✓"}, Guards: [][]tracechk.GuardStep{
				{
					{Taken: tracechk.EdgeGuard{Edge: 0, Values: [][]bool{{true, false}, {true}}}, Untaken: []tracechk.EdgeGuard{{Edge: 2, Values: [][]bool{{false}}}}},
					{Taken: tracechk.EdgeGuard{Edge: 1, Values: [][]bool{}}},
				},
				{{End: true, Untaken: []tracechk.EdgeGuard{{Edge: 3, Values: [][]bool{{true}}}}}},
			}},
			want: versionRow + "event\tguard\na\t0=TF,T;2=F 1=-\n✓\t✓;3=T\n"},
		"guards and refusals, an event of no values": {
			trace: tracechk.Trace{Events: []string{"a", "b"}, Refusals: []tracechk.Refusal{{After: 0, Events: []string{"c"}}},
				Guards: [][]tracechk.GuardStep{{{Taken: tracechk.EdgeGuard{Edge: 0, Values: [][]bool{{false}}}}}, nil}},
			want: versionRow + "event\trefuse\tguard\n\tc\t\na\t\t0=F\nb\t\t\n"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer

			// Execute
			if err := tracechk.WriteTrace(&buf, tc.trace); err != nil {
				t.Fatal(err)
			}

			// Verify
			if diff := cmp.Diff(tc.want, buf.String()); diff != "" {
				t.Errorf("written (-want +got):\n%s", diff)
			}
			back, err := tracechk.ReadTSV(&buf)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.trace, back); diff != "" {
				t.Errorf("read back (-written +read):\n%s", diff)
			}
		})
	}
}

func TestWriteTraceRefusesGuardsNotOnePerEvent(t *testing.T) {
	tests := map[string][][]tracechk.GuardStep{
		"too few":  {nil},
		"too many": {nil, nil, nil},
	}
	for name, guards := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer
			trace := tracechk.Trace{Events: []string{"a", "b"}, Guards: guards}

			// Execute
			err := tracechk.WriteTrace(&buf, trace)

			// Verify
			if err == nil {
				t.Errorf("want an error, got none and wrote %q", buf.String())
			}
		})
	}
}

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
