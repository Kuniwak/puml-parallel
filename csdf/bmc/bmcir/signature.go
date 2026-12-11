package bmcir

import (
	"maps"
	"slices"
	"sort"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/framedhash"
)

// Signature is the SHA-256 of what d's checks may read of it: its channels
// with the types of their fields, and its states with their variables and
// the variables' types, never its transitions. A model and checks emitted
// of diagrams of one signature fit together.
func Signature(d *core.Diagram) string {
	var parts []string
	part := func(s string) { parts = append(parts, s) }
	part("channels")
	for _, c := range channels(d) {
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
	return framedhash.SHA256Hex(parts...)
}

// channels are the channels of d, sorted: those its notes declare and
// those its edges are on, tau aside.
func channels(d *core.Diagram) []string {
	cs := slices.Collect(maps.Keys(d.Channels))
	for _, e := range d.Edges {
		if c := e.Event.Channel; c != core.Tau && !slices.Contains(cs, c) {
			cs = append(cs, c)
		}
	}
	sort.Strings(cs)
	return cs
}
