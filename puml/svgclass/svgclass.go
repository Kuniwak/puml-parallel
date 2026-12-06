// Package svgclass names the classes PlantUML gives the groups of the SVG
// of a state diagram, which a drawing pumllayout lays out gives its groups
// and which the animator reads off a drawing, whichever drew it. It imports
// nothing, so that a reader of drawings depends on no layout.
package svgclass

// The classes of a group.
const (
	// Entity is a state.
	Entity = "entity"
	// Cluster is a composite state.
	Cluster = "cluster"
	// Start is the initial pseudo-state of a scope.
	Start = "start_entity"
	// End is the final pseudo-state of a scope.
	End = "end_entity"
	// Link is an edge.
	Link = "link"
	// Note is a note.
	Note = "note"
	// Title is the title.
	Title = "title"
)
