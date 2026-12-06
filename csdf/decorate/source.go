package decorate

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/pumlline"
)

// Source is source decorated in w, its !include lines read by include: a
// plain diagram's every edge, a promoted one's edges it writes itself
// (coreio.ReadSourceDiagram, Decorate).
func Source(source string, include coreio.Include, lift coreio.Lift, w Words, spell core.Spell) (string, error) {
	d, err := coreio.ReadSourceDiagram(source, include, lift)
	if err != nil {
		return "", err
	}
	return Decorate(source, d, w, spell)
}

// WithIncludes is Source with each local diagram an !include of source
// names, read by include and decorated with its own !include lines read
// by includer of the directory it was read from, to be written under dir
// at the path the !include writes: the decorated source, each !include
// reading its local diagram there, and the decorated local diagrams by
// the path each is to be written at.
func WithIncludes(source string, include coreio.Include, includer func(dir string) coreio.Include, dir string, lift coreio.Lift, w Words, spell core.Spell) (string, map[string][]byte, error) {
	out, err := Source(source, include, lift, w, spell)
	if err != nil {
		return "", nil, err
	}
	tree, err := csdf.Parse("", source)
	if err != nil {
		return "", nil, err
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return "", nil, err
	}
	lines := strings.Split(out, "\n")
	locals := map[string][]byte{}
	for _, p := range csdf.Includes(tree.Body) {
		path := pumlline.Unquote(p.Arg)
		src, read, err := include(path)
		if err != nil {
			return "", nil, fmt.Errorf("line %d: %w", p.Line, err)
		}
		local, err := Source(src, includer(filepath.Dir(read)), lift, w, spell)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", path, err)
		}
		target := filepath.Join(dir, path)
		locals[target] = []byte(local)
		line := lines[p.Line-1]
		lines[p.Line-1] = line[:strings.Index(line, "!include")] + "!include " + target
	}
	return strings.Join(lines, "\n"), locals, nil
}
