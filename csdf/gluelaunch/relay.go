package gluelaunch

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// RunRelayingSignals runs cmd and passes each signal of signals on to it
// until it ends: the checker stops on SIGINT or SIGTERM with the report of
// what it found, which a launcher killed in its place would never wait for.
func RunRelayingSignals(cmd *exec.Cmd, signals <-chan os.Signal) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for {
		select {
		case err := <-done:
			return err
		case s := <-signals:
			// Windows cannot send a signal to a process; ^C reaches the
			// checker from the console there.
			_ = cmd.Process.Signal(s)
		}
	}
}

// RunRelayingInterrupts runs cmd passing on to it each SIGINT or SIGTERM
// this process gets (RunRelayingSignals).
func RunRelayingInterrupts(cmd *exec.Cmd) error {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	return RunRelayingSignals(cmd, signals)
}
