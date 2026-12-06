package eventlist

import "github.com/Kuniwak/puml-parallel/v14/csdf/core"

// Query is what Entries lists of diagrams: their channels, or with Fields
// their events, of every diagram, or with OnlyCommon those all of them
// share.
type Query struct {
	OnlyCommon bool
	Fields     bool
}

// Entries are what q lists of diagrams, sorted, an event by its label.
func Entries(diagrams []*core.Diagram, q Query) []string {
	if !q.Fields {
		if q.OnlyCommon {
			return core.CommonChannels(diagrams)
		}
		return core.AllChannels(diagrams)
	}
	var events []core.Event
	if q.OnlyCommon {
		events = core.CommonEvents(diagrams)
	} else {
		events = core.AllEvents(diagrams)
	}
	entries := make([]string, len(events))
	for i, e := range events {
		entries[i] = e.Label()
	}
	return entries
}
