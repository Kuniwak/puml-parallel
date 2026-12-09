package coreio_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
)

func TestReadBytesReadsAPlantUMLPNG(t *testing.T) {
	// Arrange
	bs, err := os.ReadFile("../../examples/csdfparallel/client.png")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	// Act
	d, err := coreio.ReadBytes("test.puml", bytes.NewReader(bs), coreio.NoLift)

	// Assert
	if err != nil {
		t.Fatalf("coreio.ReadBytes(, coreio.NoLift) error = %v", err)
	}
	if len(d.States) == 0 {
		t.Fatal("coreio.ReadBytes(, coreio.NoLift) gave a diagram without states")
	}
}
