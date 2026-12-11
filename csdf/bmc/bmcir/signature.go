package bmcir

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"maps"
	"slices"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Signature is the SHA-256 of what d's checks may read of it: its channels
// with the types of their fields, and its states with their variables and
// the variables' types, never its transitions. A model and checks emitted
// of diagrams of one signature fit together.
func Signature(d *core.Diagram) string {
	h := sha256.New()
	part := func(s string) { writePart(h, s) }
	part("channels")
	for _, c := range slices.Sorted(maps.Keys(d.Channels)) {
		part(c)
		part(itoa(len(d.Channels[c])))
		for _, t := range d.Channels[c] {
			part(t.String())
		}
	}
	part("states")
	for _, s := range slices.Sorted(maps.Keys(d.Vars)) {
		part(s)
		part(itoa(len(d.Vars[s])))
		for _, v := range d.Vars[s] {
			part(v)
			part(d.Types[v].String())
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func itoa(n int) string {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(n))
	return string(b[:])
}

// writePart writes s after its length, so no two lists of parts write the
// same bytes.
func writePart(h hash.Hash, s string) {
	h.Write([]byte(itoa(len(s))))
	h.Write([]byte(s))
}
