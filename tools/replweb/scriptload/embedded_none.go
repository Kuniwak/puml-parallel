//go:build !embedscripts

package scriptload

// Embedded is the Source of the scripts embedded in the binary, or nil: a
// binary built without the embedscripts tag embeds none.
func Embedded() Source { return nil }
