// Package glue speaks the evaluator protocol (csdfbmc/protocol.py) to a glue
// run as a command: one JSON request per line on its standard input, one
// JSON answer per line on its standard output: the lint request, which needs
// no values; the guard and post requests; and the optional requests about
// the checks module (checks, decide, apply, ghosts, invariants); and the
// boundaries request, for selecting tests of a guard. Values
// cross in the protocol's tagged encoding (csdf/bmc/value).
package glue

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
)

// Protocol is the protocol of atoms a glue is asked to speak.
const Protocol = 3

// Client is a glue started as a command, after its hello agreed on the
// protocol.
type Client struct {
	// wait waits for the glue to end once its input is closed.
	wait     func() error
	in       io.WriteCloser
	out      *bufio.Scanner
	language string
	supports []Op
	provides []string
	markers  string
	reads    []string
}

// StartCommandLine starts the glue the command line names, read into words
// by SplitCommand, its standard error written to stderr.
func StartCommandLine(line string, stderr io.Writer) (*Client, error) {
	words, err := SplitCommand(line)
	if err != nil {
		return nil, fmt.Errorf("glue.StartCommandLine: %w", err)
	}
	if len(words) == 0 {
		return nil, errors.New("glue.StartCommandLine: the command line of a glue is empty")
	}
	cmd := exec.Command(words[0], words[1:]...)
	cmd.Stderr = stderr
	return Start(cmd)
}

// Start runs cmd as a glue and greets it; a glue that does not speak the
// protocol is refused and stopped.
func Start(cmd *exec.Cmd) (*Client, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("glue.Start: %w", err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("glue.Start: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("glue.Start: cannot run the glue %s: %w", cmd.Path, err)
	}
	c, err := connect(in, out, cmd.Wait)
	if err != nil {
		return nil, fmt.Errorf("glue.Start: %w", err)
	}
	return c, nil
}

// connect greets the glue written to by in and read from by out, wait
// waiting for it to end once in is closed; a glue that does not speak the
// protocol is refused and stopped.
func connect(in io.WriteCloser, out io.Reader, wait func() error) (*Client, error) {
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 64*1024*1024)
	c := &Client{wait: wait, in: in, out: sc}
	var hello struct {
		Language string   `json:"language"`
		Protocol int      `json:"protocol"`
		Supports []Op     `json:"supports"`
		Provides []string `json:"provides"`
		Markers  string   `json:"markers"`
		Reads    []string `json:"reads"`
		Error    *string  `json:"error"`
	}
	if err := c.request(map[string]any{"op": OpHello, "protocol": Protocol}, &hello); err != nil {
		c.Close()
		return nil, err
	}
	var err error
	switch {
	case hello.Error != nil:
		err = fmt.Errorf("the glue refused the hello: %s", *hello.Error)
	case hello.Protocol != Protocol:
		err = fmt.Errorf("the glue speaks protocol %d, not %d", hello.Protocol, Protocol)
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	c.language, c.supports = hello.Language, hello.Supports
	c.provides, c.markers, c.reads = hello.Provides, hello.Markers, hello.Reads
	if c.provides == nil {
		c.provides = []string{"evaluation"}
	}
	return c, nil
}

// Language is the language the glue's hello named.
func (c *Client) Language() string { return c.language }

// Supports reports whether the glue's hello listed op among the optional
// requests it answers.
func (c *Client) Supports(op Op) bool { return slices.Contains(c.supports, op) }

// Provides reports whether the glue's hello listed service among the
// services it provides, evaluation alone when it listed none
// (docs/GLUE_CAPABILITIES.md, Services).
func (c *Client) Provides(service string) bool { return slices.Contains(c.provides, service) }

// RequireServices refuses c unless it provides each of services, naming
// the first it lacks.
func (c *Client) RequireServices(services ...string) error {
	for _, service := range services {
		if !c.Provides(service) {
			return fmt.Errorf("the %s glue does not provide %s", c.language, service)
		}
	}
	return nil
}

// RequireLanguage refuses c unless it reads language.
func (c *Client) RequireLanguage(language string) error {
	if c.language != language {
		return fmt.Errorf("the glue reads %s, not %s", c.language, language)
	}
	return nil
}

// Lint returns why the glue does not read atom in role, "guard" or "post",
// or "" when it does; an error is a glue that answered with one, or did not
// answer.
func (c *Client) Lint(atom clause.AtomWire, role string) (string, error) {
	why, err := c.lint(OpLint, atom, role)
	if err != nil {
		return "", fmt.Errorf("glue.Client.Lint: %w", err)
	}
	return why, nil
}

// LintFunction returns why the glue does not read atom, a next-state
// function, in role, "post", or "" when it does: the lint_function request,
// answered as lint is.
func (c *Client) LintFunction(atom clause.AtomWire, role string) (string, error) {
	why, err := c.lint(OpLintFunction, atom, role)
	if err != nil {
		return "", fmt.Errorf("glue.Client.LintFunction: %w", err)
	}
	return why, nil
}

// lint asks the glue op, lint or lint_function, of atom in role.
func (c *Client) lint(op Op, atom clause.AtomWire, role string) (string, error) {
	var answer struct {
		OK    *bool   `json:"ok"`
		Why   string  `json:"why"`
		Error *string `json:"error"`
	}
	if err := c.request(map[string]any{"op": op, "atom": atom, "role": role}, &answer); err != nil {
		return "", err
	}
	return Verdict{Yes: answer.OK, Why: answer.Why, Error: answer.Error}.WhyNot(op, "ok")
}

// Holding is what the symmetric and module_symmetric requests say of what
// may hold an ID besides the params and the maps: Fields, the fields that
// may; ScalarFields, those of them that may be an ID itself; Valued, the
// maps whose values may; Records, those of them whose values are records
// or collections, never an ID itself; Scalars, the params that may be an
// ID itself, not a collection or a record holding one. An argument is
// named by its index (int) or its name (string); a nil list is left out
// of the request, which the glue takes at its safe side: every field,
// every field an ID, every map valued, no map of records, every param an
// ID.
type Holding[A comparable] struct {
	Fields       []string
	ScalarFields []string
	Valued       []A
	Records      []A
	Scalars      []A
}

// into adds h to request.
func (h Holding[A]) into(request map[string]any) map[string]any {
	if h.Fields != nil {
		request["fields"] = h.Fields
	}
	if h.ScalarFields != nil {
		request["scalar_fields"] = h.ScalarFields
	}
	if h.Valued != nil {
		request["valued"] = h.Valued
	}
	if h.Records != nil {
		request["records"] = h.Records
	}
	if h.Scalars != nil {
		request["scalars"] = h.Scalars
	}
	return request
}

// Symmetric returns how atom tells apart two IDs of a group of groups,
// which its arguments params range over and its arguments maps are keyed
// by, h saying more of what may hold one, or "" when it does not; an
// error is a glue whose hello does not list symmetric, or that answered
// with one.
func (c *Client) Symmetric(atom clause.AtomWire, params, maps []int, h Holding[int], groups [][]string) (string, error) {
	if !c.Supports(OpSymmetric) {
		return "", fmt.Errorf("glue.Client.Symmetric: %s does not answer symmetric", c.named())
	}
	why, err := c.symmetric(OpSymmetric, h.into(map[string]any{"atom": atom, "params": params, "maps": maps, "groups": groups}))
	if err != nil {
		return "", fmt.Errorf("glue.Client.Symmetric: %w", err)
	}
	return why, nil
}

// ModuleSymmetric returns how the checks module tells apart two IDs of a
// group of groups, which names range over and maps are keyed by, h saying
// more of what may hold one, or "" when it does not; an error is a glue
// whose hello does not list module_symmetric, or that answered with one.
func (c *Client) ModuleSymmetric(names, maps []string, h Holding[string], groups [][]string) (string, error) {
	if !c.Supports(OpModuleSymmetric) {
		return "", fmt.Errorf("glue.Client.ModuleSymmetric: %s does not answer module_symmetric", c.named())
	}
	why, err := c.symmetric(OpModuleSymmetric, h.into(map[string]any{"names": names, "maps": maps, "groups": groups}))
	if err != nil {
		return "", fmt.Errorf("glue.Client.ModuleSymmetric: %w", err)
	}
	return why, nil
}

// named is the glue as a message names it: by its language, if it names
// one.
func (c *Client) named() string {
	if c.language == "" {
		return "the glue, which names no language,"
	}
	return "the " + c.language + " glue"
}

// symmetric is the answer to request, of op symmetric or
// module_symmetric: "" when it is symmetric, or why not.
func (c *Client) symmetric(op Op, request map[string]any) (string, error) {
	request["op"] = op
	var answer struct {
		Symmetric *bool   `json:"symmetric"`
		Why       string  `json:"why"`
		Error     *string `json:"error"`
	}
	if err := c.request(request, &answer); err != nil {
		return "", err
	}
	return Verdict{Yes: answer.Symmetric, Why: answer.Why, Error: answer.Error}.WhyNot(op, "symmetric")
}

// Verdict is an answer saying yes, or no and why, or an error: the ok of
// lint and lint_function, the symmetric of symmetric and module_symmetric.
// Yes is nil when the answer says neither.
type Verdict struct {
	Yes   *bool
	Why   string
	Error *string
}

// WhyNot is "" when v says yes, or why not; an error when v is an error,
// says neither yes nor an error, or says no without why. op names the
// request in a message, and yes the field saying yes.
func (v Verdict) WhyNot(op Op, yes string) (string, error) {
	switch {
	case v.Error != nil:
		return "", fmt.Errorf("an error: %s", *v.Error)
	case v.Yes == nil:
		return "", fmt.Errorf("the answer to %s says neither %s nor an error", op, yes)
	case *v.Yes:
		return "", nil
	case v.Why == "":
		return "", fmt.Errorf("the answer to %s is not %s but says no why", op, yes)
	}
	return v.Why, nil
}

// Close ends the glue's input, which ends the glue, reads what it still
// writes, so that it is not left blocked on a full pipe, and waits for it;
// an error is a glue that did not end well.
func (c *Client) Close() error {
	c.in.Close()
	for c.out.Scan() {
	}
	if err := c.wait(); err != nil {
		return fmt.Errorf("glue.Client.Close: %w", err)
	}
	return nil
}

// errEndedWithoutAnswering is a glue that ended before it answered, whether
// it is found while the request is written or while the answer is read.
var errEndedWithoutAnswering = errors.New("the glue ended without answering")

func (c *Client) request(request any, answer any) error {
	b, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if _, err := c.in.Write(append(b, '\n')); err != nil {
		if errors.Is(err, syscall.EPIPE) {
			return errEndedWithoutAnswering
		}
		return fmt.Errorf("cannot write to the glue: %w", err)
	}
	if !c.out.Scan() {
		if err := c.out.Err(); err != nil {
			return fmt.Errorf("cannot read the glue's answer: %w", err)
		}
		return errEndedWithoutAnswering
	}
	if err := json.Unmarshal(c.out.Bytes(), answer); err != nil {
		return fmt.Errorf("the glue answered %q, not a JSON answer: %w", c.out.Text(), err)
	}
	return nil
}

// SplitCommand reads a command line into words as csdfirbmc reads
// --evaluator (Python's shlex.split): words apart by blanks, single quotes
// keeping everything, double quotes keeping all but a backslash before " or
// \, and a backslash outside quotes keeping the next character.
func SplitCommand(line string) ([]string, error) {
	var words []string
	var word strings.Builder
	inWord := false
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case r == ' ' || r == '\t' || r == '\r' || r == '\n':
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		case r == '\'':
			inWord = true
			j := slices.Index(rs[i+1:], '\'')
			if j < 0 {
				return nil, fmt.Errorf("glue.SplitCommand: %q has no closing single quote", line)
			}
			word.WriteString(string(rs[i+1 : i+1+j]))
			i += j + 1
		case r == '"':
			inWord = true
			closed := false
			for i++; i < len(rs); i++ {
				if rs[i] == '"' {
					closed = true
					break
				}
				if rs[i] == '\\' && i+1 < len(rs) && strings.ContainsRune(`"\`, rs[i+1]) {
					i++
				}
				word.WriteRune(rs[i])
			}
			if !closed {
				return nil, fmt.Errorf("glue.SplitCommand: %q has no closing double quote", line)
			}
		case r == '\\':
			inWord = true
			if i+1 == len(rs) {
				return nil, fmt.Errorf("glue.SplitCommand: %q ends in a backslash", line)
			}
			i++
			word.WriteRune(rs[i])
		default:
			inWord = true
			word.WriteRune(r)
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words, nil
}

// VerdictAnswer is the answer a glue writes of a verdict over field, as
// WhyNot reads it: {field: true} when why is "", else {field: false,
// "why": why}.
func VerdictAnswer(field, why string) ([]byte, error) {
	if why == "" {
		return json.Marshal(map[string]bool{field: true})
	}
	return json.Marshal(map[string]any{field: false, "why": why})
}
