package core

import "os"

// MustReadDiagramFile is the diagram ReadDiagram reads of the file at
// path, for fixtures: it panics when the file holds no diagram.
func MustReadDiagramFile(path string) *Diagram {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	d, err := ReadDiagram(f)
	if err != nil {
		panic(err)
	}
	return d
}
