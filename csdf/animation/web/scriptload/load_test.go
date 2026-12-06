package scriptload

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoad(t *testing.T) {
	other := errors.New("a.ts(1,7): error TS2322")
	tests := map[string]struct {
		err  error
		said []string
	}{
		"the scripts":                         {},
		"no tsc, saying what to do":           {err: ErrNoTsc, said: []string{"-tsc-cmd", "TypeScript", "release"}},
		"a tsc that fails, naming it and why": {err: other, said: []string{"-tsc-cmd", "TS2322"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			source := func() (fs.FS, error) {
				if tt.err != nil {
					return nil, tt.err
				}
				return fstest.MapFS{}, nil
			}

			// Execute
			_, err := Load(source)

			// Assert
			if (err != nil) != (tt.err != nil) || err != nil && !errors.Is(err, tt.err) {
				t.Fatalf("want an error wrapping %v, got %v", tt.err, err)
			}
			for _, word := range tt.said {
				if !strings.Contains(err.Error(), word) {
					t.Errorf("message %q; want %q said", err.Error(), word)
				}
			}
		})
	}
}
