// Package tocsdf writes a CSPm process, explored by its operational
// semantics (cspm/opsem), as a Composable State Diagram (docs/CSPM.md).
package tocsdf

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/cspm/opsem"
)

// Write writes the process name env defines as a CSDF titled name: a state
// for each term it reaches, labelled with the term in CSPm, a τ as the
// event tau, and termination as the end edge; the definitions it refers to
// follow in a note for the reader, inside a CSDF-IGNORE region. It refuses
// to reach more than maxStates states.
func Write(env *opsem.Env, name string, maxStates int) (string, error) {
	l, err := env.Explore(name, maxStates)
	if err != nil {
		return "", fmt.Errorf("tocsdf.Write: %w", err)
	}
	d, err := diagram(name, l)
	if err != nil {
		return "", fmt.Errorf("tocsdf.Write: %w", err)
	}
	text, err := coreio.Write(d)
	if err != nil {
		return "", fmt.Errorf("tocsdf.Write: %w", err)
	}
	var b strings.Builder
	b.WriteString(strings.TrimSuffix(text, "@enduml\n"))
	b.WriteString("' CSDF-IGNORE-BEGIN\nnote as definitions\n")
	for _, def := range env.Definitions(name) {
		b.WriteString("  " + drawn(def) + "\n")
	}
	b.WriteString("end note\n' CSDF-IGNORE-END\n@enduml\n")
	return b.String(), nil
}

// diagram is l as a diagram titled name: the state Ω, which only ✓ leads
// to, is left out, and each ✓ is an end edge.
func diagram(name string, l *opsem.LTS) (*core.Diagram, error) {
	omega := map[int]bool{}
	for _, t := range l.Trans {
		if t.Label.Kind == opsem.Tick {
			omega[t.Dst] = true
		}
	}
	ids := map[int]string{}
	d := &core.Diagram{Name: name, Labels: map[string]string{}}
	for i, label := range l.States {
		if omega[i] {
			continue
		}
		id := "s" + strconv.Itoa(len(d.States))
		ids[i] = id
		d.States = append(d.States, id)
		d.Labels[id] = drawn(label)
	}
	d.Init = ids[l.Init]
	for _, t := range l.Trans {
		switch t.Label.Kind {
		case opsem.Tick:
			d.Ends = append(d.Ends, core.End{Src: ids[t.Src]})
		case opsem.Tau:
			d.Edges = append(d.Edges, core.Edge{Src: ids[t.Src], Dst: ids[t.Dst], Event: core.Event{Channel: core.Tau}})
		default:
			if err := checkChannel(t.Label.Event); err != nil {
				return nil, err
			}
			d.Edges = append(d.Edges, core.Edge{Src: ids[t.Src], Dst: ids[t.Dst], Event: core.Event{Channel: t.Label.Event}})
		}
	}
	if len(d.Ends) > 1 {
		var srcs []string
		for _, e := range d.Ends {
			srcs = append(srcs, strconv.Quote(d.Labels[e.Src]))
		}
		return nil, fmt.Errorf("%s terminates from %d states, %s, and a CSDF from one state at most (docs/CSPM.md)", name, len(d.Ends), strings.Join(srcs, ", "))
	}
	return d, nil
}

// underscores is a run of underscores that PlantUML's Creole may read as
// the mark __, which underlines.
var underscores = regexp.MustCompile(`__+`)

// drawn is the term t written so that PlantUML draws it as written: the
// marks of Creole a term may hold escaped by ~, which are the [[ of a
// renaming, which opens a link, and each _ of a run in a name. No other
// mark can be written in a term.
func drawn(t string) string {
	t = strings.ReplaceAll(t, "[[", "~[[")
	return underscores.ReplaceAllStringFunc(t, func(run string) string { return strings.ReplaceAll(run, "_", "~_") })
}

// checkChannel refuses a channel CSDF cannot name.
func checkChannel(channel string) error {
	if channel == core.Tau {
		return fmt.Errorf("the channel %s is the internal event of CSDF, so rename it", channel)
	}
	if err := ident.Check(channel); err != nil {
		return fmt.Errorf("the channel %s is no name of CSDF: %w", channel, err)
	}
	return nil
}
