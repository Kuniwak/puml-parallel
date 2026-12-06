// Package difflib ports the part of Python's difflib that the glues
// answer with, so that a Go glue scores text as a Python glue does.
package difflib

// Ratio is difflib.SequenceMatcher(None, a, b).ratio(): twice the
// characters of the matching blocks over the characters of both.
func Ratio(a, b []rune) float64 {
	m := newMatcher(a, b)
	matches := 0
	for _, blk := range m.matchingBlocks() {
		matches += blk.size
	}
	if n := len(a) + len(b); n > 0 {
		return 2.0 * float64(matches) / float64(n)
	}
	return 1.0
}

type block struct{ a, b, size int }

type matcher struct {
	a, b []rune
	b2j  map[rune][]int
}

func newMatcher(a, b []rune) *matcher {
	m := &matcher{a: a, b: b, b2j: map[rune][]int{}}
	for j, r := range b {
		m.b2j[r] = append(m.b2j[r], j)
	}
	// autojunk: in a b of 200 or more, a character more frequent than one
	// percent of it is popular, and matches nothing on its own.
	if n := len(b); n >= 200 {
		ntest := n/100 + 1
		for r, js := range m.b2j {
			if len(js) > ntest {
				delete(m.b2j, r)
			}
		}
	}
	return m
}

// longest is find_longest_match(alo, ahi, blo, bhi) of no junk function.
func (m *matcher) longest(alo, ahi, blo, bhi int) block {
	besti, bestj, bestsize := alo, blo, 0
	j2len := map[int]int{}
	for i := alo; i < ahi; i++ {
		newj2len := map[int]int{}
		for _, j := range m.b2j[m.a[i]] {
			if j < blo {
				continue
			}
			if j >= bhi {
				break
			}
			k := j2len[j-1] + 1
			newj2len[j] = k
			if k > bestsize {
				besti, bestj, bestsize = i-k+1, j-k+1, k
			}
		}
		j2len = newj2len
	}
	// Extend the match by equal characters on each side, as
	// find_longest_match extends it by what is not junk: with no junk
	// function, nothing is.
	for besti > alo && bestj > blo && m.a[besti-1] == m.b[bestj-1] {
		besti, bestj, bestsize = besti-1, bestj-1, bestsize+1
	}
	for besti+bestsize < ahi && bestj+bestsize < bhi && m.a[besti+bestsize] == m.b[bestj+bestsize] {
		bestsize++
	}
	return block{besti, bestj, bestsize}
}

func (m *matcher) matchingBlocks() []block {
	queue := [][4]int{{0, len(m.a), 0, len(m.b)}}
	var blocks []block
	for len(queue) > 0 {
		q := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		alo, ahi, blo, bhi := q[0], q[1], q[2], q[3]
		x := m.longest(alo, ahi, blo, bhi)
		if x.size > 0 {
			blocks = append(blocks, x)
			if alo < x.a && blo < x.b {
				queue = append(queue, [4]int{alo, x.a, blo, x.b})
			}
			if x.a+x.size < ahi && x.b+x.size < bhi {
				queue = append(queue, [4]int{x.a + x.size, ahi, x.b + x.size, bhi})
			}
		}
	}
	return blocks
}
