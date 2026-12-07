package csdfbmc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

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
		return nil, fmt.Errorf("no glue given reports the language %s, and %w", language, err)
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

// Alone are the glues given of c alone.
func (c GlueCommand) Alone() GivenGlues {
	return GivenGlues{EvaluatorModule: c.EvaluatorModule, Python: c.Python, Unnamed: c.Evaluator}
}
