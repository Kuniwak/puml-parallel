package cli_test

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

func TestRunSpiedGivesTheCommandItsArgumentsEnvironmentAndInputAndKeepsWhatItWrites(t *testing.T) {
	// Setup: a command echoing its input and its arguments, and saying a variable.
	command := func(args []string, inout *cli.ProcInout) int {
		in, _ := io.ReadAll(inout.Stdin)
		fmt.Fprintf(inout.Stdout, "%s%s", in, strings.Join(args, " "))
		fmt.Fprint(inout.Stderr, inout.Env("V"))
		return 3
	}

	// Execute
	status, spy := cli.RunSpied(t.Context(), command, map[string]string{"V": "v"}, "in ", "a", "b")

	// Assert
	if status != 3 || spy.Stdout.String() != "in a b" || spy.Stderr.String() != "v" {
		t.Errorf("got %d, %q, %q; want 3, %q, %q", status, spy.Stdout.String(), spy.Stderr.String(), "in a b", "v")
	}

	// Teardown: nothing to undo.
}
