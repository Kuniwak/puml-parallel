//go:build !embedengine

package engineload

// Release is build, for a binary built without the embedengine tag embeds
// no engine.
func Release(build Source) Source { return build }
