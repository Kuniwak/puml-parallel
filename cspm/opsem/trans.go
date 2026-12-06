package opsem

import (
	"fmt"

	"github.com/Kuniwak/puml-parallel/v14/cspm"
)

// LabelKind is what a transition does: an event of a channel, the internal
// τ, or the termination ✓.
type LabelKind int

const (
	Visible LabelKind = iota
	Tau
	Tick
)

// Label is the label of a transition: its kind, and the event of a
// Visible one.
type Label struct {
	Kind  LabelKind
	Event string
}

func (l Label) String() string {
	switch l.Kind {
	case Tau:
		return "τ"
	case Tick:
		return "✓"
	}
	return l.Event
}

// step is a transition of a term: its label and the term it leads to.
type step struct {
	label Label
	to    term
}

// steps are the transitions of t by the firing rules; expanding names
// already being expanded is unguarded recursion, refused.
func (env *Env) steps(t term, expanding map[string]bool) ([]step, error) {
	switch t := t.(type) {
	case stopTerm, omegaTerm:
		return nil, nil
	case skipTerm:
		return []step{{Label{Kind: Tick}, omegaTerm{}}}, nil
	case prefixTerm:
		return []step{{Label{Kind: Visible, Event: t.event}, t.proc}}, nil
	case binaryTerm:
		return env.binarySteps(t, expanding)
	case parTerm:
		return env.parSteps(t, expanding)
	case hideTerm:
		return env.hideSteps(t, expanding)
	case renameTerm:
		return env.renameSteps(t, expanding)
	case callTerm:
		if expanding[t.name] {
			return nil, fmt.Errorf("%s is defined by unguarded recursion", t.name)
		}
		expanding[t.name] = true
		defer delete(expanding, t.name)
		return env.steps(env.procs[t.name], expanding)
	}
	panic(fmt.Sprintf("opsem.steps: a term of the type %T", t))
}

func (env *Env) binarySteps(t binaryTerm, expanding map[string]bool) ([]step, error) {
	if t.op == cspm.OpInternalChoice {
		return []step{{Label{Kind: Tau}, t.l}, {Label{Kind: Tau}, t.r}}, nil
	}
	ls, err := env.steps(t.l, expanding)
	if err != nil {
		return nil, err
	}
	switch t.op {
	case cspm.OpExternalChoice:
		rs, err := env.steps(t.r, expanding)
		if err != nil {
			return nil, err
		}
		var out []step
		for _, s := range ls {
			out = append(out, choiceStep(s, func(l term) term { return binaryTerm{op: t.op, l: l, r: t.r} }))
		}
		for _, s := range rs {
			out = append(out, choiceStep(s, func(r term) term { return binaryTerm{op: t.op, l: t.l, r: r} }))
		}
		return out, nil
	case cspm.OpSequential:
		var out []step
		for _, s := range ls {
			if s.label.Kind == Tick {
				out = append(out, step{Label{Kind: Tau}, t.r})
				continue
			}
			out = append(out, step{s.label, binaryTerm{op: t.op, l: s.to, r: t.r}})
		}
		return out, nil
	}
	panic(fmt.Sprintf("opsem.binarySteps: the operator %s", t.op))
}

// choiceStep is the step of an external choice its side takes by s: a τ
// leaves the choice open, with the side as rebuild makes it; anything else
// resolves it.
func choiceStep(s step, rebuild func(term) term) step {
	if s.label.Kind == Tau {
		return step{s.label, rebuild(s.to)}
	}
	return s
}

// takes says, of a visible event of a parallel composition t, whether its
// left side may take it, whether its right may, and whether both take it
// together.
func (t parTerm) takes(event string) (left, right, together bool) {
	switch t.kind {
	case parGeneralised:
		return true, true, t.sync.events[event]
	case parAlphabetised:
		return t.a.events[event], t.b.events[event], t.a.events[event] && t.b.events[event]
	}
	return true, true, false
}

// parSteps are the steps of a parallel composition: a side terminates by
// τ to Ω, and the composition once both sides have.
func (env *Env) parSteps(t parTerm, expanding map[string]bool) ([]step, error) {
	if t.l == (omegaTerm{}) && t.r == (omegaTerm{}) {
		return []step{{Label{Kind: Tick}, omegaTerm{}}}, nil
	}
	ls, err := env.steps(t.l, expanding)
	if err != nil {
		return nil, err
	}
	rs, err := env.steps(t.r, expanding)
	if err != nil {
		return nil, err
	}
	with := func(l, r term) term { u := t; u.l, u.r = l, r; return u }
	var out []step
	for _, s := range ls {
		switch s.label.Kind {
		case Tau:
			out = append(out, step{s.label, with(s.to, t.r)})
		case Tick:
			out = append(out, step{Label{Kind: Tau}, with(omegaTerm{}, t.r)})
		default:
			left, _, together := t.takes(s.label.Event)
			if together {
				for _, r := range rs {
					if r.label == s.label {
						out = append(out, step{s.label, with(s.to, r.to)})
					}
				}
			} else if left {
				out = append(out, step{s.label, with(s.to, t.r)})
			}
		}
	}
	for _, s := range rs {
		switch s.label.Kind {
		case Tau:
			out = append(out, step{s.label, with(t.l, s.to)})
		case Tick:
			out = append(out, step{Label{Kind: Tau}, with(t.l, omegaTerm{})})
		default:
			if _, right, together := t.takes(s.label.Event); right && !together {
				out = append(out, step{s.label, with(t.l, s.to)})
			}
		}
	}
	return out, nil
}

// hideSteps are the steps of a hiding: an event of its set is τ.
func (env *Env) hideSteps(t hideTerm, expanding map[string]bool) ([]step, error) {
	ps, err := env.steps(t.proc, expanding)
	if err != nil {
		return nil, err
	}
	out := make([]step, len(ps))
	for i, s := range ps {
		switch {
		case s.label.Kind == Tick:
			out[i] = s
		case s.label.Kind == Visible && t.set.events[s.label.Event]:
			out[i] = step{Label{Kind: Tau}, hideTerm{proc: s.to, set: t.set}}
		default:
			out[i] = step{s.label, hideTerm{proc: s.to, set: t.set}}
		}
	}
	return out, nil
}

// renameSteps are the steps of a renaming: an event it renames is taken
// as each it is renamed to, and any other as itself.
func (env *Env) renameSteps(t renameTerm, expanding map[string]bool) ([]step, error) {
	ps, err := env.steps(t.proc, expanding)
	if err != nil {
		return nil, err
	}
	var out []step
	for _, s := range ps {
		if s.label.Kind == Tick {
			out = append(out, s)
			continue
		}
		to := renameTerm{proc: s.to, pairs: t.pairs}
		renamed := false
		for _, p := range t.pairs {
			if s.label.Kind == Visible && p.From.Name == s.label.Event {
				out = append(out, step{Label{Kind: Visible, Event: p.To.Name}, to})
				renamed = true
			}
		}
		if !renamed {
			out = append(out, step{s.label, to})
		}
	}
	return out, nil
}
