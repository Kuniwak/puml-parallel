package explore

import "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"

func float(f float64) *value.Value {
	v, err := value.Float(f)
	if err != nil {
		panic(err)
	}
	return v
}

// cachedSides gives each goroutine of a model side through a cache of its
// own, as a driver composes them.
func cachedSides(side Side) func() Side {
	return func() Side { return Cached(side) }
}
