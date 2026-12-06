package nlglue

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"
)

// loads is json.loads(s): the value s writes, NaN, Infinity and -Infinity
// included; a key written twice keeps its first place and its last value.
func loads(s string) (any, error) {
	rs := []rune(s)
	i := skipSpace(rs, 0)
	v, j, ok := scan(rs, i)
	if !ok {
		return nil, &pyError{"JSONDecodeError", "Expecting value: line 1 column " + strconv.Itoa(i+1) + " (char " + strconv.Itoa(i) + ")"}
	}
	if k := skipSpace(rs, j); k != len(rs) {
		return nil, &pyError{"JSONDecodeError", "Extra data: line 1 column " + strconv.Itoa(k+1) + " (char " + strconv.Itoa(k) + ")"}
	}
	return v, nil
}

func skipSpace(rs []rune, i int) int {
	for i < len(rs) && strings.ContainsRune(" \t\n\r", rs[i]) {
		i++
	}
	return i
}

func hasAt(rs []rune, i int, word string) bool {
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

// scan is the value whose text starts at i and where it ends, as
// json.JSONDecoder().raw_decode reads it; ok false when none does.
func scan(rs []rune, i int) (v any, end int, ok bool) {
	if i >= len(rs) {
		return nil, 0, false
	}
	switch r := rs[i]; {
	case r == '"':
		return scanString(rs, i+1)
	case r == '{':
		return scanObject(rs, i+1)
	case r == '[':
		return scanArray(rs, i+1)
	case hasAt(rs, i, "null"):
		return nil, i + 4, true
	case hasAt(rs, i, "true"):
		return true, i + 4, true
	case hasAt(rs, i, "false"):
		return false, i + 5, true
	case hasAt(rs, i, "NaN"):
		return nan(), i + 3, true
	case hasAt(rs, i, "Infinity"):
		return inf(1), i + 8, true
	case hasAt(rs, i, "-Infinity"):
		return inf(-1), i + 9, true
	}
	return scanNumber(rs, i)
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
	return pyInt{n}, j, true
}

func isRange(err error) bool {
	e, ok := err.(*strconv.NumError)
	return ok && e.Err == strconv.ErrRange
}

func scanString(rs []rune, i int) (any, int, bool) {
	var b []rune
	for i < len(rs) {
		r := rs[i]
		switch {
		case r == '"':
			return string(b), i + 1, true
		case r < ' ':
			return nil, 0, false
		case r != '\\':
			b = append(b, r)
			i++
			continue
		}
		if i+1 >= len(rs) {
			return nil, 0, false
		}
		e := rs[i+1]
		if simple, ok := map[rune]rune{'"': '"', '\\': '\\', '/': '/', 'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}[e]; ok {
			b = append(b, simple)
			i += 2
			continue
		}
		if e != 'u' {
			return nil, 0, false
		}
		u, ok := hex4(rs, i+2)
		if !ok {
			return nil, 0, false
		}
		i += 6
		if utf16.IsSurrogate(u) && u < 0xdc00 && hasAt(rs, i, `\u`) {
			if low, ok := hex4(rs, i+2); ok && low >= 0xdc00 && low <= 0xdfff {
				u = utf16.DecodeRune(u, low)
				i += 6
			}
		}
		b = append(b, u)
	}
	return nil, 0, false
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

func scanObject(rs []rune, i int) (any, int, bool) {
	o := &object{}
	i = skipSpace(rs, i)
	if i < len(rs) && rs[i] == '}' {
		return o, i + 1, true
	}
	for {
		if i >= len(rs) || rs[i] != '"' {
			return nil, 0, false
		}
		k, j, ok := scanString(rs, i+1)
		if !ok {
			return nil, 0, false
		}
		j = skipSpace(rs, j)
		if j >= len(rs) || rs[j] != ':' {
			return nil, 0, false
		}
		v, j, ok := scan(rs, skipSpace(rs, j+1))
		if !ok {
			return nil, 0, false
		}
		o.set(k.(string), v)
		j = skipSpace(rs, j)
		if j < len(rs) && rs[j] == '}' {
			return o, j + 1, true
		}
		if j >= len(rs) || rs[j] != ',' {
			return nil, 0, false
		}
		i = skipSpace(rs, j+1)
	}
}

func scanArray(rs []rune, i int) (any, int, bool) {
	out := list{}
	i = skipSpace(rs, i)
	if i < len(rs) && rs[i] == ']' {
		return out, i + 1, true
	}
	for {
		v, j, ok := scan(rs, i)
		if !ok {
			return nil, 0, false
		}
		out = append(out, v)
		j = skipSpace(rs, j)
		if j < len(rs) && rs[j] == ']' {
			return out, j + 1, true
		}
		if j >= len(rs) || rs[j] != ',' {
			return nil, 0, false
		}
		i = skipSpace(rs, j+1)
	}
}

func nan() float64         { return math.NaN() }
func inf(sign int) float64 { return math.Inf(sign) }
