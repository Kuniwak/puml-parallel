package explore

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/google/go-cmp/cmp"
)

func TestSymmetryAnnotatedAnnotatesWhatARenamingReads(t *testing.T) {
	// Setup
	raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	out, err := SymmetryAnnotated(bytes.NewReader(raw), memberChecks(true), &fakeSide{}, symmetric)

	// Verify
	if err != nil {
		t.Fatal(err)
	}
	got, err := diagramOf(t, out).Symmetry()
	if err != nil {
		t.Fatal(err)
	}
	want := &core.Symmetry{Groups: [][]string{{"m1", "m2"}}, Names: []string{"members", "会員ID"}, Fields: []string{}, Maps: []string{"members"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("symmetry (-want +got):\n%s", diff)
	}
}

func TestSymmetryAnnotatedRefusesWhatTellsTheIDsApart(t *testing.T) {
	// Setup
	raw, err := os.ReadFile(filepath.Join("testdata", "MEMBERS.json"))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = SymmetryAnnotated(bytes.NewReader(raw), memberChecks(false), &fakeSide{}, symmetric)

	// Verify
	if err == nil || !strings.Contains(err.Error(), "--symmetry needs the checks module to declare SYMMETRIC") {
		t.Errorf("want the refusal of no SYMMETRIC, got %v", err)
	}
}
