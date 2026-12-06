package scriptload

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func sourceOf(name string) Source {
	return func() (fs.FS, error) { return fstest.MapFS{name: {}}, nil }
}

func TestChoose(t *testing.T) {
	tests := map[string]struct {
		embedded Source
		want     string
	}{
		"the embedded scripts":          {embedded: sourceOf("embedded"), want: "embedded"},
		"a build without them embedded": {want: "compiled"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			scripts, err := Choose(tt.embedded, sourceOf("compiled"))()

			if err != nil {
				t.Fatal(err)
			}
			if _, err := fs.Stat(scripts, tt.want); err != nil {
				t.Errorf("did not choose %q: %v", tt.want, err)
			}
		})
	}
}
