//go:build !embedscripts

package scriptload

import "io/fs"

// Release is the Source a page takes the scripts of sources from: compile,
// for a binary built without the embedscripts tag embeds none.
func Release(_ []fs.FS, compile Source) Source { return compile }
