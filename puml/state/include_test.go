package state

import (
	"path/filepath"
	"testing"
)

func TestMainFileIncluderReadsTheMainFileRelativeToBaseAndAnIncludedOneRelativeToItself(t *testing.T) {
	base := filepath.Join("testdata", "include", "main")
	tests := map[string]struct {
		from, path, want string
	}{
		"an !include of the main file":    {from: "elsewhere/d.puml", path: "lib/more.puml", want: filepath.Join(base, "lib", "more.puml")},
		"an !include of an included file": {from: filepath.Join(base, "lib", "more.puml"), path: "deeper.puml", want: filepath.Join(base, "lib", "deeper.puml")},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			include := MainFileIncluder("elsewhere/d.puml", base)

			// Execute
			got, _, err := include(tt.from, tt.path)

			// Assert
			if err != nil || got != tt.want {
				t.Errorf("read %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestMapIncluderReadsAPathItHoldsByThatPath(t *testing.T) {
	// Setup
	include := MapIncluder(map[string]string{"lib/a.puml": "a --> b\n"})

	// Execute
	name, text, err := include("d.puml", "lib/a.puml")

	// Assert
	if err != nil || name != "lib/a.puml" || string(text) != "a --> b\n" {
		t.Errorf("read %q, %q, %v, want %q, %q", name, text, err, "lib/a.puml", "a --> b\n")
	}
}

func TestMapIncluderRefusesAPathItDoesNotHold(t *testing.T) {
	// Setup
	include := MapIncluder(map[string]string{"lib/a.puml": "a --> b\n"})

	// Execute
	_, _, err := include("d.puml", "lib/b.puml")

	// Assert
	if want := `no file "lib/b.puml" is given to !include`; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
