//go:build !windows

package tools

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/google/go-cmp/cmp"
)

func TestRunPassthrough(t *testing.T) {
	testCases := map[string]struct {
		Command string
		Args    []string
		Want    error
		Stdout  string
	}{
		"a command that succeeds, on the tool's streams":   {Command: "sh", Args: []string{"-c", "cat"}, Stdout: "in"},
		"a command that fails, its exit status the tool's": {Command: "sh", Args: []string{"-c", "exit 3"}, Want: &ExitStatusError{Status: 3}},
		"a command that cannot be run, exit 2": {
			Command: "/no/such/command",
			Want:    &ExitStatusError{Status: 2, Message: "cannot run it: fork/exec /no/such/command: no such file or directory"},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader("in")
			cmd := exec.Command(tc.Command, tc.Args...)

			// Execute
			err := RunPassthrough(cmd, spy.New(t.Context()), (*exec.Cmd).Run, "cannot run it")

			// Assert
			if diff := cmp.Diff(tc.Want, err); diff != "" {
				t.Error(diff)
			}
			if got := spy.Stdout.String(); got != tc.Stdout {
				t.Errorf("stdout = %q, want %q", got, tc.Stdout)
			}
		})
	}
}
