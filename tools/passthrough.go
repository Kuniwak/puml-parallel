package tools

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/cli"
)

// RunPassthrough runs cmd on the streams of inout by run, such as
// (*exec.Cmd).Run, its exit status the tool's (ExitStatusError, with no
// message: the command has said what went wrong). A command that cannot be
// run is exit 2, its message cannotRun followed by why.
func RunPassthrough(cmd *exec.Cmd, inout *cli.ProcInout, run func(*exec.Cmd) error, cannotRun string) error {
	cmd.Stdin = inout.Stdin
	cmd.Stdout = inout.Stdout
	cmd.Stderr = inout.Stderr
	if err := run(cmd); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return &ExitStatusError{Status: exit.ExitCode()}
		}
		return &ExitStatusError{Status: 2, Message: fmt.Sprintf("%s: %v", cannotRun, err)}
	}
	return nil
}
