package state

import (
	"errors"
	"fmt"
	"strings"
)

// Includer reads the file an !include written in the file from names by
// path, and answers the name of the file read, which the lines of it are
// told by and its own !include lines are read relative to.
type Includer func(from, path string) (string, []byte, error)

// NoIncluder reads no file: the Includer of a diagram read where no file
// is, such as from standard input alone. Parse reads by it when given nil.
func NoIncluder(_, _ string) (string, []byte, error) {
	return "", nil, errors.New("no file is read here")
}

// srcLine is a line left to read after the preprocessor: its text, without
// comments and trimmed, and where it is written.
type srcLine struct {
	text string
	pos  Pos
}

// maxIncludeDepth bounds the nesting of !include, which a cycle would
// otherwise make endless.
const maxIncludeDepth = 16

// preprocessor reads the files of a diagram into the lines left to read.
type preprocessor struct {
	include  Includer
	defines  map[string]bool
	out      []srcLine
	warnings []Warning
	// started and ended tell whether the diagram has its @startuml and its
	// @enduml.
	started, ended bool
}

// errorAt is an error told by the place it is about.
func errorAt(pos Pos, format string, args ...any) error {
	where := fmt.Sprintf("line %d", pos.Line)
	if pos.File != "" {
		where = fmt.Sprintf("%s: line %d", pos.File, pos.Line)
	}
	return fmt.Errorf("%s: %s", where, fmt.Sprintf(format, args...))
}

// cond is an open !ifdef: whether its lines are read, and whether its
// !else is met.
type cond struct {
	taking, inElse, outerTaking bool
	pos                         Pos
}

func (p *preprocessor) file(name string, src []byte, depth int) error {
	if depth > maxIncludeDepth {
		return errors.New("!include nests too deep")
	}
	var conds []cond
	taking := true
	inComment := false
	for i, raw := range strings.Split(string(src), "\n") {
		pos := Pos{File: name, Line: i + 1}
		var text string
		text, inComment = stripBlockComments(strings.TrimRight(raw, "\r"), inComment)
		text = strings.TrimSpace(text)
		if text == "" || strings.HasPrefix(text, "'") {
			continue
		}
		if strings.HasPrefix(text, "!") {
			directive, arg, _ := strings.Cut(text[1:], " ")
			arg = strings.TrimSpace(arg)
			switch directive {
			case "ifdef", "ifndef":
				conds = append(conds, cond{taking: taking && (p.defines[arg] == (directive == "ifdef")), outerTaking: taking, pos: pos})
				taking = conds[len(conds)-1].taking
				continue
			case "else":
				if len(conds) == 0 || conds[len(conds)-1].inElse {
					return errorAt(pos, "!else without !ifdef")
				}
				c := &conds[len(conds)-1]
				c.inElse, c.taking = true, c.outerTaking && !c.taking
				taking = c.taking
				continue
			case "endif":
				if len(conds) == 0 {
					return errorAt(pos, "!endif without !ifdef")
				}
				taking = conds[len(conds)-1].outerTaking
				conds = conds[:len(conds)-1]
				continue
			}
			if !taking {
				continue
			}
			if err := p.directive(directive, arg, pos, depth); err != nil {
				return err
			}
			continue
		}
		if !taking {
			continue
		}
		if strings.HasPrefix(text, "@startuml") || text == "@enduml" {
			if depth == 0 {
				p.started = p.started || strings.HasPrefix(text, "@startuml")
				p.ended = p.ended || text == "@enduml"
			}
			continue
		}
		p.out = append(p.out, srcLine{text: text, pos: pos})
	}
	if len(conds) > 0 {
		return errorAt(conds[len(conds)-1].pos, "!ifdef without !endif")
	}
	if inComment {
		return errorAt(Pos{File: name, Line: 1}, "a block comment is not closed")
	}
	if depth == 0 && (!p.started || !p.ended) {
		return fmt.Errorf("%s: the diagram is not between @startuml and @enduml", displayName(name))
	}
	return nil
}

// directive reads a preprocessor line other than a condition.
func (p *preprocessor) directive(directive, arg string, pos Pos, depth int) error {
	switch directive {
	case "define":
		name, _, _ := strings.Cut(arg, " ")
		p.defines[name] = true
	case "undef":
		delete(p.defines, arg)
	case "include":
		path := strings.Trim(arg, `"`)
		name, src, err := p.include(pos.File, path)
		if err != nil {
			return errorAt(pos, "cannot !include %s: %v", path, err)
		}
		return p.file(name, src, depth+1)
	default:
		p.warnings = append(p.warnings, Warning{File: pos.File, Line: pos.Line, Text: "!" + directive + " is not read"})
	}
	return nil
}

// stripBlockComments is line without its block comments, outside double
// quotes, and whether a comment is still open at its end.
func stripBlockComments(line string, inComment bool) (string, bool) {
	var sb strings.Builder
	inQuote := false
	for i := 0; i < len(line); i++ {
		switch {
		case inComment:
			if strings.HasPrefix(line[i:], "'/") {
				inComment = false
				i++
			}
		case inQuote && line[i] == '\\' && i+1 < len(line):
			sb.WriteString(line[i : i+2])
			i++
		case line[i] == '"':
			inQuote = !inQuote
			sb.WriteByte(line[i])
		case !inQuote && strings.HasPrefix(line[i:], "/'"):
			inComment = true
			i++
		default:
			sb.WriteByte(line[i])
		}
	}
	return sb.String(), inComment
}

func displayName(name string) string {
	if name == "" {
		return "<stdin>"
	}
	return name
}
