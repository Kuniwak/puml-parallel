package layout

import (
	"testing"

	"pgregory.net/rapid"
)

func TestPlaceInOrderKeepsWantedPlacesThatFit(t *testing.T) {
	got := placeInOrder([]float64{0, 50, 100}, []float64{1, 1, 1}, []float64{10, 10})
	for i, want := range []float64{0, 50, 100} {
		if !near(got[i], want) {
			t.Errorf("x[%d] = %v, want %v", i, got[i], want)
		}
	}
}

func TestPlaceInOrderSpreadsAClashAroundItsWeightedMean(t *testing.T) {
	// Both want 10, 20 apart: they go 10 either side.
	got := placeInOrder([]float64{10, 10}, []float64{1, 1}, []float64{20})
	if !near(got[0], 0) || !near(got[1], 20) {
		t.Errorf("got %v, want [0 20]", got)
	}
	// The heavier one moves less.
	got = placeInOrder([]float64{10, 10}, []float64{3, 1}, []float64{20})
	if !near(got[0], 5) || !near(got[1], 25) {
		t.Errorf("got %v, want [5 25]", got)
	}
}

func TestPlaceInOrderKeepsTheOrderAndTheGaps(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 8).Draw(t, "n")
		want := rapid.SliceOfN(rapid.Float64Range(-100, 100), n, n).Draw(t, "want")
		weights := rapid.SliceOfN(rapid.Float64Range(0.1, 10), n, n).Draw(t, "weights")
		gaps := rapid.SliceOfN(rapid.Float64Range(0, 30), n-1, n-1).Draw(t, "gaps")
		got := placeInOrder(want, weights, gaps)
		for i := range gaps {
			if got[i+1]-got[i] < gaps[i]-1e-6 {
				t.Fatalf("x[%d]..x[%d] = %v..%v, closer than %v", i, i+1, got[i], got[i+1], gaps[i])
			}
		}
	})
}
