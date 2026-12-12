package cliflag

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// Refusal is an option of csdfirbmc a driver does not take: its name, true
// when it takes no value, and why the driver refuses it.
type Refusal struct {
	Name   string
	IsBool bool
	Why    string
}

// ofAnother are the refusals rs, each the option of another driver, named
// d.
func ofAnother(d string, rs []Refusal) []Refusal {
	return withReason("it is the option of another driver, "+d+"; this driver does not take it", rs)
}

// notPlannedOf are the refusals rs, each an option no Go driver plans to
// take.
func notPlannedOf(rs []Refusal) []Refusal {
	return withReason("the driver does not plan to take it", rs)
}

func withReason(why string, rs []Refusal) []Refusal {
	out := make([]Refusal, len(rs))
	for i, r := range rs {
		out[i] = Refusal{Name: r.Name, IsBool: r.IsBool, Why: why}
	}
	return out
}

// refused is an option a driver refuses: given says it was.
type refused struct {
	isBool bool
	given  *bool
}

func (r refused) String() string   { return "" }
func (r refused) IsBoolFlag() bool { return r.isBool }
func (r refused) Set(string) error { *r.given = true; return nil }

// Common are the options every Go driver takes: the bound of the states,
// and the states asked at once.
type Common struct {
	MaxStates int
	Jobs      int
}

// declare declares the options of c in fs.
func (c *Common) declare(fs *flag.FlagSet) {
	fs.IntVar(&c.MaxStates, "max-states", report.DefaultMaxStates, "stop after this many states")
	fs.IntVar(&c.Jobs, "jobs", 1, "explore the states in this many goroutines; the result is the same")
}

// check refuses a bound or a number of jobs not positive.
func (c *Common) check() error {
	if c.MaxStates <= 0 {
		return fmt.Errorf("--max-states %d is not positive", c.MaxStates)
	}
	if c.Jobs <= 0 {
		return fmt.Errorf("--jobs %d is not positive", c.Jobs)
	}
	return nil
}

// parse parses args by the options fs declares, refusing each of
// refusals given, by its reason, and an argument not an option: the model
// carries its diagram.
func parse(name string, args []string, stderr io.Writer, declare func(*flag.FlagSet), refusals []Refusal) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	declare(fs)
	given := make([]refused, len(refusals))
	for i, r := range refusals {
		given[i] = refused{isBool: r.IsBool, given: new(bool)}
		fs.Var(given[i], r.Name, "refused: "+r.Why)
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	for i, r := range refusals {
		if *given[i].given {
			return fmt.Errorf("--%s: %s", r.Name, r.Why)
		}
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("the model carries its diagram; %s is not taken", strconv.Quote(fs.Arg(0)))
	}
	return nil
}

// cone is the refusal of --cone: no driver takes it, a pass over the
// diagram removing what the cone of influence leaves out.
var cone = Refusal{Name: "cone", IsBool: true, Why: "the driver takes no cone of influence; remove the variables outside it from the diagram first with csdfirbmcshrink -cone CHECKS < DIAGRAM.json"}

// checkerTakes are the options the bounded model checker takes and the
// witness search refuses as the options of another driver.
var checkerTakes = []Refusal{{Name: "json", IsBool: true}, {Name: "por", IsBool: true}, {Name: "symmetry", IsBool: true}, {Name: "stats", IsBool: true}}

// notPlanned are the refusals of the options of csdfirbmc's bounded model
// checker no Go driver plans to take.
var notPlanned = notPlannedOf([]Refusal{
	{Name: "avoid"}, {Name: "within"}, {Name: "first", IsBool: true}, {Name: "all", IsBool: true},
	{Name: "progress"}, {Name: "checkpoint"}, {Name: "checkpoint-every"}, {Name: "resume"},
})

// checker is csdfirbmc's bounded model checker as a refusal names it.
const checker = "csdfirbmc's bounded model checker"

// randomWalk are the refusals of the options of csdfirbmc's random walk,
// a driver of its own no Go driver provides.
var randomWalk = ofAnother("csdfirbmc's random walk, which no Go driver provides", []Refusal{
	{Name: "random-walk", IsBool: true}, {Name: "walks"}, {Name: "max-depth"}, {Name: "seed"}, {Name: "weight-tsv"},
})

// CheckRefusals are csdfirbmc's options the bounded model checker does
// not take, a new slice each call.
func CheckRefusals() []Refusal {
	return slices.Concat(notPlanned, []Refusal{cone}, randomWalk)
}

// Check are the bounded model checker's options: the Common ones; POR,
// whether --por reduces the walk by the independence the model's diagram
// is annotated with (csdf/bmc/por); Symmetry, whether --symmetry stores a
// state by the representative of its renamings (bmc.Options.Symmetry);
// and Stats, whether --stats says what the model counted each edge take
// (bmc.Options.Stats).
type Check struct {
	Common
	POR      bool
	Symmetry bool
	Stats    bool
}

// ParseCheck reads the bounded model checker's options.
func ParseCheck(args []string, stderr io.Writer) (*Check, error) {
	o := &Check{}
	json := true
	err := parse("driver", args, stderr, func(fs *flag.FlagSet) {
		o.declare(fs)
		fs.BoolVar(&json, "json", true, "print the report as JSON, the only form the driver prints")
		fs.BoolVar(&o.Symmetry, "symmetry", false, "store a state by one renaming of the IDs of the types the checks module declares SYMMETRIC: fewer states, the same findings up to renaming")
		fs.BoolVar(&o.Stats, "stats", false, "say per edge what the walk took: values tried and pruned, conjuncts of the guard evaluated, valuations checked, successors")
		fs.BoolVar(&o.POR, "por", false, "take the transitions of an instance that moves independently alone, by the independence csdfirbmcshrink -por annotates the diagram with: fewer states, the same findings")
	}, CheckRefusals())
	if err != nil {
		return nil, err
	}
	if !json {
		return nil, errors.New("--json=false: the driver prints the JSON report only")
	}
	if err := o.check(); err != nil {
		return nil, err
	}
	return o, nil
}

// WitnessRefusals are csdfirbmc's options the witness search does not
// take, a new slice each call.
func WitnessRefusals() []Refusal {
	return slices.Concat(
		ofAnother(checker, checkerTakes),
		notPlanned, []Refusal{cone}, randomWalk)
}

// WitnessOptions are the witness search's: the common options and the
// directory --witness gives.
type WitnessOptions struct {
	Common
	Dir string
}

// ParseWitness reads the witness search's options.
func ParseWitness(args []string, stderr io.Writer) (*WitnessOptions, error) {
	o := &WitnessOptions{}
	err := parse("witness", args, stderr, func(fs *flag.FlagSet) {
		o.declare(fs)
		fs.StringVar(&o.Dir, "witness", "", "write under this directory, new or empty, a shortest trace covering each edge and each end, as csdftracechk reads a trace")
	}, WitnessRefusals())
	if err != nil {
		return nil, err
	}
	if o.Dir == "" {
		return nil, errors.New("--witness: no directory given")
	}
	if err := o.check(); err != nil {
		return nil, err
	}
	return o, nil
}

// DefaultMaxRuns is the bound of the runs of each prefix of a trace the
// guard judge replays when --max-runs is not given.
const DefaultMaxRuns = 1000

// guardJudge is the guard judge as a refusal names it.
const guardJudge = "the guard judge"

// GuardRefusals are csdfirbmc's options the guard judge does not take, a
// new slice each call: it replays traces, exploring no state space.
func GuardRefusals() []Refusal {
	return slices.Concat(
		ofAnother(checker, slices.Concat(checkerTakes, []Refusal{{Name: "max-states"}, {Name: "jobs"}})),
		notPlanned, []Refusal{cone}, randomWalk)
}

// GuardOptions are the guard judge's: the trace list --guard-traces gives,
// "-" for standard input, and the bound of the runs of each prefix of a
// trace, --max-runs.
type GuardOptions struct {
	List    string
	MaxRuns int
}

// ParseGuard reads the guard judge's options.
func ParseGuard(args []string, stderr io.Writer) (*GuardOptions, error) {
	o := &GuardOptions{}
	err := parse(guardJudge, args, stderr, func(fs *flag.FlagSet) {
		fs.StringVar(&o.List, "guard-traces", "", "judge the guard items each trace covers, of a trace list TSV (\"path\", a trace JSON per row), \"-\" for standard input")
		fs.IntVar(&o.MaxRuns, "max-runs", DefaultMaxRuns, "refuse a trace any prefix of which more than this many runs of the model perform, the whole trace with the runs going on by τ past its end")
	}, GuardRefusals())
	if err != nil {
		return nil, err
	}
	if o.List == "" {
		return nil, errors.New("--guard-traces: no trace list given")
	}
	if o.MaxRuns <= 0 {
		return nil, fmt.Errorf("--max-runs %d is not positive", o.MaxRuns)
	}
	return o, nil
}
