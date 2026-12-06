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

// Release is the Source a page takes its scripts from: those embedded in
// the binary, which a release built with the embedscripts tag carries.
func Release(Source) Source {
	return func() (fs.FS, error) { return fs.Sub(embedded, "embedded") }
}
