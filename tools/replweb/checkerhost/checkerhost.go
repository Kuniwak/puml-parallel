// Package checkerhost suggests values through the checker running in the
// page (csdfreplweb -checks, or the Go glue): the engine asks csdfirbmc next,
// run in Python (csdfbmc.inprocess) or in the Go glue compiled to
// WebAssembly (gocheck.Host), as a terminal REPL asks the csdfirbmc process
// (bmc.RunCsdfbmc).
package checkerhost

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation/bmc"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
)

// Result is what a command of csdfirbmc run in the host exits with and
// prints.
type Result struct {
	Code   int    `json:"code"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// Host is the Python interpreter of the page: it keeps files where the
// commands it runs read them, and runs csdfirbmc's commands
// (csdfbmc.inprocess.run); an error says it could not run them at all.
type Host interface {
	WriteFile(path string, data []byte) error
	Remove(path string) error
	Run(args []string) (Result, error)
}

// HostFor gives the host of the checker raw, as JSON, a session names,
// or an error when the page has none for it.
type HostFor func(raw json.RawMessage) (Host, error)

// Find gives the host and the checker it asks with, or false when the page
// has none, so that its sessions suggest nothing.
type Find func() (Host, bmc.Checker, bool)

// Dir is where the host keeps the diagrams of the sessions.
const Dir = "/csdfrepl"

var stored atomic.Int64

// Suggesters is the factory of a session's suggester: the one asking the
// host find gives when the session starts, or animation.NoSuggesters.
func Suggesters(find Find) animation.SuggesterFactory {
	return func(d *core.Diagram) (animation.Suggester, func(), error) {
		host, checker, ok := find()
		if !ok {
			return animation.NoSuggesters(d)
		}
		return checker.SuggestersIn(Store(host), Runner(host))(d)
	}
}

// CheckerSuggesters is how a session that names its own checker
// (proto.Request.Checker) suggests: asking the host hostFor gives of that
// checker, failing when it gives none.
func CheckerSuggesters(hostFor HostFor) func(checker json.RawMessage) (animation.SuggesterFactory, error) {
	return func(raw json.RawMessage) (animation.SuggesterFactory, error) {
		var checker bmc.Checker
		if err := json.Unmarshal(raw, &checker); err != nil {
			return nil, fmt.Errorf("checkerhost.CheckerSuggesters: the checker of the session: %w", err)
		}
		if checker.Mixed() {
			return nil, fmt.Errorf("checkerhost.CheckerSuggesters: the checker of the session names go_module with checks or a glue")
		}
		return func(d *core.Diagram) (animation.Suggester, func(), error) {
			host, err := hostFor(raw)
			if err != nil {
				return nil, nil, fmt.Errorf("checkerhost.CheckerSuggesters: %w", err)
			}
			return checker.SuggestersIn(Store(host), Runner(host))(d)
		}, nil
	}
}

// Store keeps a diagram JSON in the host, a file per session.
func Store(host Host) bmc.Store {
	return func(raw []byte) (string, func(), error) {
		path := fmt.Sprintf("%s/diagram-%d.json", Dir, stored.Add(1))
		if err := host.WriteFile(path, raw); err != nil {
			return "", nil, fmt.Errorf("checkerhost.Store: %w", err)
		}
		return path, func() { _ = host.Remove(path) }, nil
	}
}

// Runner runs csdfirbmc in the host, failing with what it said on its
// standard error when it exits other than 0.
func Runner(host Host) bmc.Runner {
	return func(args []string) ([]byte, error) {
		r, err := host.Run(args)
		if err != nil {
			return nil, fmt.Errorf("checkerhost.Runner: %w", err)
		}
		if r.Code != 0 {
			msg := strings.TrimSpace(r.Stderr)
			if msg == "" {
				msg = fmt.Sprintf("csdfirbmc exited %d", r.Code)
			}
			return nil, fmt.Errorf("checkerhost.Runner: %s", msg)
		}
		return []byte(r.Stdout), nil
	}
}
