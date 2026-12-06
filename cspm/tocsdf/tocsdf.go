// Package tocsdf writes a CSPm process, explored by its operational
// semantics (cspm/opsem), as a Composable State Diagram (docs/CSPM.md).
package tocsdf

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/ident"
	"github.com/Kuniwak/puml-parallel/v14/cspm/opsem"
	"github.com/Kuniwak/puml-parallel/v14/puml/creole"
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
	d, err := Diagram(name, l)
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
		b.WriteString("  " + creole.Escape(def, creole.NoteLine) + "\n")
	}
	b.WriteString("end note\n' CSDF-IGNORE-END\n@enduml\n")
	return b.String(), nil
}

// Diagram is l as a diagram titled name: the state Ω, which only ✓ leads
// to, is left out, and each ✓ is an end edge. A ✓ from a state with
// another step out is a tau edge into the state SKIP, written for it when
// the process does not reach SKIP, whose end edge it is: a state that can
// terminate may refuse every other event, and an end edge leaves only a
// state with no other edge out.
func Diagram(name string, l *opsem.LTS) (*core.Diagram, error) {
	omega := map[int]bool{}
	others := map[int]bool{}
	for _, t := range l.Trans {
		if t.Label.Kind == opsem.Tick {
			omega[t.Dst] = true
		} else {
			others[t.Src] = true
		}
	}
	ids := map[int]string{}
	d := &core.Diagram{Name: name, Labels: map[string]string{}}
	skip := ""
	for i, label := range l.States {
		if omega[i] {
			continue
		}
		id := "s" + strconv.Itoa(len(d.States))
		ids[i] = id
		d.States = append(d.States, id)
		d.Labels[id] = label
		if label == "SKIP" {
			skip = id
		}
	}
	d.Init = ids[l.Init]
	for _, t := range l.Trans {
		switch t.Label.Kind {
		case opsem.Tick:
			if !others[t.Src] {
				d.Ends = append(d.Ends, core.End{Src: ids[t.Src]})
				continue
			}
			if skip == "" {
				skip = "s" + strconv.Itoa(len(d.States))
				d.States = append(d.States, skip)
				d.Labels[skip] = "SKIP"
				d.Ends = append(d.Ends, core.End{Src: skip})
			}
			d.Edges = append(d.Edges, core.Edge{Src: ids[t.Src], Dst: skip, Event: core.Event{Channel: core.Tau}})
		case opsem.Tau:
			d.Edges = append(d.Edges, core.Edge{Src: ids[t.Src], Dst: ids[t.Dst], Event: core.Event{Channel: core.Tau}})
		default:
			if err := checkChannel(t.Label.Event); err != nil {
				return nil, fmt.Errorf("tocsdf.Diagram: %w", err)
			}
			d.Edges = append(d.Edges, core.Edge{Src: ids[t.Src], Dst: ids[t.Dst], Event: core.Event{Channel: t.Label.Event}})
		}
	}
	return d, nil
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
