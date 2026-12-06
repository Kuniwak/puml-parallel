// Package protocol holds what the evaluator protocol (csdfbmc/protocol.py)
// fixes for every glue, to be answered alike by the glues written in Go:
// the Go glue (csdf/bmc/goglue, by csdf/bmc/compile) and the
// natural-language glue (csdf/bmc/nlglue). It depends on nothing, so the
// two share it without either depending on the other, and csdf/bmc/compile
// need not depend on the client csdf/glue.
package protocol

// WhyReadsAfterStep is why lint_function refuses a next-state function
// with a primed hole: it reads the values before the step and returns those
// after it (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue). The
// Python glues give it as csdfbmc.protocol.read_after_step does.
const WhyReadsAfterStep = "is a next-state function reading a value after the step, which it returns instead"
