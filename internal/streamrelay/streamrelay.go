// Package streamrelay gives a process's standard streams to a program that
// cannot read them itself but connects back over a socket, as a prover run
// in a process of its own does (csdf/bmc/isabelleglue).
package streamrelay

import (
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
)

// Run starts cmd with variable set to the port of 127.0.0.1 it listens on,
// for the program cmd runs to connect back to, and Serves stdin and stdout
// over that connection. Its result is cmd's exit status (ExitStatus), and
// whether the program connected before it ended: a caller says what the
// program wrote elsewhere only when it did not. The environment of cmd is
// the process's when cmd.Env is nil.
func Run(cmd *exec.Cmd, variable string, stdin io.Reader, stdout io.Writer) (int, bool, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, false, err
	}
	defer listener.Close()
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Env = append(cmd.Env, variable+"="+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))
	if err := cmd.Start(); err != nil {
		return 0, false, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	accepted := make(chan net.Conn, 1)
	go func() {
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn
		}
	}()
	select {
	case conn := <-accepted:
		Serve(conn.(*net.TCPConn), stdin, stdout)
		status, err := ExitStatus(<-exited)
		return status, true, err
	case err := <-exited:
		status, err := ExitStatus(err)
		return status, false, err
	}
}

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
