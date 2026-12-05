package cover

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
)

type wireRow struct {
	Candidate *string  `json:"candidate"`
	Criterion *string  `json:"criterion"`
	Item      *string  `json:"item"`
	Weight    *float64 `json:"weight"`
}

// ReadRows reads JSON Lines, each {"candidate", "criterion", "item"} and an
// optional "weight"; a blank line is skipped, any other field refused.
func ReadRows(r io.Reader) ([]Row, error) {
	var rows []Row
	err := eachLine(r, func(n int, w wireRow) error {
		if w.Candidate == nil {
			return &LineError{Line: n, Err: errors.New(`no "candidate"`)}
		}
		if w.Weight != nil && !(*w.Weight > 0) {
			return &LineError{Line: n, Err: fmt.Errorf(`"weight" %g is not positive`, *w.Weight)}
		}
		rows = append(rows, Row{Candidate: *w.Candidate, Criterion: *w.Criterion, Item: *w.Item, Weight: w.Weight})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cover.ReadRows: %w", err)
	}
	return rows, nil
}

// ReadKeys reads JSON Lines, each {"criterion", "item"}; a blank line is
// skipped, any other field refused.
func ReadKeys(r io.Reader) ([]Key, error) {
	var keys []Key
	err := eachLine(r, func(n int, w wireRow) error {
		if w.Candidate != nil {
			return &LineError{Line: n, Err: errors.New(`unknown field "candidate"`)}
		}
		if w.Weight != nil {
			return &LineError{Line: n, Err: errors.New(`unknown field "weight"`)}
		}
		keys = append(keys, Key{*w.Criterion, *w.Item})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cover.ReadKeys: %w", err)
	}
	return keys, nil
}

// LineError is a refusal of a line of JSON Lines. Its message, naming the
// line, is the one to show: the error it wraps does not know the line.
type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }
func (e *LineError) Unwrap() error { return e.Err }

// UserFacing marks the message as the one to show.
func (e *LineError) UserFacing() {}

func eachLine(r io.Reader, f func(int, wireRow) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(line))
		dec.DisallowUnknownFields()
		var w wireRow
		if err := dec.Decode(&w); err != nil {
			return &LineError{Line: n, Err: err}
		}
		if w.Criterion == nil {
			return &LineError{Line: n, Err: errors.New(`no "criterion"`)}
		}
		if w.Item == nil {
			return &LineError{Line: n, Err: errors.New(`no "item"`)}
		}
		if err := f(n, w); err != nil {
			return err
		}
	}
	return sc.Err()
}

// ReadWeights reads a JSON object of criterion to the weight of its items.
func ReadWeights(r io.Reader) (Weights, error) {
	w := Weights{}
	if err := json.NewDecoder(r).Decode(&w); err != nil {
		return nil, fmt.Errorf("cover.ReadWeights: %w", err)
	}
	criteria := make([]string, 0, len(w))
	for c := range w {
		criteria = append(criteria, c)
	}
	sort.Strings(criteria)
	for _, c := range criteria {
		if !(w[c] > 0) {
			return nil, &WeightError{Criterion: c, Weight: w[c]}
		}
	}
	return w, nil
}

// WeightError refuses a weight that is not positive. Its message is the one
// to show.
type WeightError struct {
	Criterion string
	Weight    float64
}

func (e *WeightError) Error() string {
	return fmt.Sprintf("criterion %q weighs %g, which is not positive", e.Criterion, e.Weight)
}

// UserFacing marks the message as the one to show.
func (e *WeightError) UserFacing() {}

type wireKey struct {
	Criterion string `json:"criterion"`
	Item      string `json:"item"`
}

type wireChoice struct {
	Rank      int       `json:"rank"`
	Candidate string    `json:"candidate"`
	Gain      float64   `json:"gain"`
	New       []wireKey `json:"new"`
}

// WriteJSONL writes each choice as a JSON line of its rank, candidate, gain
// and the items it covered first.
func WriteJSONL(w io.Writer, chosen []Choice) error {
	enc := newEncoder(w)
	for i, c := range chosen {
		wc := wireChoice{Rank: i + 1, Candidate: c.Candidate, Gain: c.Gain, New: []wireKey{}}
		for _, k := range c.New {
			wc.New = append(wc.New, wireKey(k))
		}
		if err := enc.Encode(wc); err != nil {
			return fmt.Errorf("cover.WriteJSONL: %w", err)
		}
	}
	return nil
}

// WriteKeys writes each key as a JSON line {"criterion", "item"}, as
// ReadKeys reads it.
func WriteKeys(w io.Writer, keys []Key) error {
	enc := newEncoder(w)
	for _, k := range keys {
		if err := enc.Encode(wireKey(k)); err != nil {
			return fmt.Errorf("cover.WriteKeys: %w", err)
		}
	}
	return nil
}

// WriteRows writes each row as a JSON line {"candidate", "criterion",
// "item"} and its "weight" when given, as ReadRows reads it.
func WriteRows(w io.Writer, rows []Row) error {
	enc := newEncoder(w)
	for _, r := range rows {
		wr := struct {
			Candidate string   `json:"candidate"`
			Criterion string   `json:"criterion"`
			Item      string   `json:"item"`
			Weight    *float64 `json:"weight,omitempty"`
		}{r.Candidate, r.Criterion, r.Item, r.Weight}
		if err := enc.Encode(wr); err != nil {
			return fmt.Errorf("cover.WriteRows: %w", err)
		}
	}
	return nil
}

// newEncoder encodes JSON lines to w leaving <, > and & as they are: an item
// names an edge as "src --> dst", which escaping would hide.
func newEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc
}
