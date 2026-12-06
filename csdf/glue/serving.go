package glue

import (
	"fmt"
	"io"
)

// StartServing starts serve as a glue of this process, reading requests
// from its first argument and writing answers to its second until the
// first ends, and greets it as Start greets a command: a tool asks a glue
// written in Go without starting a process.
func StartServing(serve func(in io.Reader, out io.Writer) error) (*Client, error) {
	requests, in := io.Pipe()
	out, answers := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := serve(requests, answers)
		// What is still written finds the glue ended.
		requests.Close()
		answers.Close()
		done <- err
	}()
	c, err := connect(in, out, func() error { return <-done })
	if err != nil {
		return nil, fmt.Errorf("glue.StartServing: %w", err)
	}
	return c, nil
}
