package cli

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

func TestInterruptibleIsDoneOnSIGINTUntilStopped(t *testing.T) {
	// Setup
	ctx, stop := Interruptible(t.Context())
	defer stop()

	// Execute
	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Fatal(err)
	}

	// Verify
	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the context is not done 10s after SIGINT")
	}
}

// childSleeps names, in a process of this test's binary, that it sleeps
// with the ProcInout of the process, reading not its context.
const childSleeps = "CSDF_CLI_CHILD_SLEEPS"

func TestARunOfAToolNotReadingItsContextStillEndsOnSIGINT(t *testing.T) {
	if os.Getenv(childSleeps) != "" {
		_, stop := NewProcInout()
		defer stop()
		os.Stdout.WriteString("ready\n")
		time.Sleep(30 * time.Second)
		return
	}
	// Setup
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestARunOfAToolNotReadingItsContextStillEndsOnSIGINT$")
	cmd.Env = append(os.Environ(), childSleeps+"=1")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 6)
	if _, err := out.Read(buf); err != nil {
		t.Fatal(err)
	}

	// Execute
	start := time.Now()
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	err = cmd.Wait()

	// Verify
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("the run ended with %v; want it ended by SIGINT", err)
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || !status.Signaled() || status.Signal() != syscall.SIGINT || time.Since(start) > 20*time.Second {
		t.Errorf("the run ended with %v after %v; want it killed by SIGINT at once", err, time.Since(start))
	}
}
