package tracesamp

import (
	"fmt"
	"math/rand/v2"
)

// Strategy names a walk: which traces are visited, in which order.
type Strategy string

const (
	// StrategyBFS is BFS.
	StrategyBFS Strategy = "bfs"
	// StrategyDFS is DFS.
	StrategyDFS Strategy = "dfs"
	// StrategyRandom is RandomWalks.
	StrategyRandom Strategy = "random"
)

// ParseStrategy reads the name of a strategy.
func ParseStrategy(s string) (Strategy, error) {
	switch st := Strategy(s); st {
	case StrategyBFS, StrategyDFS, StrategyRandom:
		return st, nil
	}
	return "", fmt.Errorf("tracesamp.ParseStrategy: unknown strategy %q (want bfs, dfs or random)", s)
}

// WalkOf is the walk of s strategy names, of traces of at most depth events.
// For StrategyRandom it takes count walks, drawing from seed and weighing
// events by weights as WeightByChannel does; the other strategies leave
// count, seed and weights alone.
func (s *Sampler) WalkOf(strategy Strategy, depth, count int, seed int64, weights map[string]float64) (Walk, error) {
	switch strategy {
	case StrategyBFS:
		return s.BFS(depth), nil
	case StrategyDFS:
		return s.DFS(depth), nil
	case StrategyRandom:
		weight, err := s.WeightByChannel(weights)
		if err != nil {
			return nil, fmt.Errorf("tracesamp.WalkOf: %w", err)
		}
		return s.RandomWalks(depth, count, rand.New(rand.NewPCG(uint64(seed), 0)), weight), nil
	}
	panic(fmt.Sprintf("tracesamp: unknown strategy %q", strategy))
}

// Bounded is emit stopping after count samples (0 for no bound): it hands
// each sample to emit, and says to stop when emit does or when it has
// handed the count-th.
func Bounded(count int, emit func(trace []string) bool) func(trace []string) bool {
	n := 0
	return func(trace []string) bool {
		n++
		return emit(trace) && (count == 0 || n < count)
	}
}
