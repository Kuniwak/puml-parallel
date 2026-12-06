package pyjson

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Decode is the value of the JSON text line as json.loads reads it: a
// number with a fraction or an exponent a float64, any other a *big.Int,
// NaN, Infinity and -Infinity floats; its errors are json.loads's, of the
// type JSONDecodeError.
func Decode(line []byte) (Value, error) {
	d := &decoder{s: []rune(string(line))}
	if len(d.s) > 0 && d.s[0] == 0xfeff {
		return nil, d.fail("Unexpected UTF-8 BOM (decode using utf-8-sig)", 0)
	}
	v, end, err := d.scan(d.ws(0))
	if err != nil {
		return nil, err
	}
	if end = d.ws(end); end != len(d.s) {
		return nil, d.fail("Extra data", end)
	}
	return v, nil
}

type decoder struct {
	s []rune
}

// stop is scan_once's StopIteration: no value at pos.
type stop struct{ pos int }

func (e *stop) Error() string { return "stop" }

func (d *decoder) fail(msg string, pos int) *Error {
	line, last := 1, -1
	for i := 0; i < pos && i < len(d.s); i++ {
		if d.s[i] == '\n' {
			line++
			last = i
		}
	}
	col := pos + 1
	if last >= 0 {
		col = pos - last
	}
	return Errorf("JSONDecodeError", "%s: line %d column %d (char %d)", msg, line, col, pos)
}

func (d *decoder) ws(i int) int {
	for i < len(d.s) && strings.ContainsRune(" \t\n\r", d.s[i]) {
		i++
	}
	return i
}

func (d *decoder) at(i int) rune {
	if i < len(d.s) {
		return d.s[i]
	}
	return -1
}

func (d *decoder) has(i int, word string) bool {
	w := []rune(word)
	return i+len(w) <= len(d.s) && string(d.s[i:i+len(w)]) == word
}

// scan is the value at i and where it ends.
func (d *decoder) scan(i int) (Value, int, error) {
	v, end, err := d.scanOnce(i)
	if s, ok := err.(*stop); ok {
		return nil, 0, d.fail("Expecting value", s.pos)
	}
	return v, end, err
}

func (d *decoder) scanOnce(i int) (Value, int, error) {
	if i >= len(d.s) {
		return nil, 0, &stop{i}
	}
	switch c := d.s[i]; {
	case c == '"':
		return d.str(i + 1)
	case c == '{':
		return d.object(i + 1)
	case c == '[':
		return d.array(i + 1)
	case c == 'n' && d.has(i, "null"):
		return nil, i + 4, nil
	case c == 't' && d.has(i, "true"):
		return true, i + 4, nil
	case c == 'f' && d.has(i, "false"):
		return false, i + 5, nil
	case c == 'N' && d.has(i, "NaN"):
		return math.NaN(), i + 3, nil
	case c == 'I' && d.has(i, "Infinity"):
		return math.Inf(1), i + 8, nil
	case c == '-' && d.has(i, "-Infinity"):
		return math.Inf(-1), i + 9, nil
	}
	return d.number(i)
}

func isDigit(r rune) bool { return '0' <= r && r <= '9' }

func (d *decoder) number(start int) (Value, int, error) {
	i := start
	if d.at(i) == '-' {
		i++
	}
	switch {
	case '1' <= d.at(i) && d.at(i) <= '9':
		for isDigit(d.at(i)) {
			i++
		}
	case d.at(i) == '0':
		i++
	default:
		return nil, 0, &stop{start}
	}
	float := false
	if d.at(i) == '.' && isDigit(d.at(i+1)) {
		float = true
		i += 2
		for isDigit(d.at(i)) {
			i++
		}
	}
	if d.at(i) == 'e' || d.at(i) == 'E' {
		e := i
		i++
		if d.at(i) == '+' || d.at(i) == '-' {
			i++
		}
		digits := i
		for isDigit(d.at(i)) {
			i++
		}
		if i > digits {
			float = true
		} else {
			i = e
		}
	}
	text := string(d.s[start:i])
	if float {
		f, _ := strconv.ParseFloat(text, 64)
		return f, i, nil
	}
	n, _ := new(big.Int).SetString(text, 10)
	return n, i, nil
}

var escapes = map[rune]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}

// str is the string from i, after its opening quote, and where it ends.
func (d *decoder) str(i int) (Value, int, error) {
	begin := i - 1
	var b strings.Builder
	for {
		if i >= len(d.s) {
			return nil, 0, d.fail("Unterminated string starting at", begin)
		}
		c := d.s[i]
		switch {
		case c == '"':
			return b.String(), i + 1, nil
		case c < 0x20:
			return nil, 0, d.fail("Invalid control character at", i)
		case c != '\\':
			b.WriteRune(c)
			i++
			continue
		}
		i++
		if i >= len(d.s) {
			return nil, 0, d.fail("Unterminated string starting at", begin)
		}
		if c = d.s[i]; c != 'u' {
			r, ok := escapes[c]
			if !ok {
				return nil, 0, d.fail(`Invalid \escape`, i-1)
			}
			b.WriteRune(r)
			i++
			continue
		}
		u, ok := d.hex4(i + 1)
		if !ok {
			return nil, 0, d.fail(`Invalid \uXXXX escape`, i)
		}
		i += 5
		if 0xd800 <= u && u < 0xdc00 && d.at(i) == '\\' && d.at(i+1) == 'u' {
			if v, ok := d.hex4(i + 2); ok && 0xdc00 <= v && v <= 0xdfff {
				u = utf16.DecodeRune(u, v)
				i += 6
			}
		}
		b.WriteRune(u)
	}
}

func (d *decoder) hex4(i int) (rune, bool) {
	if i+4 > len(d.s) {
		return 0, false
	}
	h := string(d.s[i : i+4])
	if strings.ContainsAny(h, "+-xX_") {
		return 0, false
	}
	n, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, false
	}
	return rune(n), true
}

func (d *decoder) object(i int) (Value, int, error) {
	o := NewObject()
	if i = d.ws(i); d.at(i) == '}' {
		return o, i + 1, nil
	}
	for {
		if d.at(i) != '"' {
			return nil, 0, d.fail("Expecting property name enclosed in double quotes", i)
		}
		k, end, err := d.str(i + 1)
		if err != nil {
			return nil, 0, err
		}
		if i = d.ws(end); d.at(i) != ':' {
			return nil, 0, d.fail("Expecting ':' delimiter", i)
		}
		v, end, err := d.scan(d.ws(i + 1))
		if err != nil {
			return nil, 0, err
		}
		o.Set(k.(string), v)
		if i = d.ws(end); d.at(i) == '}' {
			return o, i + 1, nil
		}
		if d.at(i) != ',' {
			return nil, 0, d.fail("Expecting ',' delimiter", i)
		}
		comma := i
		if i = d.ws(i + 1); d.at(i) == '}' {
			return nil, 0, d.fail("Illegal trailing comma before end of object", comma)
		}
	}
}

func (d *decoder) array(i int) (Value, int, error) {
	l := List{}
	if i = d.ws(i); d.at(i) == ']' {
		return l, i + 1, nil
	}
	for {
		v, end, err := d.scan(i)
		if err != nil {
			return nil, 0, err
		}
		l = append(l, v)
		if i = d.ws(end); d.at(i) == ']' {
			return l, i + 1, nil
		}
		if d.at(i) != ',' {
			return nil, 0, d.fail("Expecting ',' delimiter", i)
		}
		comma := i
		if i = d.ws(i + 1); d.at(i) == ']' {
			return nil, 0, d.fail("Illegal trailing comma before end of array", comma)
		}
	}
}
