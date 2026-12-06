// Package godriver is the Go drivers of an emitted model
// (docs/GLUE_COMMANDS.md, Emitted models and Drivers), each a traversal,
// a visitor and a folder over any model.Model: the bounded model checker
// (mainCheck), printing csdfirbmc's JSON report, and the witness search
// (mainWitness). Each takes csdfirbmc's options of the exploration it
// supports and options of its own, and refuses, with exit 2 before
// exploring, every other option of csdfirbmc, naming it, and a model
// lacking a part the checks data or an option needs.
package godriver

import (
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/model"
)

// Main explores m by the driver args select, the witness search when they
// give --witness, the bounded model checker otherwise, with the options
// args give it; needs says the parts the checks data needs of m.
func Main(args []string, stdout, stderr io.Writer, m model.Model, needs model.Needs) int {
	if givesWitness(args) {
		return mainWitness(args, stdout, stderr, m, needs)
	}
	return mainCheck(args, stdout, stderr, m, needs)
}

// givesWitness says args give --witness before the end of the options.
func givesWitness(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(a[1:], "-"), "=")
		if name == "witness" {
			return true
		}
	}
	return false
}

// cone is the refusal of --cone: no driver takes it, a pass over the
// diagram removing what the cone of influence leaves out.
var cone = refusal{name: "cone", isBool: true, why: "the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfircone CHECKS < DIAGRAM.json"}

// checkerOptions are the options of csdfirbmc's bounded model checker the
// Go bounded model checker does not support yet: for the witness search,
// the options of another driver.
var checkerOptions = []refusal{
	{name: "por", isBool: true}, {name: "symmetry", isBool: true}, {name: "stats", isBool: true},
}

// notPlanned are the refusals of the options of csdfirbmc's bounded model
// checker no Go driver plans to take, csdfirbmc taking each: the Go
// drivers write nothing but their output to stdout, no progress among it.
var notPlanned = notPlannedOf("csdfirbmc takes it", []refusal{
	{name: "avoid"}, {name: "within"}, {name: "first", isBool: true}, {name: "all", isBool: true},
	{name: "progress"}, {name: "checkpoint"}, {name: "checkpoint-every"}, {name: "resume"},
})

// checker is csdfirbmc's bounded model checker as a refusal names it.
const checker = "csdfirbmc's bounded model checker"

// randomWalk are the refusals of the options of csdfirbmc's random walk,
// a driver of its own no Go driver provides.
var randomWalk = ofAnother("csdfirbmc's random walk, which no Go driver provides", []refusal{
	{name: "random-walk", isBool: true}, {name: "walks"}, {name: "max-depth"}, {name: "seed"}, {name: "weight-tsv"},
})
