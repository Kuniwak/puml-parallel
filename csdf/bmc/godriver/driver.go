// Package godriver is the Go drivers of an emitted model
// (docs/glues/README.md, Emitted models; docs/drivers/README.md), each a traversal,
// a visitor and a folder over any model.Model: the bounded model checker
// (mainCheck), printing csdfirbmc's JSON report, the witness search
// (mainWitness), and the guard judge (mainGuard). Each takes csdfirbmc's options of the exploration it
// supports and options of its own, and refuses, with exit 2 before
// exploring, every other option of csdfirbmc, naming it.
package godriver

import (
	"context"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// Main explores m by the driver args select, the guard judge when they
// give --guard-traces, the witness search when they give --witness, the
// bounded model checker otherwise, with the options
// args give it, asking the parts of m with ctx; stdin is the driver's
// standard input.
func Main(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, m model.Model) int {
	if gives(args, "guard-traces") {
		return mainGuard(ctx, args, stdin, stdout, stderr, m)
	}
	if gives(args, "witness") {
		return mainWitness(ctx, args, stdout, stderr, m)
	}
	return mainCheck(ctx, args, stdout, stderr, m)
}

// gives says args give the option name before the end of the options.
func gives(args []string, option string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(a[1:], "-"), "=")
		if name == option {
			return true
		}
	}
	return false
}
