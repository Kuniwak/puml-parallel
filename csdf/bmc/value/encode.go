package value

import (
	"fmt"
	"strconv"
	"strings"
)

// WriteJSON writes v to b as csdfbmc.values.encode carries it in JSON: a map
// as an object keyed by Python's str of each key, in the order it was
// built; a tuple and a set as an array; a rec as {"at", "fields"}; a
// value left out as {"left_out": true}.
func WriteJSON(b *strings.Builder, v *Value) {
	switch v.Kind() {
	case KindNull:
		b.WriteString("null")
	case KindLeftOut:
		b.WriteString(`{"left_out": true}`)
	case KindBool:
		b.WriteString(strconv.FormatBool(v.Truth()))
	case KindInt:
		b.WriteString(v.String())
	case KindFloat:
		b.WriteString(PythonFloat(v.Float64()))
	case KindString:
		b.WriteString(QuoteJSON(v.Str()))
	case KindTuple, KindSet:
		b.WriteString("[")
		i := 0
		for e := range v.Elems() {
			if i > 0 {
				b.WriteString(", ")
			}
			WriteJSON(b, e)
			i++
		}
		b.WriteString("]")
	case KindRec:
		b.WriteString(`{"at": ` + QuoteJSON(v.State()) + `, "fields": `)
		WriteJSON(b, v.Fields())
		b.WriteString("}")
	case KindMap:
		b.WriteString("{")
		i := 0
		for k, x := range v.InOrder() {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(QuoteJSON(PythonStr(k)) + ": ")
			WriteJSON(b, x)
			i++
		}
		b.WriteString("}")
	default:
		b.WriteString(QuoteJSON(v.String()))
	}
}

// QuoteJSON is s as Python's json.dumps writes it with ensure_ascii
// false.
func QuoteJSON(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
