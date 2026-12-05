package tracechk

import "fmt"

// MatchName is the -match spelling of a Match, shared by the tools reading
// traces. The table names only these rules; Match stays open to others.
type MatchName string

const (
	MatchNameExact  MatchName = "exact"
	MatchNamePrefix MatchName = "prefix"
)

var matchRules = map[MatchName]Match{
	MatchNameExact:  MatchExact,
	MatchNamePrefix: MatchPrefix,
}

// ParseMatchName reads a -match spelling.
func ParseMatchName(s string) (MatchName, error) {
	if _, ok := matchRules[MatchName(s)]; !ok {
		return "", fmt.Errorf("unknown match rule %q (want exact or prefix)", s)
	}
	return MatchName(s), nil
}

// Rule is the Match the name stands for.
func (n MatchName) Rule() Match { return matchRules[n] }
