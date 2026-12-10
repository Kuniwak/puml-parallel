package csdfreplcmd

import (
	"bytes"
	"fmt"
	"os"
	"os/signal"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/version"
)

func NewMainFunc() cli.MainFunc[*Options] {
	return func(opts *Options, inout *cli.ProcInout) error {
		if opts.Common.Help {
			return nil
		}
		if opts.Common.Version {
			fmt.Fprintln(inout.Stdout, version.Version)
			return nil
		}

		interrupts := make(chan os.Signal, 1)
		signal.Notify(interrupts, os.Interrupt)
		defer signal.Stop(interrupts)

		replay, err := loadReplay(opts)
		if err != nil {
			return err
		}
		run := runOptions{Replay: replay, Suggesters: animation.NoSuggesters,
			Glue: opts.Glue.Glues}
		if opts.Checker.Asks() {
			run.Suggesters = opts.Checker.Suggesters(bmc.RunCsdfbmc)
		}
		return runREPL(opts.File, inout, interrupts, run)
	}
}

// loadReplay reads the finding -replay and -finding name, if any
// (animation.LoadFinding).
func loadReplay(opts *Options) (*animation.Replay, error) {
	if opts.Replay == "" {
		return nil, nil
	}
	bs, err := os.ReadFile(opts.Replay)
	if err != nil {
		return nil, fmt.Errorf("csdfreplcmd.loadReplay: cannot read the replay file: %w: %q", err, opts.Replay)
	}
	finding, err := animation.LoadFinding(bytes.NewReader(bs), opts.Finding)
	if err != nil {
		return nil, fmt.Errorf("csdfreplcmd.loadReplay: %q: %w", opts.Replay, err)
	}
	return &finding.Replay, nil
}
