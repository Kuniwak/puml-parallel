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
// (docs/GLUE_COMMANDS.md, Default glues): a glue given serves the language
// its hello reports, and a language no glue given serves is served by
// csdfglue-LANG on the PATH, started with no argument. The glues given are
// started together the first time a language is asked, a default the first
// time its language is, and each once.
type LanguageGlues struct {
	given  []GlueCommand
	env    func(string) string
	stderr io.Writer
	// byLanguage are the glues started, by the language each reports.
	byLanguage map[string]*glue.Client
	order      []*glue.Client
	// startedGiven says whether the glues given were started, and failed
	// why they could not be.
	startedGiven bool
	failed       error
}

// NewLanguageGlues are the language glues of the glues given, reading the
// environment, PATH among it, by env, their standard error written to
// stderr.
func NewLanguageGlues(given []GlueCommand, env func(string) string, stderr io.Writer) *LanguageGlues {
	return &LanguageGlues{given: given, env: env, stderr: stderr, byLanguage: map[string]*glue.Client{}}
}

// languageName is the grammar of a language wherever it is read.
var languageName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Of is the glue of language: the glue given whose hello reports it, else
// csdfglue-LANG on the PATH.
func (g *LanguageGlues) Of(language string) (*glue.Client, error) {
	if !languageName.MatchString(language) {
		return nil, fmt.Errorf("the language %q is not of the grammar [a-z0-9][a-z0-9-]*", language)
	}
	if err := g.startGiven(); err != nil {
		return nil, err
	}
	if c, ok := g.byLanguage[language]; ok {
		return c, nil
	}
	c, err := g.startDefault(language)
	if err != nil {
		return nil, err
	}
	g.byLanguage[language] = c
	return c, nil
}

// startGiven starts the glues given, once, each by the language its hello
// reports; two of one language are refused.
func (g *LanguageGlues) startGiven() error {
	if g.startedGiven {
		return g.failed
	}
	g.startedGiven = true
	for _, command := range g.given {
		c, err := StartGlue(command, g.env, g.stderr)
		if err != nil {
			g.failed = err
			return err
		}
		g.order = append(g.order, c)
		if _, ok := g.byLanguage[c.Language()]; ok {
			g.failed = fmt.Errorf("two glues given report the language %s: give one glue of each language", c.Language())
			return g.failed
		}
		g.byLanguage[c.Language()] = c
	}
	return nil
}

// startDefault starts csdfglue-LANG of language, found on the PATH.
func (g *LanguageGlues) startDefault(language string) (*glue.Client, error) {
	name := "csdfglue-" + language
	path, err := lookPath(name, g.env("PATH"))
	if err != nil {
		return nil, fmt.Errorf("no glue given reports the language %s, and %w: give its glue by -evaluator, or install %s", language, err, name)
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
