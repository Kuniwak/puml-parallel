package gluelaunch

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdfbmc"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue"
	"github.com/Kuniwak/puml-parallel/v14/csdf/gomarkers"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rewrite"
)

// GlueCommand names a glue of the evaluator protocol to start: Evaluator
// its command line, or EvaluatorModule a Python module of a glue and its
// arguments, run from the embedded sources, with Python as its interpreter
// when named.
type GlueCommand struct {
	Evaluator       string
	EvaluatorModule string
	Python          string
}

// Given says whether g names a glue.
func (g GlueCommand) Given() bool { return g.Evaluator != "" || g.EvaluatorModule != "" }

// StartGlue starts the glue g names, reading the environment by env, its
// standard error written to stderr.
func StartGlue(g GlueCommand, env func(string) string, stderr io.Writer) (*glue.Client, error) {
	if g.Evaluator != "" {
		c, err := glue.StartCommandLine(g.Evaluator, stderr)
		if err != nil {
			return nil, fmt.Errorf("-evaluator: %w", err)
		}
		return c, nil
	}
	words, err := glue.SplitCommand(g.EvaluatorModule)
	if err != nil || len(words) == 0 {
		return nil, fmt.Errorf("-evaluator-module expects MODULE [ARGS...], not %q", g.EvaluatorModule)
	}
	python, err := Interpreter(g.Python, env)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	root, err := CacheRoot(env, "CSDFBMC_CACHE")
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	cmd, err := ModuleCommand(python, root, csdfbmc.ModuleServe, words...)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	cmd.Stderr = stderr
	c, err := glue.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("-evaluator-module: %w", err)
	}
	return c, nil
}

// RenderingGlue names the glues a tool reading and writing constructs
// through one glue chooses from (docs/NO_BUILTIN_SYNTAX.md): Go the Go
// glue, its static table in-process, until #431 removes -evaluator-go;
// else the glue of the language the diagram records among Glues, else its
// default (LanguageGlues).
type RenderingGlue struct {
	Go    bool
	Glues GivenGlues
}

// Given says whether r names a glue.
func (r RenderingGlue) Given() bool { return r.Go || r.Glues.Given() }

// Rewrite is source rewritten through the rendering of the glue of the
// language it records, each representation of a diagram declaring them
// through that of the language it records (rewrite.RewriteThrough), or,
// recording none, of the one glue given: the Go glue's table in-process, or a glue started as
// LanguageGlues starts it. No glue, more than one for a diagram recording
// no language, one that does not start or provides no rendering, and a
// diagram it cannot rewrite are a *rendering.Error. given is the post mode
// an option gives, nil for none (rewrite.RewriteThrough).
func Rewrite(r RenderingGlue, env func(string) string, stderr io.Writer, input io.Reader, given *core.PostMode) (string, error) {
	raw, err := io.ReadAll(input)
	if err != nil {
		return "", fmt.Errorf("gluelaunch.Rewrite: %w", err)
	}
	source := string(raw)
	if r.Go {
		return rewrite.RewriteThrough(strings.NewReader(source), rewrite.Only(gomarkers.Glue{}, gomarkers.Reads), given)
	}
	glues := NewLanguageGlues(r.Glues, env, stderr)
	defer glues.Close()
	return rewrite.RewriteThrough(strings.NewReader(source), func(language string) (rendering.Glue, []string, error) {
		g, err := renderingOf(glues, r.Glues, language)
		if err != nil {
			return nil, nil, &rendering.Error{Err: err}
		}
		return g, g.Reads(), nil
	}, given)

}

// renderingOf is the rendering of the glue of language among glues, or,
// language "", of the one glue given (clientOf).
func renderingOf(glues *LanguageGlues, given GivenGlues, language string) (glue.Rendering, error) {
	c, err := clientOf(glues, given, language)
	if err != nil {
		return glue.Rendering{}, err
	}
	return c.Rendering()
}

// clientOf is the glue of language among glues, or, language "", that of
// a diagram recording no language: the one glue given.
func clientOf(glues *LanguageGlues, given GivenGlues, language string) (*glue.Client, error) {
	if language != "" {
		return glues.Of(language)
	}
	one, err := given.only()
	if errors.Is(err, errModuleOnly) {
		return glues.startModule()
	}
	if err != nil {
		return nil, err
	}
	return glues.Of(one)
}

// ClientOf is the glue of language among those r names, not the Go glue's
// table, or, language "", the one glue given (RenderingGlue), started as
// LanguageGlues starts it; close ends it.
func ClientOf(r RenderingGlue, language string, env func(string) string, stderr io.Writer) (c *glue.Client, close func() error, err error) {
	glues := NewLanguageGlues(r.Glues, env, stderr)
	c, err = clientOf(glues, r.Glues, language)
	if err != nil {
		return nil, nil, errors.Join(err, glues.Close())
	}
	return c, glues.Close, nil
}

// Composing is how a tool composes through the glue of the language its
// operands record, among those r names (RenderingGlue), each started when
// first needed; close ends them. Operands recording no language are
// composed through the one glue given.
func Composing(r RenderingGlue, env func(string) string, stderr io.Writer) (c rendering.Composing, close func() error, err error) {
	if r.Go {
		return rendering.ComposingWith(gomarkers.Glue{}), func() error { return nil }, nil
	}
	glues := NewLanguageGlues(r.Glues, env, stderr)
	composingOf := func(l *core.Language) (rendering.Composing, error) {
		name := ""
		if l != nil {
			name = l.Name
		}
		g, err := renderingOf(glues, r.Glues, name)
		if err != nil {
			return rendering.Composing{}, &rendering.Error{Err: err}
		}
		return rendering.ComposingWith(g), nil
	}
	return rendering.Composing{
		Lift: func(f clause.And, role core.Role, recorded *core.Language) (core.Lifted, error) {
			c, err := composingOf(recorded)
			if err != nil {
				return core.Lifted{}, err
			}
			return c.Lift(f, role, recorded)
		},
		Language: func(ds []*core.Diagram) (*core.Language, error) {
			var recorded *core.Language
			for _, d := range ds {
				if d.Language != nil {
					recorded = d.Language
					break
				}
			}
			c, err := composingOf(recorded)
			if err != nil {
				return nil, err
			}
			return c.Language(ds)
		},
		Write: func(d *core.Diagram, l *core.Language) (*core.Diagram, error) {
			c, err := composingOf(l)
			if err != nil {
				return nil, err
			}
			return c.Write(d, l)
		},
		WriteJSON: func(raw []byte) ([]byte, error) { return raw, nil },
	}, glues.Close, nil
}

// SoleClientOf is the glue of a tool reading one diagram, recording the
// language recorded, nil for none, through one glue: that of its language
// among given, else csdfglue-LANG on the PATH, or, recording none, the one
// glue given (ClientOf). Glues given of other languages only are refused:
// none of them would be used. The glue started reports the language the
// diagram records (core.ResolveLanguage); close ends it.
func SoleClientOf(given GivenGlues, recorded *core.Language, env func(string) string, stderr io.Writer) (c *glue.Client, close func() error, err error) {
	language, err := given.LanguageOf(recorded)
	if err != nil {
		return nil, nil, err
	}
	if err := given.covers(language); err != nil {
		return nil, nil, err
	}
	c, close, err = ClientOf(RenderingGlue{Glues: given}, language, env, stderr)
	if err != nil {
		return nil, nil, err
	}
	if _, err := core.ResolveLanguage(recorded, c.Language()); err != nil {
		return nil, nil, errors.Join(err, close())
	}
	return c, close, nil
}

// LanguageOf is the language of the glue of a diagram recording recorded:
// its name; for nil, that of the one glue g gives, "" for the glue of
// -evaluator-module alone, which names none until #431; no glue given, or
// more than one, is an error.
func (g GivenGlues) LanguageOf(recorded *core.Language) (string, error) {
	if recorded != nil {
		return recorded.Name, nil
	}
	language, err := g.only()
	if errors.Is(err, errModuleOnly) {
		return "", nil
	}
	return language, err
}
