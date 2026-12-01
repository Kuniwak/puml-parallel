package csp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

// Decode reads the value of a field from its JSON.
type Decode func(raw json.RawMessage) (any, error)

// Decoder is the Decode of a field of type T, which reads its JSON as
// encoding/json reads it into a T.
func Decoder[T any]() Decode {
	return func(raw json.RawMessage) (any, error) {
		var v T
		err := json.Unmarshal(raw, &v)
		return v, err
	}
}

// RunConsole is the environment env of a program, played on a console: it
// takes the events the lines of in write, one at a time and in their order,
// and at all times the events on the channels of outputs, of any values,
// and, once in has ended and the event of every line has happened, ✓; it
// writes every event that happens on out, as a line of the same
// form, and returns 0 once ✓ happens. A line is a channel and the value of
// each of its fields in JSON, read by its Decode of channels, or _ for any
// value, separated by spaces: `put 3`, `why 1 _`. A line it cannot read is
// said on errOut and skipped. Until the event of a line happens it waits,
// as long as it takes.
func RunConsole(env *Party, in io.Reader, out, errOut io.Writer, channels map[string][]Decode, outputs []string) int {
	lines := newLineQueue(in)
	var base []Offer
	for _, c := range outputs {
		base = append(base, Offer{Channel: c, Fields: anyFields(len(channels[c]))})
	}
	var input *Offer
	for {
		eof := false
		for input == nil {
			line, ok, end := lines.next()
			if !ok {
				eof = end
				break
			}
			if strings.TrimSpace(line) == "" {
				continue
			}
			o, err := parseLine(line, channels)
			if err != nil {
				fmt.Fprintf(errOut, "%s: %v\n", line, err)
				continue
			}
			input = &o
		}
		var offers []Offer
		var cancel <-chan struct{}
		switch {
		case input != nil:
			offers = append([]Offer{*input}, base...)
		case eof:
			offers = append(slices.Clone(base), Offer{Channel: Tick})
		default:
			offers = base
			cancel = lines.notify
		}
		i, vs := env.ChooseOr(cancel, offers...)
		if i < 0 {
			continue
		}
		fmt.Fprintln(out, eventLine(offers[i].Channel, vs))
		if offers[i].Channel == Tick {
			return 0
		}
		if input != nil && i == 0 {
			input = nil
		}
	}
}

func anyFields(n int) []Field {
	fields := make([]Field, n)
	for k := range fields {
		fields[k] = Any
	}
	return fields
}

// parseLine is the offer the line writes.
func parseLine(line string, channels map[string][]Decode) (Offer, error) {
	c, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
	decoders, ok := channels[c]
	if !ok {
		return Offer{}, fmt.Errorf("no channel %s", c)
	}
	var fields []Field
	for rest = strings.TrimSpace(rest); rest != ""; rest = strings.TrimSpace(rest) {
		k := len(fields)
		if k >= len(decoders) {
			break
		}
		if rest == "_" || strings.HasPrefix(rest, "_ ") {
			fields, rest = append(fields, Any), rest[1:]
			continue
		}
		dec := json.NewDecoder(strings.NewReader(rest))
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return Offer{}, fmt.Errorf("the field %d: %w", k+1, err)
		}
		v, err := decoders[k](raw)
		if err != nil {
			return Offer{}, fmt.Errorf("the field %d: %w", k+1, err)
		}
		fields, rest = append(fields, Is(v)), rest[dec.InputOffset():]
	}
	if len(fields) != len(decoders) || rest != "" {
		return Offer{}, fmt.Errorf("%s has %d %s, not %d", c, len(decoders), plural(len(decoders), "field"), len(fields)+len(strings.Fields(rest)))
	}
	return Offer{Channel: c, Fields: fields}, nil
}

// plural is word, with s after it unless n is 1.
func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

// eventLine is the line of the event on c with the values vs.
func eventLine(c string, vs []any) string {
	parts := []string{c}
	for _, v := range vs {
		bs, err := json.Marshal(v)
		if err != nil {
			parts = append(parts, fmt.Sprint(v))
			continue
		}
		parts = append(parts, string(bs))
	}
	return strings.Join(parts, " ")
}

// lineQueue is the lines of a reader, read as they come, and notify, which
// has a value once a line comes after next found none.
type lineQueue struct {
	mu     sync.Mutex
	lines  []string
	eof    bool
	notify chan struct{}
}

func newLineQueue(in io.Reader) *lineQueue {
	q := &lineQueue{notify: make(chan struct{}, 1)}
	go func() {
		s := bufio.NewScanner(in)
		for s.Scan() {
			q.mu.Lock()
			q.lines = append(q.lines, s.Text())
			q.mu.Unlock()
			q.signal()
		}
		q.mu.Lock()
		q.eof = true
		q.mu.Unlock()
		q.signal()
	}()
	return q
}

func (q *lineQueue) signal() {
	select {
	case q.notify <- struct{}{}:
	default:
	}
}

// next is the next line, if one has come, else whether none will.
func (q *lineQueue) next() (line string, ok, eof bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.lines) == 0 {
		return "", false, q.eof
	}
	line, q.lines = q.lines[0], q.lines[1:]
	return line, true, false
}
