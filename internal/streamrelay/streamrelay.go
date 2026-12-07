// Package streamrelay gives a process's standard streams to a program that
// cannot read them itself but connects back over a socket, as a prover run
// in a process of its own does (csdf/bmc/isabelleglue).
package streamrelay

import (
	"errors"
	"io"
	"net"
	"os/exec"
)

// Serve copies stdin to conn, closing conn's writing side at the end of
// stdin, and conn to stdout until the peer closes it; it then closes conn.
func Serve(conn *net.TCPConn, stdin io.Reader, stdout io.Writer) {
	defer conn.Close()
	go func() {
		_, _ = io.Copy(conn, stdin)
		_ = conn.CloseWrite()
	}()
	_, _ = io.Copy(stdout, conn)
}

// ExitStatus is the exit status of a process that ended with err, as
// exec.Cmd.Wait gives it: its code for an exit error, 0 for none, and err
// itself for an error that is no exit.
func ExitStatus(err error) (int, error) {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	return 0, err
}
