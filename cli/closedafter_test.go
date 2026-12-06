package cli

import (
	"errors"
	"syscall"
	"testing"
)

func TestClosedAfterTakesNWritesThenSaysThePipeIsClosed(t *testing.T) {
	// Setup
	w := &ClosedAfter{N: 2}

	// Execute
	var errs []error
	for range 3 {
		_, err := w.Write([]byte("x"))
		errs = append(errs, err)
	}

	// Assert
	if errs[0] != nil || errs[1] != nil || !errors.Is(errs[2], syscall.EPIPE) {
		t.Errorf("want two writes then EPIPE, got %v", errs)
	}
}
