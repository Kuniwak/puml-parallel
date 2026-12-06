// Package quoted writes names each as a Go string literal, as an error or
// generated Go source names them.
package quoted

import (
	"fmt"
	"strings"
)

// Each is ss, each as a Go string literal, in order.
func Each(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

// List is ss, each as a Go string literal, joined by ", ".
func List(ss []string) string {
	return strings.Join(Each(ss), ", ")
}
