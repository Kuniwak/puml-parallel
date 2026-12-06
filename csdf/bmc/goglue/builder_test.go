package goglue

import (
	"strings"
	"testing"
)

func TestCheckDEFSRefusesADirectory(t *testing.T) {
	// Setup
	dir := t.TempDir()

	// Execute
	err := CheckDEFS([]string{dir})

	// Assert
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Errorf("err = %v, want a directory refused", err)
	}
}
