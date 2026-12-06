package goglue

import (
	"strings"
	"testing"
)

func TestNewBuilderRefusesADirectoryAsDEFS(t *testing.T) {
	// Setup
	dir := t.TempDir()

	// Execute
	_, err := NewBuilder([]string{dir}, "go", t.TempDir(), nil)

	// Assert
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Errorf("err = %v, want a directory refused", err)
	}
}
