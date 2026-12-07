// Package csdfbmc holds the Python bounded model checker of the same name,
// embedded so that a binary can write it out and run it (Sources, Files,
// Materialize, ModuleCommand), and the Go side that launches its glues: the
// glues a release bundles (BundledGlue), the commands a glue is run as
// (GlueCommand, Command, Interpreter), and the sessions the tools open with
// one (StartGlue, Spelling, Rendering, LintGlue, Composing, Rewrite). The Go
// test next to this file runs the Python tests and the worked example when a
// python3 is on the PATH, so that `go test ./...` covers them too.
package csdfbmc
