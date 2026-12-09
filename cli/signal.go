package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Interruptible is ctx done also on SIGINT or SIGTERM, until stop: what a
// tool whose work reads its context derives of ProcInout.Context, so that
// a signal stops that work and the tool says why. A tool that does not
// keeps Go's default, which ends the process on either signal.
func Interruptible(ctx context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
}
