package guardjudge_test

import (
	"errors"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/driver/guardjudge"
)

func TestInvokeGivesTheModelTheTraceListAsATraceListTSV(t *testing.T) {
	// Setup: a model echoing its standard input as its failure.
	argv := []string{"sh", "-c", "cat >&2; exit 1", "sh"}

	// Execute
	_, err := guardjudge.Invoke(t.Context(), argv, nil, 3, []string{"a\"b.json", "c\td.json"})

	// Verify
	var invokeErr *guardjudge.InvokeError
	if !errors.As(err, &invokeErr) || !invokeErr.Failed {
		t.Fatalf("err = %v, want a failed *InvokeError", err)
	}
	if want := "path\n\"a\"\"b.json\"\n\"c\td.json\""; invokeErr.Why != want {
		t.Errorf("the list = %q, want %q", invokeErr.Why, want)
	}
}
