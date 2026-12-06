package tsctest

import (
	"os"
	"testing"
)

func TestCmdIsTheTscOfTheWorkTree(t *testing.T) {
	// Execute
	cmd := Cmd(t)

	// Assert
	if _, err := os.Stat(cmd[0]); len(cmd) != 1 || err != nil {
		t.Errorf("Cmd = %q, want the tsc npm ci installs: %v", cmd, err)
	}
}
