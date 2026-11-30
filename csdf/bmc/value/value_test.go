package value

import "testing"

func TestEqualTellsOneTrueAndOnePointZeroApart(t *testing.T) {
	vs := []*Value{Int(1), Bool(true), Float(1.0)}
	for i, a := range vs {
		for j, b := range vs {
			if Equal(a, b) != (i == j) {
				t.Errorf("Equal(%v, %v) = %v, want %v", a, b, !(i == j), i == j)
			}
		}
	}
}
