package core

import "fmt"

// ComposeAll is the parallel of ds, left to right, each pair synchronised on
// sync, so that the composite names each field as the first diagram does;
// after each step the states no edge reaches are dropped (Reachable).
func ComposeAll(ds []*Diagram, sync []string) (*Diagram, error) {
	if len(ds) == 0 {
		return nil, fmt.Errorf("core.ComposeAll: no diagram")
	}
	composite := ds[0]
	for _, d := range ds[1:] {
		var err error
		if composite, err = Compose(composite, d, sync); err != nil {
			return nil, fmt.Errorf("core.ComposeAll: %w", err)
		}
		composite = Reachable(composite)
	}
	return composite, nil
}
