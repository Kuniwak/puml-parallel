package protocol_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// echoLint serves a glue of the language echo answering hello and lint,
// saying the text of every atom is not of its language.
func echoLint(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		if sc.Text() == `{"op":"hello","protocol":3}` {
			fmt.Fprintln(out, `{"language": "echo", "protocol": 3, "supports": ["lint"]}`)
			continue
		}
		fmt.Fprintln(out, `{"ok": false, "why": "echoed"}`)
	}
	return sc.Err()
}

func TestStartServingAsksAGlueServedInThisProcess(t *testing.T) {
	// Setup
	c, err := protocol.StartServing(echoLint)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	why, err := c.Lint(wire(t, "x > 0"), "guard")

	// Assert
	if err != nil || why != "echoed" || c.Language() != "echo" {
		t.Errorf("got %q, %v of the language %q; want echoed of echo", why, err, c.Language())
	}
}

func TestCloseGivesWhatTheServedGlueFailedWith(t *testing.T) {
	// Setup
	failing := func(in io.Reader, out io.Writer) error {
		bufio.NewReader(in).ReadString('\n')
		fmt.Fprintln(out, `{"language": "x", "protocol": 3}`)
		return errors.New("broken")
	}
	c, err := protocol.StartServing(failing)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	err = c.Close()

	// Assert
	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("Close: %v; want broken", err)
	}
}
