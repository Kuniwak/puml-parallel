package csdfreplcmd

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/animation"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gluelaunch"
	"github.com/Kuniwak/puml-parallel/v14/tools/toolglue"
	"golang.org/x/term"
)

// runOptions is what a run starts with: a replay to walk first (nil for
// none), what builds the suggester of the value prompts
// (animation.NoSuggesters when no checker was given), and the glue lifting
// the markers of a language other than go (toolglue.WithLift).
type runOptions struct {
	Replay     *animation.Replay
	Suggesters animation.SuggesterFactory
	Glue       gluelaunch.GivenGlues
}

// runREPL runs the REPL on file, a promotion explored as its expansion.
// With a replay, the session first walks the recorded path and the prompt
// opens at the state it reaches.
func runREPL(file string, inout *cli.ProcInout, interrupts <-chan os.Signal, run runOptions) error {
	return toolglue.WithSpelling(run.Glue, inout, func(lift coreio.Lift, spell core.Spell) error {
		return runREPLLifted(file, lift, spell, inout, interrupts, run)
	})
}

// runREPLLifted is runREPL with the diagram's markers read by lift, and its
// clauses shown as spell writes them back (docs/NO_BUILTIN_SYNTAX.md,
// Display): each conjunct lifted as its glue wrote it, the rest as spell
// writes them back (core.ShowingLifted).
func runREPLLifted(file string, lift coreio.Lift, spell core.Spell, inout *cli.ProcInout, interrupts <-chan os.Signal, run runOptions) error {
	lift, show := core.ShowingLifted(lift, spell)
	bs, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("csdfreplcmd.runREPL: cannot read the file: %w: %q", err, file)
	}
	diagram, warnings, err := animation.ReadDiagram(file, bytes.NewReader(bs), coreio.FileIncluder(filepath.Dir(file)), lift)
	if err != nil {
		return fmt.Errorf("csdfreplcmd.runREPL: cannot read the diagram: %w: %q", err, file)
	}
	for _, w := range warnings {
		_, _ = fmt.Fprintln(inout.Stderr, w)
	}
	display, err := animation.DisplayOf(diagram, show)
	if err != nil {
		return fmt.Errorf("csdfreplcmd.runREPL: %w", err)
	}

	suggester, cleanup, err := run.Suggesters(diagram)
	if err != nil {
		return fmt.Errorf("csdfreplcmd.runREPL: %w", err)
	}
	defer cleanup()
	session, err := animation.NewSession(diagram, suggester)
	if err != nil {
		return fmt.Errorf("csdfreplcmd.runREPL: %w", err)
	}

	var terminal *terminalLineReader
	var lines <-chan lineResult
	if term.IsTerminal(int(inout.Stdin.Fd())) && term.IsTerminal(int(inout.Stdout.Fd())) {
		terminal = newTerminalLineReader(inout)
	} else {
		lines = newLineReader(inout.Stdin)
	}
	repl := repl{
		diagram:    diagram,
		display:    display,
		session:    session,
		stdout:     inout.Stdout,
		interrupts: interrupts,
		lines:      lines,
		terminal:   terminal,
	}
	if run.Replay != nil {
		if err := session.Replay(*run.Replay); err != nil {
			return fmt.Errorf("csdfreplcmd.runREPL: %w", err)
		}
		_, _ = fmt.Fprintf(inout.Stdout, "Replayed %d step(s); the path is in the history.\n\n", len(run.Replay.Steps))
		repl.replayed = true
	}
	return repl.run()
}

type lineResult struct {
	line string
	err  error
}

var errTerminalInterrupt = errors.New("terminal input interrupted")

type terminalReadWriter struct {
	reader *bufio.Reader
	writer io.Writer
}

func (rw *terminalReadWriter) Read(buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	value, err := rw.reader.ReadByte()
	if err != nil {
		return 0, err
	}
	if value == 3 {
		return 0, errTerminalInterrupt
	}
	buffer[0] = value
	return 1, nil
}

func (rw *terminalReadWriter) Write(buffer []byte) (int, error) {
	return rw.writer.Write(buffer)
}

type terminalLineReader struct {
	stream   *terminalReadWriter
	inputFD  int
	outputFD int
}

func newTerminalLineReader(inout *cli.ProcInout) *terminalLineReader {
	return &terminalLineReader{
		stream: &terminalReadWriter{
			reader: bufio.NewReader(inout.Stdin),
			writer: inout.Stdout,
		},
		inputFD:  int(inout.Stdin.Fd()),
		outputFD: int(inout.Stdout.Fd()),
	}
}

func (r *terminalLineReader) readLine(prompt string) (string, error) {
	if term.IsTerminal(r.inputFD) {
		oldState, err := term.MakeRaw(r.inputFD)
		if err != nil {
			return "", fmt.Errorf("csdfreplcmd.terminalLineReader.readLine: configuring terminal input: %w", err)
		}
		defer func() {
			_ = term.Restore(r.inputFD, oldState)
		}()
	}
	terminal := term.NewTerminal(r.stream, prompt)
	if term.IsTerminal(r.outputFD) {
		if width, height, err := term.GetSize(r.outputFD); err == nil {
			_ = terminal.SetSize(width, height)
		}
	}
	return terminal.ReadLine()
}

func newLineReader(reader io.Reader) <-chan lineResult {
	results := make(chan lineResult)
	go func() {
		defer close(results)
		buffered := bufio.NewReader(reader)
		for {
			line, err := buffered.ReadString('\n')
			if err == nil {
				line = strings.TrimSuffix(line, "\n")
				line = strings.TrimSuffix(line, "\r")
				results <- lineResult{line: line}
			}
			if err != nil {
				results <- lineResult{err: err}
				return
			}
		}
	}()
	return results
}

// repl is the terminal front-end: it reads lines and renders, delegating all
// exploration state to the animation engine. diagram is the session's
// diagram, and display how it shows its clauses (animation.DisplayOf).
type repl struct {
	diagram    *core.Diagram
	display    *animation.Display
	session    *animation.Session
	stdout     io.Writer
	interrupts <-chan os.Signal
	lines      <-chan lineResult
	terminal   *terminalLineReader
	// replayed says the session already stands at a state when the loop
	// starts, so the first prompt is a command prompt, not a value prompt.
	replayed bool
}

func (r *repl) run() error {
	first := true
	for {
		if !(first && r.replayed) {
			outcome, err := r.askStateValues()
			if err != nil {
				return fmt.Errorf("csdfreplcmd.repl.run: %w", err)
			}
			if outcome == inputExit {
				return nil
			}
		}
		first = false
		// On inputLine the session advanced to command mode; on inputBack the
		// session was returned to command mode at the last explored state.

		current, _ := r.session.Current()
		r.displayState(current)
		for {
			command, outcome, err := r.readLine("command> ")
			if err != nil {
				return fmt.Errorf("csdfreplcmd.repl.run: %w", err)
			}
			if outcome == inputExit || outcome == inputInterrupt {
				return nil
			}

			action, index, err := parseCommand(command)
			if err != nil {
				r.displayError(err.Error())
				continue
			}

			switch action {
			case commandEmpty:
				r.displayEmptyLine()
			case commandList:
				r.displayPosition()
			case commandTrace:
				r.displayTrace(r.session.Trace())
			case commandHistory:
				r.displayHistory(r.session.History())
			case commandHelp:
				r.displayHelp()
			case commandJump:
				if err := r.session.Jump(index); err != nil {
					if isRecoverable(err) {
						r.displayError(err.Error())
						continue
					}
					return fmt.Errorf("csdfreplcmd.repl.run: %w", err)
				}
				current, _ := r.session.Current()
				r.displayState(current)
			case commandSelect:
				if err := r.session.Select(index); err != nil {
					if isRecoverable(err) {
						r.displayError(err.Error())
						continue
					}
					return fmt.Errorf("csdfreplcmd.repl.run: %w", err)
				}
				goto askValues
			case commandEnd:
				if err := r.session.End(index); err != nil {
					if isRecoverable(err) {
						r.displayError(err.Error())
						continue
					}
					return fmt.Errorf("csdfreplcmd.repl.run: %w", err)
				}
				r.displayPosition()
			}
		}

	askValues:
	}
}

// isRecoverable says err is the user's to fix at the command prompt: an
// index out of range, a step after the run ended, or an end edge whose
// guard does not hold.
func isRecoverable(err error) bool {
	var refused *animation.RefusedValuesError
	return errors.Is(err, animation.ErrIndexOutOfRange) || errors.Is(err, animation.ErrEnded) || errors.As(err, &refused)
}

// displayPosition renders where the session stands: the current state and
// its ways out, or the end of the run.
func (r *repl) displayPosition() {
	current, _ := r.session.Current()
	if r.session.Mode() == animation.ModeEnded {
		animation.RenderEnded(r.stdout, current)
		return
	}
	r.displayState(current)
}

type inputOutcome int

const (
	inputLine inputOutcome = iota
	inputExit
	inputInterrupt
	inputBack
	inputFatal
)

func (r *repl) askStateValues() (inputOutcome, error) {
	// The session's suggester is asked once per prompt what values the
	// pending transition admits; "#N" then enters the N-th. Without a
	// checker it suggests nothing, and nothing is shown.
	suggestions, suggestErr := r.session.Suggest()
	if suggestErr != nil && !errors.Is(suggestErr, animation.ErrNoSuggester) {
		r.displayError(suggestErr.Error())
	}
	for {
		r.displayStateValuePrompt(r.session.Pending())
		if suggestErr == nil {
			animation.RenderSuggestions(r.stdout, suggestions)
		}
		line, outcome, err := r.readLine("state> ")
		if err != nil {
			return inputFatal, fmt.Errorf("csdfreplcmd.repl.askStateValues: %w", err)
		}
		if outcome == inputExit {
			return inputExit, nil
		}
		if outcome == inputInterrupt {
			if len(r.session.History()) == 0 {
				return inputFatal, errors.New("csdfreplcmd.repl.askStateValues: interrupted before the initial state's values were entered")
			}
			if err := r.session.Back(); err != nil {
				return inputFatal, fmt.Errorf("csdfreplcmd.repl.askStateValues: %w", err)
			}
			return inputBack, nil
		}
		if picked, isPick, pickErr := animation.PickSuggestion(line, suggestions); isPick {
			if pickErr != nil {
				r.displayError(pickErr.Error())
				continue
			}
			line = picked
		}

		_, err = r.session.EnterValues(line)
		err = r.display.Placed(r.session.Pending(), err)
		var refused *animation.RefusedValuesError
		if errors.As(err, &refused) {
			r.displayError(refused.Error())
			continue
		}
		if err != nil {
			return inputFatal, fmt.Errorf("csdfreplcmd.repl.askStateValues: %w", err)
		}
		return inputLine, nil
	}
}

func (r *repl) readLine(prompt string) (string, inputOutcome, error) {
	if r.terminal != nil {
		select {
		case <-r.interrupts:
			_, _ = fmt.Fprintln(r.stdout, prompt)
			return "", inputInterrupt, nil
		default:
		}
		line, err := r.terminal.readLine(prompt)
		if errors.Is(err, errTerminalInterrupt) {
			_, _ = fmt.Fprintln(r.stdout)
			return "", inputInterrupt, nil
		}
		if errors.Is(err, io.EOF) {
			return "", inputExit, nil
		}
		if err != nil {
			return "", inputFatal, fmt.Errorf("csdfreplcmd.repl.readLine: reading input: %w", err)
		}
		return line, inputLine, nil
	}

	_, _ = fmt.Fprint(r.stdout, prompt)
	select {
	case <-r.interrupts:
		_, _ = fmt.Fprintln(r.stdout)
		return "", inputInterrupt, nil
	default:
	}
	select {
	case <-r.interrupts:
		_, _ = fmt.Fprintln(r.stdout)
		return "", inputInterrupt, nil
	case result, ok := <-r.lines:
		if !ok || errors.Is(result.err, io.EOF) {
			return "", inputExit, nil
		}
		if result.err != nil {
			return "", inputFatal, fmt.Errorf("csdfreplcmd.repl.readLine: reading input: %w", result.err)
		}
		_, _ = fmt.Fprintln(r.stdout)
		return result.line, inputLine, nil
	}
}

// The display* methods bind the engine's renderers to the REPL's stdout and
// diagram so the run loop and the renderer tests share one rendering.
func (r *repl) displayError(message string) { animation.RenderError(r.stdout, message) }

func (r *repl) displayEmptyLine() { animation.RenderEmptyLine(r.stdout) }

func (r *repl) displayStateValuePrompt(pending animation.Pending) {
	animation.RenderStateValuePrompt(r.stdout, r.diagram, r.display, pending)
}

func (r *repl) displayState(state animation.State) {
	animation.RenderState(r.stdout, r.diagram, r.display, state)
}

func (r *repl) displayTrace(trace []string) { animation.RenderTrace(r.stdout, trace) }

func (r *repl) displayHistory(history []animation.HistoryEntry) {
	animation.RenderHistory(r.stdout, history)
}

func (r *repl) displayHelp() { animation.RenderHelp(r.stdout) }

type commandKind int

const (
	commandEmpty commandKind = iota
	commandList
	commandTrace
	commandHistory
	commandHelp
	commandSelect
	commandJump
	commandEnd
)

func parseCommand(input string) (commandKind, int, error) {
	switch input {
	case "":
		return commandEmpty, 0, nil
	case "l":
		return commandList, 0, nil
	case "t":
		return commandTrace, 0, nil
	case "h":
		return commandHistory, 0, nil
	case "?", "help":
		return commandHelp, 0, nil
	case "s":
		return 0, 0, errors.New("required an index of transition")
	case "j":
		return 0, 0, errors.New("required an index of history")
	case "e":
		return 0, 0, errors.New("required an index of end edge")
	}

	for _, command := range []string{"l", "t", "h", "?", "help"} {
		if strings.HasPrefix(input, command+" ") {
			return 0, 0, errors.New("invalid arguments")
		}
	}
	if strings.HasPrefix(input, "s ") {
		index, err := parseNaturalNumber(strings.TrimPrefix(input, "s "))
		return commandSelect, index, err
	}
	if strings.HasPrefix(input, "j ") {
		index, err := parseNaturalNumber(strings.TrimPrefix(input, "j "))
		return commandJump, index, err
	}
	if strings.HasPrefix(input, "e ") {
		index, err := parseNaturalNumber(strings.TrimPrefix(input, "e "))
		return commandEnd, index, err
	}
	return 0, 0, errors.New("invalid command")
}

func parseNaturalNumber(input string) (int, error) {
	if input == "" {
		return 0, errors.New("Not a natural number")
	}
	index, err := strconv.Atoi(input)
	if err != nil || index < 0 {
		return 0, errors.New("Not a natural number")
	}
	return index, nil
}
