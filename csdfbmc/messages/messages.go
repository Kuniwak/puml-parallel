// Package messages is messages.json: the texts the glues give alike, in
// every language a glue is written in, read by the Python glues
// (csdfbmc.protocol), by the Go glue (csdf/bmc/compile) and the Go
// natural-language glue (csdf/bmc/nlglue) through this package, and by the
// Lean glue (LeanGlue.Messages), as csdfbmc/constructs shares its tables.
package messages

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed messages.json
var messagesJSON []byte

// WhyReadsAfterStep is the why of lint_function refusing a next-state
// function with a primed hole: it reads the values before the step and
// returns those after it (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the
// glue).
var WhyReadsAfterStep = read("why_reads_after_step")

func read(key string) string {
	var texts map[string]string
	if err := json.Unmarshal(messagesJSON, &texts); err != nil {
		panic(fmt.Sprintf("messages: messages.json: %v", err))
	}
	text, ok := texts[key]
	if !ok {
		panic(fmt.Sprintf("messages: messages.json has no %q", key))
	}
	return text
}
