// Package toolmsg writes an error as a tool of this suite shows it to its
// user, on the command line or in a page.
package toolmsg

import (
	"errors"
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// Message formats err for end-user display. With debug it returns the
// full wrapped chain (err.Error()); otherwise it unwraps to the deepest error
// that is either the last one or a UserFacing one, and returns its message,
// hiding internal package-qualified context. A nil error yields the empty
// string.
func Message(err error, debug bool) string {
	if err == nil {
		return ""
	}
	if debug {
		return err.Error()
	}
	return withPromotionAdvice(usererr.Message(err), err)
}

// withPromotionAdvice names the tool that expands a promotion. csdf reports the
// fact - the source still holds directives - and which command to run is this
// package's to know, below every way a tool shows it: a command line or a
// page.
func withPromotionAdvice(message string, err error) string {
	var hinted *csdf.PromotionHintError
	if errors.As(err, &hinted) {
		return fmt.Sprintf("%s; expand it first: csdfpromote x.puml", message)
	}
	return message
}
