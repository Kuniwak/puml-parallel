package gluelaunch

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// ErrConventionRefused is a glue refusing --convention as an option it
// does not know: to csdfiremit it has no file of the convention.
var ErrConventionRefused = errors.New("the glue does not know --convention")

// unknownConvention are what the parsers of options of Go and of Python
// say of --convention, an option they do not know.
var unknownConvention = []string{
	"flag provided but not defined: -convention",
	"unrecognized arguments: --convention",
}

// AskConvention is the name the glue command prints for --convention, ""
// for none (docs/COMPILED_MODEL.md, The file of the convention). A glue
// exiting 2 with its parser's message of an unknown --convention is
// ErrConventionRefused; any other failure is an error carrying its
// standard error.
func AskConvention(command string) (string, error) {
	cmd := exec.Command(command, "--convention")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 2 {
		for _, said := range unknownConvention {
			if strings.Contains(stderr.String(), said) {
				return "", ErrConventionRefused
			}
		}
	}
	if err != nil {
		return "", fmt.Errorf("%s --convention: %w: %s", command, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// CommandAlone is the command of the glue of language when its command
// line is the command alone: the one g gives, else csdfglue-LANG found on
// the PATH of env. ok is false for a command line with arguments, and for
// no glue given and none on the PATH, which starting the glue reports.
func (g GivenGlues) CommandAlone(language string, env func(string) string) (command string, ok bool, err error) {
	if line, given := g.Evaluators[language]; given {
		words, err := protocol.SplitCommand(line)
		if err != nil {
			return "", false, fmt.Errorf("-evaluator %s=%s: %w", language, line, err)
		}
		if len(words) != 1 {
			return "", false, nil
		}
		return words[0], true, nil
	}
	path, err := lookPath("csdfglue-"+language, env("PATH"))
	return path, err == nil, nil
}

// WithConvention is given with the file of the convention of the glue of
// the diagram recording recorded, nil for none, named to it as DEFS, for
// emit and build (docs/COMPILED_MODEL.md, The file of the convention).
// When the glue's command line is its command alone (CommandAlone), the
// command is asked --convention (AskConvention), and the file of that name
// in the current directory becomes its argument. note says what was
// named, "" for nothing to say. The glue is that of the language
// LanguageOf gives, as SoleClientOf's, and the glue of -evaluator-module
// alone is left as given. A name that is not a regular file is an error.
func WithConvention(given GivenGlues, recorded *core.Language, env func(string) string) (with GivenGlues, note string, err error) {
	language, err := given.LanguageOf(recorded)
	if err != nil || language == "" {
		return given, "", err
	}
	command, ok, err := given.CommandAlone(language, env)
	if err != nil || !ok {
		return given, "", err
	}
	name := filepath.Base(command)
	file, err := AskConvention(command)
	switch {
	case errors.Is(err, ErrConventionRefused):
		return given, fmt.Sprintf("DEFS: none (%s does not answer --convention; no file of the convention was included)", name), nil
	case err != nil:
		return given, "", err
	case file == "":
		return given, "", nil
	}
	info, err := os.Stat(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return given, "", nil
	case err != nil:
		return given, "", fmt.Errorf("the file of %s's convention: %w", name, err)
	case !info.Mode().IsRegular():
		return given, "", fmt.Errorf("the file of %s's convention, %s, is not a regular file", name, file)
	}
	defs := "./" + file
	with = given
	with.Evaluators = maps.Clone(given.Evaluators)
	if with.Evaluators == nil {
		with.Evaluators = protocol.Lines{}
	}
	with.Evaluators[language] = protocol.ShellQuote(command) + " " + protocol.ShellQuote(defs)
	return with, fmt.Sprintf("DEFS: %s (the file of %s's convention)", defs, name), nil
}
