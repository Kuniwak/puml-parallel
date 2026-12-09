package pyvalue

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
)

// Loads is json.loads(s): the value s writes, NaN, Infinity and -Infinity
// included; a key written twice keeps its first place and its last value.
// It fails as CPython's scanner does, where it fails and in its words.
func Loads(s string) (any, error) {
	rs := []rune(s)
	i := skipSpace(rs, 0)
	v, j, err := scan(rs, i)
	if err != nil {
		return nil, err
	}
	if k := skipSpace(rs, j); k != len(rs) {
		return nil, decodeError(rs, "Extra data", k)
	}
	return v, nil
}

// MustLoads is Loads of s, for a text known to be JSON, such as a test's:
// it panics where Loads fails.
func MustLoads(s string) any {
	v, err := Loads(s)
	if err != nil {
		panic(err)
	}
	return v
}

// decodeError is the JSONDecodeError of msg at the character pos of rs.
func decodeError(rs []rune, msg string, pos int) *Error {
	line, col := 1, pos+1
	for k, r := range rs[:pos] {
		if r == '\n' {
			line, col = line+1, pos-k
		}
	}
	return &Error{"JSONDecodeError", msg + ": line " + strconv.Itoa(line) + " column " + strconv.Itoa(col) + " (char " + strconv.Itoa(pos) + ")"}
}

func skipSpace(rs []rune, i int) int {
	for i < len(rs) && strings.ContainsRune(" \t\n\r", rs[i]) {
		i++
	}
	return i
}

func HasAt(rs []rune, i int, word string) bool {
	w := []rune(word)
	if i < 0 || i+len(w) > len(rs) {
		return false
	}
	for k, r := range w {
		if rs[i+k] != r {
			return false
		}
	}
	return true
}

// Scan is the value whose text starts at i and where it ends, as
// json.JSONDecoder().raw_decode reads it; ok false when none does.
func Scan(rs []rune, i int) (v any, end int, ok bool) {
	v, end, err := scan(rs, i)
	return v, end, err == nil
}

// scan is the value whose text starts at i and where it ends, or the
// error of reading it.
func scan(rs []rune, i int) (any, int, error) {
	if i >= len(rs) {
		return nil, 0, decodeError(rs, "Expecting value", i)
	}
	switch r := rs[i]; {
	case r == '"':
		return scanString(rs, i+1)
	case r == '{':
		return scanObject(rs, i+1)
	case r == '[':
		return scanArray(rs, i+1)
	case HasAt(rs, i, "null"):
		return nil, i + 4, nil
	case HasAt(rs, i, "true"):
		return true, i + 4, nil
	case HasAt(rs, i, "false"):
		return false, i + 5, nil
	case HasAt(rs, i, "NaN"):
		return nan(), i + 3, nil
	case HasAt(rs, i, "Infinity"):
		return inf(1), i + 8, nil
	case HasAt(rs, i, "-Infinity"):
		return inf(-1), i + 9, nil
	}
	if v, j, ok := scanNumber(rs, i); ok {
		return v, j, nil
	}
	return nil, 0, decodeError(rs, "Expecting value", i)
}

func digit(rs []rune, i int) bool { return i < len(rs) && rs[i] >= '0' && rs[i] <= '9' }

func scanNumber(rs []rune, i int) (any, int, bool) {
	j := i
	if j < len(rs) && rs[j] == '-' {
		j++
	}
	switch {
	case digit(rs, j) && rs[j] == '0':
		j++
	case digit(rs, j):
		for digit(rs, j) {
			j++
		}
	default:
		return nil, 0, false
	}
	isFloat := false
	if j < len(rs) && rs[j] == '.' && digit(rs, j+1) {
		isFloat = true
		j += 2
		for digit(rs, j) {
			j++
		}
	}
	if j < len(rs) && (rs[j] == 'e' || rs[j] == 'E') {
		k := j + 1
		if k < len(rs) && (rs[k] == '+' || rs[k] == '-') {
			k++
		}
		if digit(rs, k) {
			isFloat = true
			for digit(rs, k) {
				k++
			}
			j = k
		}
	}
	text := string(rs[i:j])
	if isFloat {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil && !isRange(err) {
			return nil, 0, false
		}
		return f, j, true
	}
	n, _ := new(big.Int).SetString(text, 10)
	return Int{n}, j, true
}

func isRange(err error) bool {
	e, ok := err.(*strconv.NumError)
	return ok && e.Err == strconv.ErrRange
}

func scanString(rs []rune, i int) (any, int, error) {
	begin := i - 1
	var b []rune
	for i < len(rs) {
		r := rs[i]
		switch {
		case r == '"':
			return string(b), i + 1, nil
		case r < ' ':
			return nil, 0, decodeError(rs, "Invalid control character at", i)
		case r != '\\':
			b = append(b, r)
			i++
			continue
		}
		if i+1 >= len(rs) {
			break
		}
		e := rs[i+1]
		if simple, ok := map[rune]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}[e]; ok {
			b = append(b, simple)
			i += 2
			continue
		}
		if e != 'u' {
			return nil, 0, decodeError(rs, "Invalid \\escape", i)
		}
		u, ok := hex4(rs, i+2)
		if !ok || i+6 >= len(rs) {
			return nil, 0, decodeError(rs, "Invalid \\uXXXX escape", i+1)
		}
		i += 6
		if utf16.IsSurrogate(u) && u < 0xdc00 && i+6 < len(rs) && HasAt(rs, i, `\u`) {
			low, ok := hex4(rs, i+2)
			if !ok {
				return nil, 0, decodeError(rs, "Invalid \\uXXXX escape", i+1)
			}
			if low >= 0xdc00 && low <= 0xdfff {
				u = utf16.DecodeRune(u, low)
				i += 6
			}
		}
		b = append(b, u)
	}
	return nil, 0, decodeError(rs, "Unterminated string starting at", begin)
}

func hex4(rs []rune, i int) (rune, bool) {
	if i+4 > len(rs) {
		return 0, false
	}
	n, err := strconv.ParseUint(string(rs[i:i+4]), 16, 32)
	if err != nil || strings.ContainsAny(string(rs[i:i+4]), "+-") {
		return 0, false
	}
	return rune(n), true
}

func scanObject(rs []rune, i int) (any, int, error) {
	o := &Object{}
	i = skipSpace(rs, i)
	if i < len(rs) && rs[i] == '}' {
		return o, i + 1, nil
	}
	for {
		if i >= len(rs) || rs[i] != '"' {
			return nil, 0, decodeError(rs, "Expecting property name enclosed in double quotes", i)
		}
		k, j, err := scanString(rs, i+1)
		if err != nil {
			return nil, 0, err
		}
		j = skipSpace(rs, j)
		if j >= len(rs) || rs[j] != ':' {
			return nil, 0, decodeError(rs, "Expecting ':' delimiter", j)
		}
		v, j, err := scan(rs, skipSpace(rs, j+1))
		if err != nil {
			return nil, 0, err
		}
		o.Set(k.(string), v)
		j = skipSpace(rs, j)
		if j < len(rs) && rs[j] == '}' {
			return o, j + 1, nil
		}
		if j >= len(rs) || rs[j] != ',' {
			return nil, 0, decodeError(rs, "Expecting ',' delimiter", j)
		}
		i = skipSpace(rs, j+1)
	}
}

func scanArray(rs []rune, i int) (any, int, error) {
	out := List{}
	i = skipSpace(rs, i)
	if i < len(rs) && rs[i] == ']' {
		return out, i + 1, nil
	}
	for {
		v, j, err := scan(rs, i)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, v)
		j = skipSpace(rs, j)
		if j < len(rs) && rs[j] == ']' {
			return out, j + 1, nil
		}
		if j >= len(rs) || rs[j] != ',' {
			return nil, 0, decodeError(rs, "Expecting ',' delimiter", j)
		}
		i = skipSpace(rs, j+1)
	}
}

func nan() float64         { return math.NaN() }
func inf(sign int) float64 { return math.Inf(sign) }
