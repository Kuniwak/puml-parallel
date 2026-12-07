package scripttest

import (
	"io/fs"
	"testing"
)

func TestScriptsHoldsAScriptOfEachName(t *testing.T) {
	// Execute
	scripts, err := Scripts([]string{"a.js", "b.js"})()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.js", "b.js"} {
		if got, err := fs.ReadFile(scripts, name); err != nil || string(got) != "// "+name+"\n" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}
