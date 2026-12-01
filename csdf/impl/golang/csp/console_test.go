package csp

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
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

// terminator terminates at once.
func terminator(p *Party) {
	p.Choose(Offer{Channel: Tick})
}

// runAgainstTerminator runs RunConsole of in against terminator, giving its
// status once it returns and what it says.
func runAgainstTerminator(in io.Reader) (done <-chan int, out *syncBuffer) {
	env, prog := NewParty(), NewParty()
	NewNetwork(Parallel([]string{"c", "d"}, env, prog))
	go terminator(prog)
	out = &syncBuffer{}
	ch := make(chan int, 1)
	go func() {
		ch <- RunConsole(env, in, out, io.Discard, map[string][]Decode{"c": {Decoder[int]()}, "d": {Decoder[int]()}}, []string{"d"})
	}()
	return ch, out
}

func TestRunConsoleTakesNoTickUntilItsInputEnds(t *testing.T) {
	// Setup
	r, w := io.Pipe()
	done, out := runAgainstTerminator(r)

	// Execute
	select {
	case status := <-done:
		t.Fatalf("want it to wait for the input to end, returned %d saying %q", status, out.String())
	case <-time.After(100 * time.Millisecond):
	}
	w.Close()

	// Assert
	select {
	case status := <-done:
		if status != 0 || out.String() != "✓\n" {
			t.Errorf("want 0 saying %q, got %d saying %q", "✓\n", status, out.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("want it to take ✓ once the input ended")
	}
}

func TestRunConsoleTakesNoTickWhileALineIsLeft(t *testing.T) {
	// Setup
	done, out := runAgainstTerminator(strings.NewReader("c 4\n"))

	// Execute & Assert
	select {
	case status := <-done:
		t.Errorf("want it to stop with c 4 left, returned %d saying %q", status, out.String())
	case <-time.After(100 * time.Millisecond):
	}
}

// syncBuffer is a bytes.Buffer safe to write and read at once.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
