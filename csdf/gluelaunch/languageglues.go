package gluelaunch

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
)

// LanguageGlues are the glues a run reads each language through
// (docs/GLUE_PROTOCOL.md, Naming a glue, Default glues): the glue given for
// a language, its hello checked to report it, else the module given, until
// #431 removes -evaluator-module, if its hello reports the language, else
// csdfglue-LANG on the PATH, started with no argument. Each is started the
// first time its language is asked, and once.
type LanguageGlues struct {
	given  GivenGlues
	env    func(string) string
	stderr io.Writer
	// byLanguage are the glues started, by their language.
	byLanguage map[string]*protocol.Client
	order      []*protocol.Client
	// module is the glue of -evaluator-module once started, and
	// moduleFailed why it could not be.
	module       *protocol.Client
	moduleTried  bool
	moduleFailed error
}

// NewLanguageGlues are the language glues of the glues given, reading the
// environment, PATH among it, by env, their standard error written to
// stderr.
func NewLanguageGlues(given GivenGlues, env func(string) string, stderr io.Writer) *LanguageGlues {
	return &LanguageGlues{given: given, env: env, stderr: stderr, byLanguage: map[string]*protocol.Client{}}
}

// Of is the glue of language.
func (g *LanguageGlues) Of(language string) (*protocol.Client, error) {
	if err := protocol.ValidLanguage(language); err != nil {
		return nil, err
	}
	if c, ok := g.byLanguage[language]; ok {
		return c, nil
	}
	c, err := g.start(language)
	if err != nil {
		return nil, err
	}
	g.byLanguage[language] = c
	return c, nil
}

func (g *LanguageGlues) start(language string) (*protocol.Client, error) {
	if line, ok := g.given.Evaluators[language]; ok {
		c, err := StartGlue(GlueCommand{Evaluator: line}, g.env, g.stderr)
		if err != nil {
			return nil, err
		}
		g.order = append(g.order, c)
		if c.Language() != language {
			return nil, fmt.Errorf("the glue given for %s reports the language %s", language, c.Language())
		}
		return c, nil
	}
	if m, err := g.startModule(); err != nil {
		return nil, err
	} else if m != nil && m.Language() == language {
		return m, nil
	}
	return g.startDefault(language)
}

// startModule starts the glue of -evaluator-module once, if given.
func (g *LanguageGlues) startModule() (*protocol.Client, error) {
	command := GlueCommand{EvaluatorModule: g.given.EvaluatorModule, Python: g.given.Python}
	if !command.Given() || g.moduleTried {
		return g.module, g.moduleFailed
	}
	g.moduleTried = true
	c, err := StartGlue(command, g.env, g.stderr)
	if err != nil {
		g.moduleFailed = err
		return nil, err
	}
	g.order = append(g.order, c)
	g.module = c
	return c, nil
}

// startDefault starts csdfglue-LANG of language, found on the PATH
// (StartDefaultGlue).
func (g *LanguageGlues) startDefault(language string) (*protocol.Client, error) {
	c, err := StartDefaultGlue(language, g.env, g.stderr)
	if c != nil {
		g.order = append(g.order, c)
	}
	return c, err
}

// StartDefaultGlue starts csdfglue-LANG of language, found on the PATH env
// reads, its standard error written to stderr, and refuses one whose hello
// reports another language; a glue that starts is returned with the error,
// for the caller to end.
func StartDefaultGlue(language string, env func(string) string, stderr io.Writer) (*protocol.Client, error) {
	name := "csdfglue-" + language
	path, err := lookPath(name, env("PATH"))
	if err != nil {
		return nil, &GlueNotFoundError{Err: fmt.Errorf("no glue given reports the language %s, and %w", language, err)}
	}
	cmd := exec.Command(path)
	cmd.Stderr = stderr
	c, err := protocol.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := c.RequireLanguage(language); err != nil {
		return c, fmt.Errorf("%s: %w", name, err)
	}
	return c, nil
}

// lookPath is the executable name in the first entry of path, a list of
// directories, that holds one; an entry that is not absolute is skipped.
func lookPath(name, path string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%s is not on the PATH", name)
}

// Close ends every glue started, in the order they were started.
func (g *LanguageGlues) Close() error {
	var errs []error
	for _, c := range g.order {
		errs = append(errs, c.Close())
	}
	return errors.Join(errs...)
}

// GivenGlues are the glues a run is given: Evaluators the command line of
// the glue of each language, as -evaluator LANG=CMD gives it, and
// EvaluatorModule a Python module of a glue, with Python its interpreter
// when named, until #431 removes -evaluator-module.
type GivenGlues struct {
	Evaluators      protocol.Lines
	EvaluatorModule string
	Python          string
}

// errModuleOnly says the one glue given names no language: the
// -evaluator-module, until #431.
var errModuleOnly = errors.New("the one glue given names no language")

// only is the language of the one glue g gives, refusing none or more
// than one: the glue of a diagram recording no language.
func (g GivenGlues) only() (string, error) {
	if len(g.Evaluators) == 1 && g.EvaluatorModule == "" {
		for lang := range g.Evaluators {
			return lang, nil
		}
	}
	if len(g.Evaluators) == 0 && g.EvaluatorModule != "" {
		return "", errModuleOnly
	}
	if len(g.Evaluators) == 0 {
		return "", &GlueNotFoundError{Err: errors.New("the diagram records no language, and not one glue is given to read it in: give one glue, or record the language (csdflint -rewrite)")}
	}
	return "", errors.New("the diagram records no language, and more than one glue is given to read it in: give one glue, or record the language (csdflint -rewrite)")
}

// ForEveryLanguage is g, whatever the language: the glues of a tool that
// lifts every diagram, a prose version's among them, through the glue of
// the language it records.
func (g GivenGlues) ForEveryLanguage(string) GivenGlues { return g }

// Given says whether g gives a glue.
func (g GivenGlues) Given() bool {
	return len(g.Evaluators) > 0 || g.EvaluatorModule != ""
}

// covers refuses glues g gives, all named, none of language: a tool
// reading one diagram of language would use none of them.
func (g GivenGlues) covers(language string) error {
	if language == "" || len(g.Evaluators) == 0 || g.EvaluatorModule != "" {
		return nil
	}
	if _, ok := g.Evaluators[language]; ok {
		return nil
	}
	return fmt.Errorf("the diagram records the language %s, but the glue given reads %s", language, strings.Join(g.Evaluators.Languages(), ", "))
}

// GlueNotFoundError says no glue is found of a diagram: none of its
// language is given or on the PATH, or it records none and none is given.
// A glue found but not starting, or not of the language, is no such error.
type GlueNotFoundError struct{ Err error }

func (e *GlueNotFoundError) Error() string { return e.Err.Error() }

func (e *GlueNotFoundError) Unwrap() error { return e.Err }
