package cli

import "strings"

// RunSpied runs command with args, the environment env and the input stdin,
// for a test: its result is the command's exit status and the spy holding
// what it wrote.
func RunSpied(command CommandFunc, env map[string]string, stdin string, args ...string) (int, *ProcInoutSpy) {
	spy := SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	spy.Env = env
	return command(args, spy.New()), spy
}
