package godriver

import (
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/cliflag"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/report"
)

// refusal is an option of csdfirbmc a driver does not take: its name, true
// when it takes no value, and why the driver refuses it.
type refusal struct {
	name   string
	isBool bool
	why    string
}

// notYet is the reason of an option a driver does not support yet.
const notYet = "the driver does not support it yet"

// notYetOf are the refusals rs, each an option the driver does not
// support yet.
func notYetOf(rs []refusal) []refusal { return withReason(notYet, rs) }

// ofAnother are the refusals rs, each the option of another driver, named
// d.
func ofAnother(d string, rs []refusal) []refusal {
	return withReason("it is the option of another driver, "+d+"; this driver does not take it", rs)
}

// notPlannedOf are the refusals rs, each an option no Go driver plans to
// take, alt naming another way to the same end, "" when there is none.
func notPlannedOf(alt string, rs []refusal) []refusal {
	why := "the driver does not plan to take it"
	if alt != "" {
		why += "; " + alt
	}
	return withReason(why, rs)
}

func withReason(why string, rs []refusal) []refusal {
	out := make([]refusal, len(rs))
	for i, r := range rs {
		out[i] = refusal{name: r.name, isBool: r.isBool, why: why}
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

// common are the options every Go driver takes: the bound of the states,
// the states asked at once and the values --env gives the environment.
type common struct {
	maxStates int
	jobs      int
	env       map[string]bool
}

// declare declares the options of c in fs.
func (c *common) declare(fs *flag.FlagSet) {
	c.env = map[string]bool{}
	fs.IntVar(&c.maxStates, "max-states", report.DefaultMaxStates, "stop after this many states")
	fs.IntVar(&c.jobs, "jobs", 1, "explore the states in this many goroutines; the result is the same")
	fs.Var(cliflag.Env(c.env), "env", cliflag.EnvUsage)
}

// check refuses a bound or a number of jobs not positive.
func (c *common) check() error {
	if c.maxStates <= 0 {
		return fmt.Errorf("--max-states %d is not positive", c.maxStates)
	}
	if c.jobs <= 0 {
		return fmt.Errorf("--jobs %d is not positive", c.jobs)
	}
	return nil
}

// parse parses args by the options fs declares, refusing each of
// refusals given, by its reason, and an argument not an option: the model
// carries its diagram.
func parse(name string, args []string, stderr io.Writer, declare func(*flag.FlagSet), refusals []refusal) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	declare(fs)
	given := make([]refused, len(refusals))
	for i, r := range refusals {
		given[i] = refused{isBool: r.isBool, given: new(bool)}
		fs.Var(given[i], r.name, "refused: "+r.why)
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	for i, r := range refusals {
		if *given[i].given {
			return fmt.Errorf("--%s: %s", r.name, r.why)
		}
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("the model carries its diagram; %s is not taken", strconv.Quote(fs.Arg(0)))
	}
	return nil
}
