package csdf

import "unicode/utf8"

// ByteAt is the byte offset in line of the column col, counted in code
// points from 1.
func ByteAt(line string, col int) int {
	offset := 0
	for i := 1; i < col && offset < len(line); i++ {
		_, size := utf8.DecodeRuneInString(line[offset:])
		offset += size
	}
	return offset
}
