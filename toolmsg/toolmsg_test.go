package toolmsg

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

func TestMessage(t *testing.T) {
	wrapped := fmt.Errorf("coreio.Read: invalid JSON array: %w", errors.New("top-level value must be an array"))
	deep := fmt.Errorf("a: %w", fmt.Errorf("b: %w", errors.New("c")))

	tests := []struct {
		name  string
		err   error
		debug bool
		want  string
	}{
		{name: "nil", err: nil, debug: false, want: ""},
		{name: "nil debug", err: nil, debug: true, want: ""},
		{name: "single wrap, no debug, unwraps to leaf", err: wrapped, debug: false, want: "top-level value must be an array"},
		{name: "single wrap, debug, full chain", err: wrapped, debug: true, want: "coreio.Read: invalid JSON array: top-level value must be an array"},
		{name: "multi wrap, no debug, deepest", err: deep, debug: false, want: "c"},
		{name: "multi wrap, debug, full chain", err: deep, debug: true, want: "a: b: c"},
		{name: "unwrapped leaf, no debug", err: errors.New("plain"), debug: false, want: "plain"},
		{name: "unwrapped leaf, debug", err: errors.New("plain"), debug: true, want: "plain"},
		// An error that says it is written for the reader is where unwrapping
		// stops. Otherwise what it adds would be dropped on the way to the
		// terminal.
		{name: "a language no glue is given for, the options", err: fmt.Errorf("line 28: %w", &rendering.Error{Err: &gluelaunch.NoGlueError{Language: core.Language{Name: "python", Version: "2"}}}), debug: false, want: "the diagram records the language python 2, whose markers only its glue reads: give -evaluator or -evaluator-module, or install csdfglue-python"},
		{name: "a language no glue is given for, debug, the full chain and the options", err: fmt.Errorf("line 28: %w", &rendering.Error{Err: &gluelaunch.NoGlueError{Language: core.Language{Name: "python", Version: "2"}}}), debug: true, want: "line 28: the diagram records the language python 2, whose markers only its glue reads: give -evaluator or -evaluator-module, or install csdfglue-python"},
		{name: "stops at a UserFacing error", err: fmt.Errorf("outer: %w", &userFacingError{err: errors.New("inner")}), debug: false, want: "inner: and here is what to do"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Message(tt.err, tt.debug); got != tt.want {
				t.Errorf("Message(%v, %v) = %q, want %q", tt.err, tt.debug, got, tt.want)
			}
		})
	}
}

type userFacingError struct{ err error }

func (e *userFacingError) Error() string { return e.err.Error() + ": and here is what to do" }
func (e *userFacingError) Unwrap() error { return e.err }
func (e *userFacingError) UserFacing()   {}
