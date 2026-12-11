package protocol_test

import (
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/google/go-cmp/cmp"
)

func TestShellWordsSplitsBackIntoTheWordsGiven(t *testing.T) {
	words := []string{"python3", "-c", "import sys; print('x')", "", "a b", `it's`, "--k=v", `"\`}
	got, err := protocol.SplitCommand(protocol.ShellWords(words))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(words, got); diff != "" {
		t.Errorf("SplitCommand(ShellWords(words)) mismatch (-want +got):\n%s", diff)
	}
}

func TestShellQuoteLeavesASafeWordUnquoted(t *testing.T) {
	if got := protocol.ShellQuote("a/b-c_d.e=f:g@h,i+j"); got != "a/b-c_d.e=f:g@h,i+j" {
		t.Errorf("ShellQuote = %q", got)
	}
}
