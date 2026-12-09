package streamrelay_test

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/streamrelay"
)

func TestServeCopiesTheStreamsAndClosesWritingAtTheEndOfInput(t *testing.T) {
	// Setup: a peer that echoes what it reads until the end of it.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := net.Dial("tcp", listener.Addr().String())
		if err != nil {
			return
		}
		_, _ = io.Copy(conn, conn)
		_ = conn.Close()
	}()
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer

	// Execute
	streamrelay.Serve(conn.(*net.TCPConn), strings.NewReader("a\nb\n"), &out)

	// Assert
	if out.String() != "a\nb\n" {
		t.Errorf("got %q; want the input echoed", out.String())
	}

	// Teardown
	_ = listener.Close()
}

func TestExitStatusIsTheCodeOfAnExitErrorAndAnyOtherErrorItself(t *testing.T) {
	// Setup
	exited := exec.Command("sh", "-c", "exit 3").Run()
	other := errors.New("cannot start")
	cases := map[string]struct {
		err        error
		wantStatus int
		wantErr    error
	}{
		"success":       {nil, 0, nil},
		"an exit error": {exited, 3, nil},
		"another error": {other, 0, other},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Execute
			status, err := streamrelay.ExitStatus(c.err)

			// Assert
			if status != c.wantStatus || !errors.Is(err, c.wantErr) {
				t.Errorf("got %d, %v; want %d, %v", status, err, c.wantStatus, c.wantErr)
			}

			// Teardown: nothing to undo.
		})
	}
}

func TestAKnockIsAcceptedAfterAConnectionThatCameBeforeIt(t *testing.T) {
	// Setup
	cases := map[string]struct {
		connectFirst bool
		wantKnock    bool
	}{
		"a connection came first": {true, false},
		"none came":               {false, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			if c.connectFirst {
				first, err := net.Dial("tcp", listener.Addr().String())
				if err != nil {
					t.Fatal(err)
				}
				_ = first.Close()
			}

			// Execute
			knock, err := streamrelay.Knock(listener)
			if err != nil {
				t.Fatal(err)
			}
			defer knock.Close()
			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()

			// Assert
			if got := streamrelay.Knocked(conn, knock); got != c.wantKnock {
				t.Errorf("Knocked = %v; want %v", got, c.wantKnock)
			}
		})
	}
}
