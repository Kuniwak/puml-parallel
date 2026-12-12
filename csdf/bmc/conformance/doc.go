// Package conformance is the conformance suite of the drivers of emitted
// models (docs/GLUE_PROTOCOL.md, Emitted models): models and the reports
// expected of them, which a driver's report of each must equal.
//
// Each case is a directory of testdata: diagram.json, the diagram with its
// markers lifted, as csdfpromote -format json prints it; checks.json, the
// checks data; args.json, the options of the exploration given to the
// driver, a JSON array of strings; report.json, the JSON report a model
// emitted of the case gives; and, for each language, a directory named after it holding the
// DEFS of that language (go/ the files of the package defs). A case whose
// diagram is of constructs, and of atoms the environment of its checks
// data declares, needs no DEFS but an empty one, and is the same model in
// every language.
package conformance
