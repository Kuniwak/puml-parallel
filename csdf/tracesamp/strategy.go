package tracesamp

import "fmt"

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
