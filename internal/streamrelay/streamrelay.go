// Package streamrelay gives a process's standard streams to a program that
// cannot read them itself but connects back over a socket, as a prover run
// in a process of its own does (csdf/bmc/isabelleglue).
package streamrelay

import (
	"errors"
	"io"
	"net"
	"os/exec"
	"strconv"
)

// Run starts cmd with variable set to the port of 127.0.0.1 it listens on,
// for the program cmd runs to connect back to, and Serves stdin and stdout
// over that connection. Its result is cmd's exit status (ExitStatus), and
// whether the program connected before it ended: a caller says what the
// program wrote elsewhere only when it did not. cmd.Env, which the
// variable is added to, is the whole environment the program runs in.
func Run(cmd *exec.Cmd, variable string, stdin io.Reader, stdout io.Writer) (int, bool, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, false, err
	}
	defer listener.Close()
	cmd.Env = append(cmd.Env, variable+"="+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))
	if err := cmd.Start(); err != nil {
		return 0, false, err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	type accept struct {
		conn net.Conn
		err  error
	}
	accepted := make(chan accept, 1)
	go func() {
		conn, err := listener.Accept()
		accepted <- accept{conn, err}
	}()
	var a accept
	select {
	case a = <-accepted:
	case err := <-exited:
		// The program may have connected before it ended, its connection
		// waiting to be accepted: a knock comes after it, so Accept takes
		// it if so, and the knock otherwise.
		knock, kerr := Knock(listener)
		if kerr != nil {
			_ = listener.Close()
			<-accepted
			return 0, false, kerr
		}
		defer knock.Close()
		a = <-accepted
		if a.err == nil && Knocked(a.conn, knock) {
			_ = a.conn.Close()
			a.err = errNoConnection
		}
		exited <- err
	}
	if a.err != nil {
		status, err := ExitStatus(<-exited)
		return status, false, err
	}
	Serve(a.conn.(*net.TCPConn), stdin, stdout)
	status, err := ExitStatus(<-exited)
	return status, true, err
}

// errNoConnection is that the program ended without connecting.
var errNoConnection = errors.New("the program did not connect")

// Knock connects to l, so that an Accept on l returns: with a connection
// that came before the knock, waiting to be accepted, as the connections
// waiting on a listener are accepted in the order they came, or with the
// knock itself, which Knocked tells apart.
func Knock(l net.Listener) (net.Conn, error) {
	return net.Dial(l.Addr().Network(), l.Addr().String())
}

// Knocked reports whether conn, accepted on a listener, is knock.
func Knocked(conn, knock net.Conn) bool {
	return conn.RemoteAddr().String() == knock.LocalAddr().String()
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
