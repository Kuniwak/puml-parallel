// Package quoted writes names each as a Go string literal, as an error or
// generated Go source names them.
package quoted

import "fmt"

// Each is ss, each as a Go string literal, in order.
func Each(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}
