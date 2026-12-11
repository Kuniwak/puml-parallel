package model

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// GoNames is a Go expression of the slice ss, nil of nil: how generated
// code writes names as code (value.GoStrings writes none as an empty
// slice).
func GoNames(ss []string) string {
	if ss == nil {
		return "nil"
	}
	return value.GoStrings(ss)
}

// GoTyped is a Go expression of ts, of this package imported as model,
// nil of none.
func GoTyped(ts []Typed) string {
	if len(ts) == 0 {
		return "nil"
	}
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = fmt.Sprintf("{Name: %q, Type: %q}", t.Name, t.Type)
	}
	return "[]model.Typed{" + strings.Join(parts, ", ") + "}"
}

// GoFields is a Go expression of fs, of this package imported as model,
// nil of none.
func GoFields(fs []Field) string {
	if len(fs) == 0 {
		return "nil"
	}
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = fmt.Sprintf("{Name: %q, Send: %t}", f.Name, f.Send)
	}
	return "[]model.Field{" + strings.Join(parts, ", ") + "}"
}

// GoEdge is a Go expression of e, of this package imported as model.
func GoEdge(e Edge) string {
	return fmt.Sprintf("model.Edge{Channel: %q, Fields: %s, SelfLoop: %t, ReadOrWritten: %s, Written: %s, Ghosts: %s}",
		e.Channel, GoFields(e.Fields), e.SelfLoop, GoNames(e.ReadOrWritten), GoNames(e.Written), GoNames(e.Ghosts))
}

// GoRemoved is a Go expression of the variables each pass removed
// (Labels.Removed), nil of nil.
func GoRemoved(removed map[string][]string) string {
	if removed == nil {
		return "nil"
	}
	var parts []string
	for _, pass := range slices.Sorted(maps.Keys(removed)) {
		parts = append(parts, fmt.Sprintf("%q: %s", pass, GoNames(removed[pass])))
	}
	return "map[string][]string{" + strings.Join(parts, ", ") + "}"
}

// GoSeen is a Go expression of what a clause sees of an instance at each
// local state (value.Seen).
func GoSeen(seen map[string]value.Seen) string {
	var parts []string
	for _, st := range slices.Sorted(maps.Keys(seen)) {
		sn := seen[st]
		fields := "nil"
		if sn.Fields != nil {
			var fs []string
			for _, f := range slices.Sorted(maps.Keys(sn.Fields)) {
				fs = append(fs, fmt.Sprintf("%q: %t", f, sn.Fields[f]))
			}
			fields = "map[string]bool{" + strings.Join(fs, ", ") + "}"
		}
		parts = append(parts, fmt.Sprintf("%q: {Fields: %s, At: %s, Views: %s}", st, fields, GoNames(sn.At), GoNames(sn.Views)))
	}
	return "map[string]value.Seen{" + strings.Join(parts, ", ") + "}"
}

// GoIndependence is a Go expression of the independence in.
func GoIndependence(in core.Independence) string {
	var states []string
	for _, st := range slices.Sorted(maps.Keys(in)) {
		var ms []string
		for _, m := range slices.Sorted(maps.Keys(in[st])) {
			var es []string
			for _, e := range slices.Sorted(maps.Keys(in[st][m])) {
				es = append(es, fmt.Sprintf("%d: %q", e, in[st][m][e]))
			}
			ms = append(ms, fmt.Sprintf("%q: {%s}", m, strings.Join(es, ", ")))
		}
		states = append(states, fmt.Sprintf("%q: {%s}", st, strings.Join(ms, ", ")))
	}
	return "core.Independence{" + strings.Join(states, ", ") + "}"
}

// GoSymmetry is a Go expression of the symmetry a pass annotates a
// diagram with, a *core.Symmetry.
func GoSymmetry(s core.Symmetry) string {
	groups := make([]string, len(s.Groups))
	for i, g := range s.Groups {
		groups[i] = strings.TrimPrefix(GoNames(g), "[]string")
	}
	return fmt.Sprintf("&core.Symmetry{Groups: [][]string{%s}, Names: %s, Fields: %s, Maps: %s}",
		strings.Join(groups, ", "), GoNames(s.Names), GoNames(s.Fields), GoNames(s.Maps))
}
