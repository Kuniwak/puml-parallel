// Package gluecommon holds what the glues written in Go answer alike: the
// Go glue (csdf/bmc/goglue, by csdf/bmc/compile) and the natural-language
// glue (csdf/bmc/nlglue). It depends on nothing of either, so neither glue
// depends on the other.
package gluecommon

// WhyReadsAfterStep is why lint_function refuses a next-state function
// with a primed hole: it reads the values before the step and returns those
// after it (docs/NEXT_STATE_FUNCTIONS.md, Delegated to the glue). The
// Python glues give it as csdfbmc.protocol.read_after_step does.
const WhyReadsAfterStep = "is a next-state function reading a value after the step, which it returns instead"
