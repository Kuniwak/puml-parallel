// Package bmc is the animation.Suggester backed by the csdfirbmc checker: it
// asks "csdfirbmc next" what values the clauses admit at a value prompt.
package bmc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"strconv"

	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// Checker is what csdfirbmc reads besides the diagram: the checks module of
// the domains, ghosts and invariants; the glues every clause is read
// through, as command lines by language (Evaluators, csdfirbmc choosing
// the one of the diagram's language, else its default) or a Python module
// and its arguments (EvaluatorModule), and the interpreter csdfirbmc runs, as its
// -python takes it (Python, empty for its default). GoModule, in
// place of Checks and the glue, is the directory of the checks module of
// the Go glue, compiled with its atoms into the checker that runs next
// (csdfirbmc go), which takes neither; a Checker with both asks nothing it
// can (Mixed). The zero Checker asks nothing.
type Checker struct {
	Checks          string         `json:"checks"`
	Evaluators      protocol.Lines `json:"evaluators,omitempty"`
	EvaluatorModule string         `json:"evaluator_module,omitempty"`
	Python          string         `json:"python,omitempty"`
	GoModule        string         `json:"go_module,omitempty"`
}

// Asks reports whether the Checker is set, so that value prompts suggest.
func (c Checker) Asks() bool { return c.Checks != "" || c.GoModule != "" }

// Mixed reports whether c names both the Go glue and a checks module or a
// glue of csdfirbmc's, which no checker reads together.
func (c Checker) Mixed() bool {
	return c.GoModule != "" && (c.Checks != "" || len(c.Evaluators) > 0 || c.EvaluatorModule != "")
}

// NextArgs are the arguments of "csdfirbmc next" for the diagram JSON at path,
// before what next is asked.
func (c Checker) NextArgs(diagram string) []string {
	var args []string
	if c.Python != "" {
		args = append(args, "-python", c.Python)
	}
	args = append(args, "next", diagram)
	switch {
	case c.GoModule != "": // the executable of the Go glue holds its checks module and glue
	case c.EvaluatorModule != "":
		args = append(args, c.Checks, "--evaluator-module", c.EvaluatorModule)
	default:
		args = append(args, c.Checks)
		for _, word := range c.Evaluators.Words() {
			args = append(args, "--evaluator", word)
		}
	}
	return args
}

// Suggester runs csdfirbmc: diagram is the JSON the checker reads (csdfparse's
// output, or an expansion from csdfpromote -format json), checker what it
// reads besides, and run what runs csdfbmc.
type Suggester struct {
	diagram string
	checker Checker
	run     Runner
}

// NewSuggester is the Suggester asking, through run (RunCsdfbmc, or a
// stand-in), csdfirbmc next about the diagram JSON at path diagram.
func NewSuggester(diagram string, checker Checker, run Runner) *Suggester {
	return &Suggester{diagram: diagram, checker: checker, run: run}
}

// Diagram is the path of the diagram JSON the suggester asks about.
func (s *Suggester) Diagram() string { return s.diagram }

// Runner runs csdfirbmc with args and returns what it printed on its standard
// output, or an error saying why it failed.
type Runner func(args []string) ([]byte, error)

// Suggesters is the factory of the suggesters c and run make for a
// session: one reading the session's diagram as csdfparse prints it
// (ForDiagram).
func (c Checker) Suggesters(run Runner) animation.SuggesterFactory {
	return c.SuggestersIn(TempFile, run)
}

// SuggestersIn is Suggesters keeping the diagram JSON where store puts it,
// for a run that reads files elsewhere than the operating system's.
func (c Checker) SuggestersIn(store Store, run Runner) animation.SuggesterFactory {
	return func(d *core.Diagram) (animation.Suggester, func(), error) {
		return ForDiagramIn(d, c, run, store)
	}
}

// Store keeps raw, a diagram JSON, where run reads it, and returns its path
// and the function that removes it.
type Store func(raw []byte) (path string, cleanup func(), err error)

// TempFile is the Store writing a temporary file.
func TempFile(raw []byte) (string, func(), error) {
	f, err := os.CreateTemp("", "csdfrepl-*.json")
	if err != nil {
		return "", nil, err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", nil, err
	}
	_ = f.Close()
	return f.Name(), func() { _ = os.Remove(f.Name()) }, nil
}

// ForDiagram writes d as csdfparse prints it to a temporary file, and
// returns a Suggester reading it, so a REPL started on a .puml needs no JSON
// of its own. The caller removes the file with the returned function.
func ForDiagram(d *core.Diagram, checker Checker, run Runner) (*Suggester, func(), error) {
	return ForDiagramIn(d, checker, run, TempFile)
}

// ForDiagramIn is ForDiagram keeping the diagram JSON where store puts it.
func ForDiagramIn(d *core.Diagram, checker Checker, run Runner, store Store) (*Suggester, func(), error) {
	raw, err := core.MarshalDiagram(d)
	if err != nil {
		return nil, nil, fmt.Errorf("bmc.ForDiagram: %w", err)
	}
	path, cleanup, err := store(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("bmc.ForDiagram: %w", err)
	}
	return NewSuggester(path, checker, run), cleanup, nil
}

func (s *Suggester) Initial() ([]animation.Suggestion, error) {
	return s.ask("--initial")
}

func (s *Suggester) Next(from animation.State, idx int) ([]animation.Suggestion, error) {
	state, err := json.Marshal(from)
	if err != nil {
		return nil, fmt.Errorf("bmc.Suggester.Next: %w", err)
	}
	return s.ask("--state", string(state), "--edge", strconv.Itoa(idx))
}

// Admit refuses values csdfirbmc next does not list among the successors of
// p (animation.AmongSuggestions). A checker that fails refuses them too,
// saying why, for nothing then admits them.
func (s *Suggester) Admit(_ *core.Diagram, p animation.Pending, values []animation.Value) error {
	var suggestions []animation.Suggestion
	var err error
	if p.Prev == nil {
		suggestions, err = s.Initial()
	} else {
		suggestions, err = s.Next(*p.Prev, p.Edge)
	}
	if err != nil {
		return &animation.RefusedValuesError{Reason: fmt.Sprintf("the checker could not check the values: %v", err)}
	}
	return animation.AmongSuggestions(suggestions, values)
}

func (s *Suggester) ask(args ...string) ([]animation.Suggestion, error) {
	stdout, err := s.run(append(s.checker.NextArgs(s.diagram), args...))
	if err != nil {
		return nil, err
	}
	var out struct {
		Candidates []animation.Suggestion `json:"candidates"`
	}
	if err := json.Unmarshal(stdout, &out); err != nil {
		return nil, fmt.Errorf("bmc.Suggester: csdfirbmc next printed something that is not its JSON: %w", err)
	}
	if out.Candidates == nil {
		out.Candidates = []animation.Suggestion{}
	}
	return out.Candidates, nil
}

// RunCsdfbmc runs the csdfirbmc on the PATH, or beside the running binary (a
// release unpacks every tool together), failing with what it printed on its
// standard error.
func RunCsdfbmc(args []string) ([]byte, error) {
	command, err := executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := bytes.TrimSpace(stderr.Bytes())
		if len(msg) == 0 {
			return nil, fmt.Errorf("bmc.Suggester: %s failed: %w", command, err)
		}
		return nil, fmt.Errorf("bmc.Suggester: %s", msg)
	}
	return stdout.Bytes(), nil
}

func executable() (string, error) {
	if path, err := exec.LookPath("csdfirbmc"); err == nil {
		return path, nil
	}
	if self, err := os.Executable(); err == nil {
		beside := filepath.Join(filepath.Dir(self), "csdfirbmc")
		if _, err := os.Stat(beside); err == nil {
			return beside, nil
		}
	}
	return "", errors.New("bmc.Suggester: csdfirbmc is not on the PATH nor beside this binary")
}
