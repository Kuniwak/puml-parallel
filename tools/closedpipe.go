package tools

import (
	"errors"
	"syscall"
)

// QuietOnClosedPipe is nil when err is a write to a closed pipe, as when the
// reader of the output, such as head, has read all it wants; else err. A
// tool streaming its output ignores SIGPIPE in its main (signal.Ignore) so
// that such a write fails with EPIPE instead of killing it.
func QuietOnClosedPipe(err error) error {
	if errors.Is(err, syscall.EPIPE) {
		return nil
	}
	return err
}
