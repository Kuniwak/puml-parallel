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
