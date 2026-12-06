package layout

import (
	"fmt"
	"strconv"
	"strings"
)

// IDs gives the groups added to a drawing IDs it does not use, each of the
// prefix of the ID it is given for, as Layout gives them: "ent", "lnk" and
// so on, and four digits or more.
type IDs struct{ last map[string]int }

// IDs are the IDs d does not use.
func (d Doc) IDs() *IDs {
	out := &IDs{last: map[string]int{}}
	for _, g := range d.Groups {
		p, n := splitID(g.ID)
		out.last[p] = max(out.last[p], n)
	}
	return out
}

// Next is a new ID of the prefix of like, past every ID of that prefix the
// drawing uses or s gave.
func (s *IDs) Next(like string) string {
	p, _ := splitID(like)
	s.last[p]++
	return fmt.Sprintf("%s%04d", p, s.last[p])
}

// splitID is the prefix and the number of an ID as Layout gives it, such
// as "ent" and 12 of "ent0012". An ID a person wrote otherwise, such as
// "ent12a", is of no number, 0: no ID Next gives can be it.
func splitID(id string) (string, int) {
	i := strings.IndexFunc(id, func(r rune) bool { return r >= '0' && r <= '9' })
	if i < 0 {
		return id, 0
	}
	n, err := strconv.Atoi(id[i:])
	if err != nil {
		return id[:i], 0
	}
	return id[:i], n
}
