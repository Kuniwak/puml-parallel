package glue

import (
	"bufio"
	"io"
)

// Serve is the main loop of a glue written in Go: it answers each
// request, one JSON object per line of in, by the line answer gives of
// it, written to out with a newline, in order, until in ends. The error it
// gives is of reading in or writing out.
func Serve(in io.Reader, out io.Writer, answer func(request []byte) []byte) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<30)
	w := bufio.NewWriter(out)
	for scanner.Scan() {
		w.Write(append(answer(scanner.Bytes()), '\n'))
		if err := w.Flush(); err != nil {
			return err
		}
	}
	return scanner.Err()
}
