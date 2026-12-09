package goglue

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/compile"
)

// Process starts the evaluator b builds (compile.Builder.BuildEvaluator)
// as a process of its own, its standard error written to stderr.
func Process(ctx context.Context, b compile.Builder, stderr io.Writer) Start {
	return func(in compile.EvaluatorInputs) (Evaluator, error) {
		exe, err := b.BuildEvaluator(ctx, in)
		if err != nil {
			return nil, err
		}
		cmd := exec.CommandContext(ctx, exe)
		cmd.Stderr = stderr
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, fmt.Errorf("cannot run %s: %w", exe, err)
		}
		return &process{cmd: cmd, in: stdin, out: bufio.NewReader(stdout)}, nil
	}
}

// process is an evaluator running, asked over its standard streams.
type process struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func (p *process) Ask(request []byte) ([]byte, error) {
	if _, err := p.in.Write(append(append([]byte{}, request...), '\n')); err != nil {
		return nil, fmt.Errorf("the evaluator: %w", err)
	}
	line, err := p.out.ReadBytes('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("the evaluator ended without an answer")
		}
		return nil, fmt.Errorf("the evaluator: %w", err)
	}
	return line[:len(line)-1], nil
}

func (p *process) Close() error {
	p.in.Close()
	return p.cmd.Wait()
}
