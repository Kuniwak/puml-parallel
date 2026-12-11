// Package framedhash writes lists of parts to a hash, each part after its
// length, so no two lists write the same bytes.
package framedhash

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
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

// SHA256Hex is the SHA-256 of parts written by Write, in hexadecimal.
func SHA256Hex(parts ...string) string {
	h := sha256.New()
	Write(h, parts...)
	return hex.EncodeToString(h.Sum(nil))
}
