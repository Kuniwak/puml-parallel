package bmcir

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/framedhash"
)

// Signature is the SHA-256 of what d's checks may read of it: its channels
// with the types of their fields, and its states with their variables and
// the variables' types, never its transitions. A model and checks emitted
// of diagrams of one signature fit together.
func Signature(d *core.Diagram) string {
	h := sha256.New()
	part := func(s string) { framedhash.Write(h, s) }
	part("channels")
	for _, c := range slices.Sorted(maps.Keys(d.Channels)) {
		part(c)
		part(strconv.Itoa(len(d.Channels[c])))
		for _, t := range d.Channels[c] {
			part(t.String())
		}
	}
	part("states")
	for _, s := range slices.Sorted(maps.Keys(d.Vars)) {
		part(s)
		part(strconv.Itoa(len(d.Vars[s])))
		for _, v := range d.Vars[s] {
			part(v)
			part(d.Types[v].String())
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
