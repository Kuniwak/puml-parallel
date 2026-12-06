//go:build embedscripts

package scriptload

import (
	"embed"
	"io/fs"
)

// The scripts internal/buildscripts writes; a release writes them before
// building with the embedscripts tag.
//
//go:embed embedded/*.js
var embedded embed.FS

// Embedded is the Source of the scripts embedded in the binary.
func Embedded() Source {
	return func() (fs.FS, error) { return fs.Sub(embedded, "embedded") }
}
