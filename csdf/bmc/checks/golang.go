package checks

import (
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
)

// GoExpr is a Go expression of d, of the calls of this package (imported
// as checks) and of package value (imported as value) that build it: how
// the checks data is written as code (docs/GO_GLUE.md, Checks data as
// code).
func (d Domain) GoExpr() string {
	switch d.shape {
	case sample:
		return "checks.Sample(" + d.parts[0].GoExpr() + ", " + d.parts[1].GoExpr() + ")"
	case record:
		return "checks.Record(" + fieldsGoExpr(d.fields) + ")"
	case onDemandRecord:
		return "checks.OnDemandRecord(" + fieldsGoExpr(d.fields) + ")"
	case partialMap:
		return "checks.PartialMap(" + d.parts[0].GoExpr() + ", " + d.parts[1].GoExpr() + ", " + strconv.Itoa(d.maxSize) + ")"
	}
	parts := make([]string, len(d.values))
	for i, v := range d.values {
		parts[i] = value.GoExpr(v)
	}
	return "checks.Listed(" + strings.Join(parts, ", ") + ")"
}

func fieldsGoExpr(fields []Field) string {
	parts := make([]string, len(fields))
	for i, f := range fields {
		parts[i] = "checks.Field{Name: " + strconv.Quote(f.Name) + ", Domain: " + f.Domain.GoExpr() + "}"
	}
	return strings.Join(parts, ", ")
}

// listsValues reports whether GoExpr of d writes a value, so that the
// file holding it imports package value.
func (d Domain) listsValues() bool {
	if len(d.values) > 0 {
		return true
	}
	for _, p := range d.parts {
		if p.listsValues() {
			return true
		}
	}
	for _, f := range d.fields {
		if f.Domain.listsValues() {
			return true
		}
	}
	return false
}
