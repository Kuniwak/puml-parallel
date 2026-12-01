package csp

import (
	"bytes"
	"strings"
	"testing"
)

// incrementer receives c?v, then sends d!(v+1), then terminates.
func incrementer(p *Party) {
	_, vs := p.Choose(Offer{Channel: "c", Fields: []Field{Any}, Guard: func(vs []any) bool { _, ok := vs[0].(int); return ok }})
	p.Choose(Offer{Channel: "d", Fields: []Field{Is(vs[0].(int) + 1)}})
	p.Choose(Offer{Channel: Tick})
}

func TestRunConsoleTakesTheEventsOfItsLinesAndSaysEveryEventThatHappens(t *testing.T) {
	cases := map[string]struct {
		in, outputs   string
		want, wantErr string
	}{
		"an input, then an output it takes as it happens": {
			in: "c 4\n", outputs: "d", want: "c 4\nd 5\n✓\n",
		},
		"an output asked for by a line, its field any value": {
			in: "c 4\nd _\n", want: "c 4\nd 5\n✓\n",
		},
		"a line it cannot read, said and skipped": {
			in: "e 1\nc\nc x\n\nc 4\n", outputs: "d", want: "c 4\nd 5\n✓\n",
			wantErr: "e 1: no channel e\nc: c has 1 field, not 0\nc x: the field 1: invalid character 'x' looking for beginning of value\n",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			env, prog := NewParty(), NewParty()
			NewNetwork(Parallel([]string{"c", "d"}, env, prog))
			go incrementer(prog)
			var out, errOut bytes.Buffer
			channels := map[string][]Decode{"c": {Decoder[int]()}, "d": {Decoder[int]()}}
			var outputs []string
			if c.outputs != "" {
				outputs = strings.Split(c.outputs, ",")
			}

			// Execute
			status := RunConsole(env, strings.NewReader(c.in), &out, &errOut, channels, outputs)

			// Assert
			if status != 0 {
				t.Errorf("want 0, got %d", status)
			}
			if out.String() != c.want {
				t.Errorf("want %q, got %q", c.want, out.String())
			}
			if errOut.String() != c.wantErr {
				t.Errorf("want %q on errOut, got %q", c.wantErr, errOut.String())
			}
		})
	}
}
