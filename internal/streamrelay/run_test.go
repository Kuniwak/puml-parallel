package streamrelay_test

import (
	"bytes"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/internal/streamrelay"
)

// peerVariable makes the test binary a peer: "echo" connects back on the
// port of $PORT and echoes, exiting 4; "say" connects back, writes a line
// and exits 6 at once; "exit" exits 5 without connecting.
const peerVariable = "STREAMRELAY_TEST_PEER"

func TestMain(m *testing.M) {
	switch os.Getenv(peerVariable) {
	case "echo":
		conn, err := net.Dial("tcp", "127.0.0.1:"+os.Getenv("PORT"))
		if err != nil {
			os.Exit(1)
		}
		_, _ = io.Copy(conn, conn)
		_ = conn.Close()
		os.Exit(4)
	case "say":
		conn, err := net.Dial("tcp", "127.0.0.1:"+os.Getenv("PORT"))
		if err != nil {
			os.Exit(1)
		}
		_, _ = conn.Write([]byte("said\n"))
		os.Exit(6)
	case "exit":
		os.Exit(5)
	}
	os.Exit(m.Run())
}

func TestRunRelaysTheStreamsOfAPeerConnectingBackOrSaysItDidNot(t *testing.T) {
	// Setup
	cases := map[string]struct {
		peer          string
		wantStatus    int
		wantConnected bool
		wantOut       string
	}{
		"a peer connecting back":                           {"echo", 4, true, "a\nb\n"},
		"a peer exiting first":                             {"exit", 5, false, ""},
		"a peer exiting once it has connected and written": {"say", 6, true, "said\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			for range 50 {
				cmd := exec.Command(os.Args[0])
				cmd.Env = append(os.Environ(), peerVariable+"="+c.peer)
				var out bytes.Buffer

				// Execute
				status, connected, err := streamrelay.Run(cmd, "PORT", strings.NewReader("a\nb\n"), &out)

				// Assert
				if err != nil || status != c.wantStatus || connected != c.wantConnected || out.String() != c.wantOut {
					t.Errorf("got %d, %v, %q, %v; want %d, %v, %q, nil", status, connected, out.String(), err, c.wantStatus, c.wantConnected, c.wantOut)
				}
			}

			// Teardown: nothing to undo; the peer has exited.
		})
	}
}
