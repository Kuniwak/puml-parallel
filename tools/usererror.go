package tools

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// UserFacing is implemented by an error whose own message is the one to show.
// It is usererr.UserFacing under the name this layer has always called it.
type UserFacing = usererr.UserFacing

// UserFacingError formats err for end-user display. With debug it returns the
// full wrapped chain (err.Error()); otherwise it unwraps to the deepest error
// that is either the last one or a UserFacing one, and returns its message,
// hiding internal package-qualified context. A nil error yields the empty
// string.
func UserFacingError(err error, debug bool) string {
	if err == nil {
		return ""
	}
	if debug {
		return err.Error()
	}
	return withGlueAdvice(withPromotionAdvice(usererr.Message(err), err), err)
}

// withPromotionAdvice names the tool that expands a promotion. csdf reports the
// fact - the source still holds directives - and which command to run is this
// layer's to know.
func withPromotionAdvice(message string, err error) string {
	var hinted *csdf.PromotionHintError
	if errors.As(err, &hinted) {
		return fmt.Sprintf("%s; expand it first: csdfparse x.puml | csdfinclude | csdfpromote", message)
	}
	return message
}

// withGlueAdvice names the language a diagram records and the options that
// give its glue, to a tool that composed it without one.
func withGlueAdvice(message string, err error) string {
	var advised *GlueAdviceError
	if errors.As(err, &advised) {
		return fmt.Sprintf("%s; the diagram records the language %s %s, whose markers only its glue reads: %s", message, advised.Language.Name, advised.Language.Version, giveAGlue)
	}
	return message
}
