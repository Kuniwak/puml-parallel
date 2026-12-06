package glue_test

import (
	"bufio"
	"fmt"
	"io"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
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
	c, err := glue.StartServing(echoLint)
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	why, err := c.Lint(wire(t, "x > 0"), "guard")

	// Assert
	if err != nil || why != "echoed" || c.Language() != "echo" {
		t.Errorf("got %q, %v of the language %q; want echoed of echo", why, err, c.Language())
	}
	if err := c.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}
