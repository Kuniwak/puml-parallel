package inprocess

import (
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/explore"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// WriteCandidates writes cs as csdfirbmc next prints them:
// {"candidates": [{"params": {...}, "values": [...]}, ...]}, each value as
// csdfbmc.values.encode carries it.
func WriteCandidates(w io.Writer, cs []explore.Candidate) {
	var b strings.Builder
	b.WriteString(`{"candidates": [`)
	for i, c := range cs {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(`{"params": {`)
		for j, p := range c.Params {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString(value.QuoteJSON(p.Name) + ": ")
			value.WriteJSON(&b, p.Value)
		}
		b.WriteString(`}, "values": [`)
		for j, v := range c.Values {
			if j > 0 {
				b.WriteString(", ")
			}
			value.WriteJSON(&b, v)
		}
		b.WriteString("]}")
	}
	b.WriteString("]}\n")
	io.WriteString(w, b.String())
}
