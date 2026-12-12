package protocol

// Op is the request a line of the evaluator protocol makes, its field op
// (csdfbmc/protocol.py, docs/GLUE_CAPABILITIES.md).
type Op string

// The requests of the protocol.
const (
	OpHello           Op = "hello"
	OpGuard           Op = "guard"
	OpPost            Op = "post"
	OpTransform       Op = "transform"
	OpInputs          Op = "inputs"
	OpSymmetric       Op = "symmetric"
	OpModuleSymmetric Op = "module_symmetric"
	OpLint            Op = "lint"
	OpLintFunction    Op = "lint_function"
	OpBoundaries      Op = "boundaries"
	OpRender          Op = "render"
	OpLift            Op = "lift"
	OpChecks          Op = "checks"
	OpDecide          Op = "decide"
	OpApply           Op = "apply"
	OpGhosts          Op = "ghosts"
	OpInvariants      Op = "invariants"
	OpEmit            Op = "emit"
	OpDefine          Op = "define"
	OpDefs            Op = "defs"
	OpObligation      Op = "obligation"
)
