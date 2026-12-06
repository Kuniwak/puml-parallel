package tracechk_test

import (
	"bytes"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestWriteTraceIsReadBackAsTheSameTrace(t *testing.T) {
	tests := map[string]struct {
		trace tracechk.Trace
		want  string
	}{
		"the empty trace": {trace: tracechk.Trace{Events: []string{}}, want: "event\n"},
		"events only":     {trace: tracechk.Trace{Events: []string{"a", "put?1!x"}}, want: "event\na\nput?1!x\n"},
		"events a TSV quotes": {trace: tracechk.Trace{Events: []string{"say?'a\tb'", `q?"x"`}},
			want: "event\n\"say?'a\tb'\"\n\"q?\"\"x\"\"\"\n"},
		"refusals before, after and twice after an event": {
			trace: tracechk.Trace{Events: []string{"a", "b"}, Refusals: []tracechk.Refusal{
				{After: 0, Events: []string{"c"}}, {After: 1, Events: []string{"c", "d"}}, {After: 1, Events: []string{"e"}}}},
			want: "event\trefuse\n\tc\na\tc d\n\te\nb\t\n"},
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
