package csdfbmc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
)

// LanguageGlues are the glues a run reads each language through
// (docs/GLUE_COMMANDS.md, Naming a glue, Default glues): the glue given for
// a language, its hello checked to report it, else the module given, until
// #431 removes -evaluator-module, if its hello reports the language, else
// csdfglue-LANG on the PATH, started with no argument. Each is started the
// first time its language is asked, and once.
type LanguageGlues struct {
	given  GivenGlues
	env    func(string) string
	stderr io.Writer
	// byLanguage are the glues started, by their language.
	byLanguage map[string]*glue.Client
	order      []*glue.Client
	// module is the glue of -evaluator-module once started, and
	// moduleFailed why it could not be.
	module       *glue.Client
	moduleTried  bool
	moduleFailed error
}

// NewLanguageGlues are the language glues of the glues given, reading the
// environment, PATH among it, by env, their standard error written to
// stderr.
func NewLanguageGlues(given GivenGlues, env func(string) string, stderr io.Writer) *LanguageGlues {
	return &LanguageGlues{given: given, env: env, stderr: stderr, byLanguage: map[string]*glue.Client{}}
}

// languageName is the grammar of a language wherever it is read.
var languageName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidLanguage refuses a language not of the grammar [a-z0-9][a-z0-9-]*.
func ValidLanguage(language string) error {
	if !languageName.MatchString(language) {
		return fmt.Errorf("the language %q is not of the grammar [a-z0-9][a-z0-9-]*", language)
	}
	return nil
}

// Of is the glue of language.
func (g *LanguageGlues) Of(language string) (*glue.Client, error) {
	if err := ValidLanguage(language); err != nil {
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

func (g *LanguageGlues) start(language string) (*glue.Client, error) {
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

// startModule starts the glue of -evaluator-module, or the one given with
// no language, once, if given.
func (g *LanguageGlues) startModule() (*glue.Client, error) {
	command := GlueCommand{Evaluator: g.given.Unnamed, EvaluatorModule: g.given.EvaluatorModule, Python: g.given.Python}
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

// startDefault starts csdfglue-LANG of language, found on the PATH.
func (g *LanguageGlues) startDefault(language string) (*glue.Client, error) {
	name := "csdfglue-" + language
	path, err := lookPath(name, g.env("PATH"))
	if err != nil {
		return nil, &GlueNotFoundError{Err: fmt.Errorf("no glue given reports the language %s, and %w", language, err)}
	}
	cmd := exec.Command(path)
	cmd.Stderr = g.stderr
	c, err := glue.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	g.order = append(g.order, c)
	if err := c.RequireLanguage(language); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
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
	Evaluators      map[string]string
	EvaluatorModule string
	Python          string
	// Unnamed is a glue given with no language, chosen by the language
	// its hello reports, as EvaluatorModule is: the -evaluator CMD of a
	// tool not yet taking LANG=CMD (Alone).
	Unnamed string
}

// errUnnamedOnly says the one glue given names no language: the
// -evaluator-module, or the -evaluator CMD of a tool not yet taking
// LANG=CMD, until #431.
var errUnnamedOnly = errors.New("the one glue given names no language")

// only is the language of the one glue g gives, refusing none or more
// than one: the glue of a diagram recording no language.
func (g GivenGlues) only() (string, error) {
	if len(g.Evaluators) == 1 && g.EvaluatorModule == "" && g.Unnamed == "" {
		for lang := range g.Evaluators {
			return lang, nil
		}
	}
	if len(g.Evaluators) == 0 && (g.EvaluatorModule != "" || g.Unnamed != "") {
		return "", errUnnamedOnly
	}
	if len(g.Evaluators) == 0 {
		return "", &GlueNotFoundError{Err: errors.New("the diagram records no language, and not one glue is given to read it in: give one glue, or record the language (csdflint -rewrite)")}
	}
	return "", errors.New("the diagram records no language, and more than one glue is given to read it in: give one glue, or record the language (csdflint -rewrite)")
}

// Only is the one glue g gives, refusing none or more than one: the glue
// csdfirbmc reads every clause through, until it takes --evaluator
// LANG=CMD.
func (g GivenGlues) Only() (GlueCommand, error) {
	given := len(g.Evaluators)
	if g.EvaluatorModule != "" {
		given++
	}
	if g.Unnamed != "" {
		given++
	}
	if given != 1 {
		return GlueCommand{}, fmt.Errorf("%d glues are given, not one", given)
	}
	for _, line := range g.Evaluators {
		return GlueCommand{Evaluator: line}, nil
	}
	return GlueCommand{Evaluator: g.Unnamed, EvaluatorModule: g.EvaluatorModule, Python: g.Python}, nil
}

// Given says whether g gives a glue.
func (g GivenGlues) Given() bool {
	return len(g.Evaluators) > 0 || g.EvaluatorModule != "" || g.Unnamed != ""
}

// Alone are the glues given of c alone.
func (c GlueCommand) Alone() GivenGlues {
	return GivenGlues{EvaluatorModule: c.EvaluatorModule, Python: c.Python, Unnamed: c.Evaluator}
}

// covers refuses glues g gives, all named, none of language: a tool
// reading one diagram of language would use none of them.
func (g GivenGlues) covers(language string) error {
	if language == "" || len(g.Evaluators) == 0 || g.EvaluatorModule != "" || g.Unnamed != "" {
		return nil
	}
	if _, ok := g.Evaluators[language]; ok {
		return nil
	}
	langs := make([]string, 0, len(g.Evaluators))
	for l := range g.Evaluators {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	return fmt.Errorf("the diagram records the language %s, but the glue given reads %s", language, strings.Join(langs, ", "))
}

// GlueNotFoundError says no glue is found of a diagram: none of its
// language is given or on the PATH, or it records none and none is given.
// A glue found but not starting, or not of the language, is no such error.
type GlueNotFoundError struct{ Err error }

func (e *GlueNotFoundError) Error() string { return e.Err.Error() }

func (e *GlueNotFoundError) Unwrap() error { return e.Err }
