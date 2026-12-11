// Package framedhash writes lists of parts to a hash, each part after its
// length, so no two lists write the same bytes.
package framedhash

import (
	"encoding/binary"
	"hash"
)

// Write writes each of parts to h after its length, 8 bytes big-endian.
func Write(h hash.Hash, parts ...string) {
	for _, p := range parts {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(p)))
		h.Write(n[:])
		h.Write([]byte(p))
	}
}
