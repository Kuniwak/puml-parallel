//go:build !embedscripts

package scriptload

// Release is the Source a page takes its scripts from: compile, for a
// binary built without the embedscripts tag embeds none.
func Release(compile Source) Source { return compile }
