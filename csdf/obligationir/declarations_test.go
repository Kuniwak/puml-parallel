package obligationir_test

import (
	"io"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/obligationir"
)

func TestWriteDeclarationsShouldWriteTheBuiltinsTheDeclarationsAndTheLemmasInOrder(t *testing.T) {
	// setup
	var w strings.Builder
	ds := []obligationir.Declaration{{Kind: obligationir.KindState, Name: "s0"}}
	writeBuiltins := func(w io.Writer, b obligationir.Builtins) error {
		_, err := io.WriteString(w, "builtins "+strings.Join(b.States, ",")+"\n")
		return err
	}
	declare := func(w io.Writer) { io.WriteString(w, "declarations\n") }
	writeLemmas := func(w io.Writer, b obligationir.Builtins) error {
		_, err := io.WriteString(w, "lemmas "+strings.Join(b.States, ",")+"\n")
		return err
	}

	// execute
	err := obligationir.WriteDeclarations(&w, ds, writeBuiltins, declare, writeLemmas)

	// assert
	if err != nil {
		t.Fatal(err)
	}
	want := "builtins s0\ndeclarations\nlemmas s0\n"
	if got := w.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
