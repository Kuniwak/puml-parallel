//go:build embedscripts

package scriptload

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
)

// The scripts internal/buildscripts writes, under the digest of their
// sources; a release writes them before building with the embedscripts tag.
//
//go:embed embedded/*/*.js
var embedded embed.FS

// Release is the Source a page takes its scripts from: those of sources
// embedded in the binary, which a release built with the embedscripts tag
// carries.
func Release(sources []fs.FS, _ Source) Source {
	return func() (fs.FS, error) {
		digest, err := SourcesDigest(sources...)
		if err != nil {
			return nil, fmt.Errorf("scriptload.Release: %w", err)
		}
		dir := path.Join("embedded", digest)
		if _, err := fs.Stat(embedded, dir); err != nil {
			return nil, fmt.Errorf("scriptload.Release: this binary embeds no scripts of these sources: %w", err)
		}
		return fs.Sub(embedded, dir)
	}
}
