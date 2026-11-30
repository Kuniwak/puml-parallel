package layout

// placeInOrder places things on a line, in order: as near the place each
// wants as can be, by the least weighted sum of squared distances, with
// x[i+1] - x[i] >= gaps[i]. It is the isotonic regression of the wanted
// places less the gaps before them, by pooling adjacent violators.
func placeInOrder(want, weights, gaps []float64) []float64 {
	n := len(want)
	// offset[i] is the sum of the gaps before i: x[i] - offset[i] must not
	// decrease.
	offset := make([]float64, n)
	for i := 1; i < n; i++ {
		offset[i] = offset[i-1] + gaps[i-1]
	}
	type pool struct {
		mean, weight float64
		count        int
	}
	var pools []pool
	for i := range n {
		p := pool{mean: want[i] - offset[i], weight: weights[i], count: 1}
		for len(pools) > 0 && pools[len(pools)-1].mean >= p.mean {
			q := pools[len(pools)-1]
			pools = pools[:len(pools)-1]
			w := q.weight + p.weight
			p = pool{mean: (q.mean*q.weight + p.mean*p.weight) / w, weight: w, count: q.count + p.count}
		}
		pools = append(pools, p)
	}
	x := make([]float64, 0, n)
	for _, p := range pools {
		for range p.count {
			x = append(x, p.mean+offset[len(x)])
		}
	}
	return x
}
