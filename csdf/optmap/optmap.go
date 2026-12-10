// Package optmap converts between the two spellings of a map that holds
// nothing: nil, as Go code holds it, and {}, as a document writes it.
package optmap

import "maps"

// EmptyIfNil is a copy of m, an empty map for nil: a document writes {}
// for a map that holds nothing.
func EmptyIfNil[K comparable, V any](m map[K]V) map[K]V {
	out := make(map[K]V, len(m))
	maps.Copy(out, m)
	return out
}

// NilIfEmpty is a copy of m, nil for a map that holds nothing: the inverse
// of EmptyIfNil.
func NilIfEmpty[K comparable, V any](m map[K]V) map[K]V {
	if len(m) == 0 {
		return nil
	}
	return maps.Clone(m)
}
