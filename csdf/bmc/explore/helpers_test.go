package explore

import "github.com/Kuniwak/puml-parallel/v13/csdf/bmc/value"

func float(f float64) *value.Value {
	v, err := value.Float(f)
	if err != nil {
		panic(err)
	}
	return v
}
