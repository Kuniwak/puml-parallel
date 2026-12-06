package tools

import (
	"strconv"
	"strings"
)

// QuotedList is names quoted and joined as "a", "b" and "c".
func QuotedList(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = strconv.Quote(n)
	}
	last := len(quoted) - 1
	return strings.Join(quoted[:last], ", ") + " and " + quoted[last]
}
