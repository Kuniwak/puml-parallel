package gluelaunch

import (
	"errors"
	"fmt"
	"io"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/csdf/rendering"
)

// WithSpelling runs f with the lift and the spell Spelling gives, and
// ends the glues they started after f.
func WithSpelling(given GivenGlues, env func(string) string, stderr io.Writer, f func(coreio.Lift, core.Spell) error) error {
	lift, spell, end := Spelling(given, env, stderr)
	return errors.Join(f(lift, spell), end())
}

// Spelling is the lift that reads the markers of a diagram
// (rendering.LiftRecorded) and the spell that writes a clause lifted so
// back as its diagram spells it (rendering.SpellRecorded): those of a
// diagram recording a language through its glue, the glue given whose hello
// reports it, else csdfglue-LANG on the PATH (LanguageGlues), reading the
// environment by env and writing its standard error to stderr, started and
// asked for rendering only when such a diagram is met
// (docs/NO_BUILTIN_SYNTAX.md, Display); and end, which ends the glues they
// started, for a caller to call once it is done with both. A language no
// glue serves, a glue that does not start and one providing no rendering
// are a *rendering.Error.
func Spelling(given GivenGlues, env func(string) string, stderr io.Writer) (lift coreio.Lift, spell core.Spell, end func() error) {
	glues := &languageRenderings{glues: NewLanguageGlues(given, env, stderr), rendered: map[string]rendering.Glue{}}
	return liftAndSpell(glues.rendering, glues.glues.Close)
}

// languageRenderings are the renderings of the glues of LanguageGlues, each
// asked once.
type languageRenderings struct {
	glues    *LanguageGlues
	rendered map[string]rendering.Glue
	failed   map[string]error
}

// rendering is the rendering of the glue of the language l.
func (r *languageRenderings) rendering(l *core.Language) (rendering.Glue, error) {
	if g, ok := r.rendered[l.Name]; ok {
		return g, nil
	}
	if err, ok := r.failed[l.Name]; ok {
		return nil, err
	}
	g, err := r.start(l)
	if err != nil {
		if r.failed == nil {
			r.failed = map[string]error{}
		}
		r.failed[l.Name] = err
		return nil, err
	}
	r.rendered[l.Name] = g
	return g, nil
}

func (r *languageRenderings) start(l *core.Language) (rendering.Glue, error) {
	client, err := r.glues.Of(l.Name)
	if err != nil {
		return nil, &rendering.Error{Err: fmt.Errorf("%w: %w", &NoGlueError{Language: *l}, err)}
	}
	rendered, err := client.Rendering()
	if err != nil {
		return nil, &rendering.Error{Err: err}
	}
	return rendered, nil
}

// liftAndSpell are the lift and the spell of a diagram's markers, those of
// a language read through the rendering renderingOf gives,
// and end.
func liftAndSpell(renderingOf func(*core.Language) (rendering.Glue, error), end func() error) (coreio.Lift, core.Spell, func() error) {
	lifted := func(c clause.And, role core.Role, l *core.Language) (core.Lifted, error) {
		r, err := renderingOf(l)
		if err != nil {
			return core.Lifted{}, err
		}
		return rendering.LiftWith(r)(c, role, l)
	}
	spelled := func(c clause.And, role core.Role, l *core.Language) (clause.And, error) {
		r, err := renderingOf(l)
		if err != nil {
			return clause.And{}, err
		}
		return rendering.SpellWith(r)(c, role, l)
	}
	return rendering.LiftRecorded(lifted), rendering.SpellRecorded(spelled), end
}

// GlueOf names the glue the markers of a diagram recording the language l
// are read through; the zero GlueCommand names csdfglue-LANG on the PATH.
type GlueOf func(l *core.Language) GlueCommand

// WithSpellingBy runs f with the lift and the spell SpellingBy gives, and
// ends the glues they started after f.
func WithSpellingBy(glueOf GlueOf, env func(string) string, stderr io.Writer, f func(coreio.Lift, core.Spell) error) error {
	lift, spell, end := SpellingBy(glueOf, env, stderr)
	return errors.Join(f(lift, spell), end())
}

// SpellingBy is the lift and the spell Spelling gives, the markers of a
// diagram recording a language read through the glue glueOf
// names for it, each glue started once, when first needed; and end, which
// ends every glue they started.
func SpellingBy(glueOf GlueOf, env func(string) string, stderr io.Writer) (lift coreio.Lift, spell core.Spell, end func() error) {
	glues := &recordedGlues{glueOf: glueOf, env: env, stderr: stderr, started: map[GlueCommand]*recordedGlue{}}
	return liftAndSpell(glues.rendering, glues.close)
}

// NoGlueError refuses a diagram recording Language, whose
// markers only its glue reads, when no glue of it is given.
type NoGlueError struct{ Language core.Language }

func (e *NoGlueError) Error() string {
	return fmt.Sprintf("the diagram records the language %s %s, whose markers only its glue reads", e.Language.Name, e.Language.Version)
}

// recordedGlues are the glues the markers of the languages
// are read by: each glue glueOf names, started, and asked for rendering,
// when first needed.
type recordedGlues struct {
	glueOf  GlueOf
	env     func(string) string
	stderr  io.Writer
	started map[GlueCommand]*recordedGlue
	// order is the glues started, in the order they were first needed.
	order []*recordedGlue
}

// rendering is the glue of the language l, which a diagram
// records (recordedGlue.rendering).
func (gs *recordedGlues) rendering(l *core.Language) (rendering.Glue, error) {
	command := gs.glueOf(l)
	r, ok := gs.started[command]
	if !ok {
		r = &recordedGlue{command: command, env: gs.env, stderr: gs.stderr}
		gs.started[command] = r
		gs.order = append(gs.order, r)
	}
	return r.rendering(l)
}

// close ends every glue started, in the order they were first needed.
func (gs *recordedGlues) close() error {
	var errs []error
	for _, r := range gs.order {
		errs = append(errs, r.close())
	}
	return errors.Join(errs...)
}

// recordedGlue is a glue a tool reading constructs reads the markers of a
// language by: the glue command names, started, and asked
// for rendering, when first needed.
type recordedGlue struct {
	command  GlueCommand
	env      func(string) string
	stderr   io.Writer
	started  *protocol.Client
	rendered rendering.Glue
	// failed is why the glue gives no rendering, once it was asked.
	failed error
}

// rendering is the glue of the language l, which a
// diagram records; a glue not given, one that does not start and one
// providing no rendering are a *rendering.Error, the same on every call.
func (r *recordedGlue) rendering(l *core.Language) (rendering.Glue, error) {
	if r.rendered == nil && r.failed == nil {
		r.rendered, r.failed = r.start(l)
	}
	return r.rendered, r.failed
}

// startGlue starts the glue command names, else csdfglue-LANG of l on the
// PATH (StartDefaultGlue).
func (r *recordedGlue) startGlue(l *core.Language) (*protocol.Client, error) {
	if r.command.Given() {
		return StartGlue(r.command, r.env, r.stderr)
	}
	return StartDefaultGlue(l.Name, r.env, r.stderr)
}

// start starts the glue command names and asks it for rendering, ending a
// glue that provides none.
func (r *recordedGlue) start(l *core.Language) (rendering.Glue, error) {
	client, err := r.startGlue(l)
	if err != nil {
		if client != nil {
			err = errors.Join(err, client.Close())
		}
		return nil, &rendering.Error{Err: fmt.Errorf("%w: %w", &NoGlueError{Language: *l}, err)}
	}
	rendered, err := client.Rendering()
	if err != nil {
		return nil, &rendering.Error{Err: errors.Join(err, client.Close())}
	}
	r.started = client
	return rendered, nil
}

// close ends the glue rendering started, if any.
func (r *recordedGlue) close() error {
	if r.started == nil {
		return nil
	}
	return r.started.Close()
}
