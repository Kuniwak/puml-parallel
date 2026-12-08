// Package csdfbmc holds the Python bounded model checker of the same name,
// embedded so that a binary can write it out and run it (Sources, Files,
// Materialize, ModuleArgs). The Go test next to this file runs the Python
// tests and the worked example when a python3 is on the PATH, so that
// `go test ./...` covers them too.
package csdfbmc
