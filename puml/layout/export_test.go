package layout

// These are the layout's own measures and a test helper of its own, shown
// to its external tests: those tests use layoutcheck, which imports this
// package, so they cannot be in it.
var (
	Bounds   = bounds
	OnBorder = onBorder
)

const (
	LoopReach = loopReach
	FirstLine = firstLine
	Margin    = margin
)
