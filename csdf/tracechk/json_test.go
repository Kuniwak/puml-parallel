package tracechk_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
	"github.com/google/go-cmp/cmp"
)

func TestWriteJSONIsReadBackAsTheSameTrace(t *testing.T) {
	tests := map[string]struct {
		trace tracechk.Trace
		want  string
	}{
		"the empty trace": {
			trace: tracechk.Trace{Events: []string{}},
			want:  "{\n  \"version\": 3,\n  \"steps\": []\n}\n",
		},
		"events written as they are, ✓ an end step": {
			trace: tracechk.Trace{Events: []string{"put?1!x", "say?'a\tb'", "q<&>", "✓"}},
			want: `{
  "version": 3,
  "steps": [
    {"event":"put?1!x"},
    {"event":"say?'a\tb'"},
    {"event":"q<&>"},
    {"end":true}
  ]
}
`,
		},
		"refusals before, after and twice after an event, of events holding spaces": {
			trace: tracechk.Trace{Events: []string{"a"}, Refusals: []tracechk.Refusal{
				{After: 0, Events: []string{"c"}}, {After: 1, Events: []string{"c d", "✓"}}, {After: 1, Events: []string{"e"}}}},
			want: `{
  "version": 3,
  "refusals": [
    {"after":0,"events":["c"]},
    {"after":1,"events":["c d","✓"]},
    {"after":1,"events":["e"]}
  ],
  "steps": [
    {"event":"a"}
  ]
}
`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer

			// Execute
			if err := tracechk.WriteJSON(&buf, tc.trace); err != nil {
				t.Fatal(err)
			}

			// Verify
			if diff := cmp.Diff(tc.want, buf.String()); diff != "" {
				t.Errorf("written (-want +got):\n%s", diff)
			}
			back, err := tracechk.ReadJSON(&buf)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.trace, back); diff != "" {
				t.Errorf("read back (-written +read):\n%s", diff)
			}
		})
	}
}

func TestWriteJSONRefusesATraceItCannotWrite(t *testing.T) {
	tests := map[string]tracechk.Trace{
		"✓ before another event":                  {Events: []string{"✓", "a"}},
		"a refusal after more events than it has": {Events: []string{"a"}, Refusals: []tracechk.Refusal{{After: 2, Events: []string{"b"}}}},
	}
	for name, trace := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			var buf bytes.Buffer

			// Execute
			err := tracechk.WriteJSON(&buf, trace)

			// Verify
			if err == nil {
				t.Errorf("want an error, got none and wrote %q", buf.String())
			}
		})
	}
}

func TestReadJSONRefuses(t *testing.T) {
	tests := map[string]struct {
		input string
		want  string
	}{
		"another version":     {input: `{"version":2,"steps":[]}`, want: "version 2"},
		"no version":          {input: `{"steps":[]}`, want: "version 0"},
		"an unknown field":    {input: `{"version":3,"steps":[],"x":1}`, want: `unknown field "x"`},
		"no steps":            {input: `{"version":3}`, want: `"steps"`},
		"a second value":      {input: `{"version":3,"steps":[]} {}`, want: "after the trace"},
		"a step of no event":  {input: `{"version":3,"steps":[{}]}`, want: "event 1: an empty event"},
		"an empty event":      {input: `{"version":3,"steps":[{"event":""}]}`, want: "event 1: an empty event"},
		"an event and an end": {input: `{"version":3,"steps":[{"event":"a","end":true}]}`, want: "step 1"},
		"✓ as an event":       {input: `{"version":3,"steps":[{"event":"✓"}]}`, want: `"end"`},
		"tau as an event":     {input: `{"version":3,"steps":[{"event":"tau"}]}`, want: "internal"},
		"[*] as an event":     {input: `{"version":3,"steps":[{"event":"[*]"}]}`, want: "no event"},
		"a step carrying a guard, a trace recording events alone": {input: `{"version":3,"steps":[{"event":"a","guard":{}}]}`, want: `unknown field "guard"`},
		"an end before an event":                                  {input: `{"version":3,"steps":[{"end":true},{"event":"a"}]}`, want: "event 1: nothing happens after"},
		"a refusal of no event":                                   {input: `{"version":3,"refusals":[{"after":0,"events":[]}],"steps":[]}`, want: "refusal 1"},
		"a refusal too late":                                      {input: `{"version":3,"refusals":[{"after":1,"events":["a"]}],"steps":[]}`, want: "refusal 1"},
		"a refusal of tau":                                        {input: `{"version":3,"refusals":[{"after":0,"events":["tau"]}],"steps":[]}`, want: "internal"},
		"a refusal of [*]":                                        {input: `{"version":3,"refusals":[{"after":0,"events":["[*]"]}],"steps":[]}`, want: "no event"},
		"a refusal of an empty event":                             {input: `{"version":3,"refusals":[{"after":0,"events":[""]}],"steps":[]}`, want: "refusal 1"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(tc.input)

			// Execute
			got, err := tracechk.ReadJSON(r)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error containing %q, got %v and %v", tc.want, err, got)
			}
		})
	}
}

func TestReadTraceReadsATraceJSONNamedByName(t *testing.T) {
	// Setup
	r := strings.NewReader(`{"version": 3, "steps": [{"event": "a"}]}`)

	// Execute
	got, err := tracechk.ReadTrace("t.json", r)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(tracechk.Trace{Name: "t.json", Events: []string{"a"}}, got); diff != "" {
		t.Error(diff)
	}
}

func TestReadTraceRefusesATraceTSVPointingToItsConversion(t *testing.T) {
	tests := map[string]string{
		"version 2": "csdf-trace\t2\nevent\na\n",
		"version 1": "event\trefuse\na\tb\n",
		"version 1 of a column of another name first": "refuse\tevent\nb\ta\n",
		"anything not starting with {":                " \n x",
		"nothing":                                     "",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			r := strings.NewReader(input)

			// Execute
			_, err := tracechk.ReadTrace("t.tsv", r)

			// Verify
			want := `t.tsv: not a trace JSON, which starts with "{": a trace TSV is no longer read; convert it to a trace JSON with csdftraceconv (docs/GLUE_PROTOCOL.md, Migration)`
			if err == nil || err.Error() != want {
				t.Errorf("want %q, got %v", want, err)
			}
		})
	}
}
