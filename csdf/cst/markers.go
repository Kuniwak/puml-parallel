package cst

// The markers opening the comment line of a directive (docs/DIRECTIVES.md,
// docs/REPRESENTATIONS.md).
const (
	IgnoreBeginMarker     = "CSDF-IGNORE-BEGIN"
	IgnoreEndMarker       = "CSDF-IGNORE-END"
	ObserveMarker         = "CSDF-OBSERVE"
	InputsMarker          = "CSDF-INPUTS"
	PostModeMarker        = "CSDF-POST-MODE"
	LanguageMarker        = "CSDF-LANGUAGE"
	UnchangedMarker       = "CSDF-HINT-UNCHANGED"
	CopiesMarker          = "CSDF-HINT-COPIES"
	ReadsMarker           = "CSDF-HINT-READS"
	LintDisableMarker     = "CSDF-LINT-DISABLE"
	RepresentationsMarker = "CSDF-REPRESENTATIONS"
)

// PostModeLine is the CSDF-POST-MODE line recording mode, of the
// representation representation, "" for the diagram's own
// (docs/DIRECTIVES.md, docs/REPRESENTATIONS.md): the one spelling every
// tool writing or naming the line uses.
func PostModeLine(representation, mode string) string {
	if representation == "" {
		return "' " + PostModeMarker + " " + mode
	}
	return "' " + PostModeMarker + " " + representation + " " + mode
}
