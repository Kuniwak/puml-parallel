package coreio_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"

	"github.com/Kuniwak/puml-parallel/v14/csdf/compexpr"
)

func TestComposeTree(t *testing.T) {
	diagrams := map[string]string{
		"p.puml":   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"p\" as p\np : n ; N\n[*] --> p : $n' == 0\np --> p : put!n ; ; $n' == $n + 1\nnote as channels\n  channel put : N\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
		"c.puml":   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"c\" as c\nc : m ; N\n[*] --> c : $m' == 0\nc --> c : put?k ; $k > $m ; $m' == $k\nnote as channels\n  channel put : N\nend note\n' CSDF-POST-MODE predicate\n@enduml\n",
		"in.puml":  "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\nstate \"s2\" as s2\n[*] --> s0\ns0 --> s1 : in\ns1 --> s2 : sync\n' CSDF-POST-MODE predicate\n@enduml\n",
		"out.puml": "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\nstate \"s2\" as s2\n[*] --> s0\ns0 --> s1 : sync\ns1 --> s2 : out\n' CSDF-POST-MODE predicate\n@enduml\n",
		"one.puml": "@startuml\nstate \"s0\" as s0\nstate \"s1\" as s1\n[*] --> s0\ns0 --> s1 : sync\n' CSDF-POST-MODE predicate\n@enduml\n",
	}
	load := func(path string) (*core.Diagram, error) {
		src, ok := diagrams[path]
		if !ok {
			return nil, fmt.Errorf("no %s", path)
		}
		return step2test.Read("test.puml", strings.NewReader(src))
	}
	testCases := map[string]struct {
		Expr string
		Want string
	}{
		// The consumer's k is the value the producer sends, so hiding put
		// binds nothing new.
		"a hidden channel of formulas": {
			Expr: `{"op": "HIDE", "channels": ["put"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["put"], "procs": [{"op": "REFER", "path": "p.puml"}, {"op": "REFER", "path": "c.puml"}]}}`,
			Want: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"(p, c)\" as p_c\np_c : n ; N\np_c : m ; N\n[*] --> p_c : $n' == 0 && $m' == 0\n" +
				"p_c --> p_c : tau ; $n > $m ; $n > $m && $n' == $n + 1 && $m' == $n\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"the tree of in_out_tree.json": {
			Expr: `{"op": "HIDE", "channels": ["sync"], "proc": {"op": "INTERFACE_PARALLEL", "sync": ["sync"], "procs": [{"op": "REFER", "path": "in.puml"}, {"op": "REFER", "path": "out.puml"}]}}`,
			Want: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"(s0, s0)\" as s0_s0\nstate \"(s1, s0)\" as s1_s0\nstate \"(s2, s1)\" as s2_s1\nstate \"(s2, s2)\" as s2_s2\n" +
				"[*] --> s0_s0\ns0_s0 --> s1_s0 : in\ns1_s0 --> s2_s1 : tau\ns2_s1 --> s2_s2 : out\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"three processes, which can only move together": {
			Expr: `{"op": "INTERFACE_PARALLEL", "sync": ["sync"], "procs": [{"op": "REFER", "path": "one.puml"}, {"op": "REFER", "path": "one.puml"}, {"op": "REFER", "path": "one.puml"}]}`,
			Want: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"((s0, s0), s0)\" as s0_s0_s0\nstate \"((s1, s1), s1)\" as s1_s1_s1\n" +
				"[*] --> s0_s0_s0\ns0_s0_s0 --> s1_s1_s1 : sync\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			expr, err := compexpr.ParseExpr(strings.NewReader(tc.Expr))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			got, err := coreio.ComposeTree(expr, load)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, tools(t, got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestComposeTreeNamesTheLeafItCannotLoad(t *testing.T) {
	// Setup
	expr, err := compexpr.ParseExpr(strings.NewReader(`{"op": "REFER", "path": "missing.puml"}`))
	if err != nil {
		t.Fatal(err)
	}

	// Execute
	_, err = coreio.ComposeTree(expr, func(path string) (*core.Diagram, error) { return nil, fmt.Errorf("cannot read") })

	// Assert
	if err == nil || !strings.Contains(err.Error(), "missing.puml") {
		t.Errorf("err = %v, want missing.puml named", err)
	}
}

func TestFileLoaderResolvesARelativePathAgainstItsBase(t *testing.T) {
	// Setup: out.puml is in the base, and not in the directory of the test.
	const base = "testdata"
	abs, err := filepath.Abs(filepath.Join(base, "out.puml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("out.puml"); err == nil {
		t.Fatal("out.puml is in the directory of the test, so a loader ignoring its base would pass")
	}
	want, err := step2test.Load(abs, coreio.NoLift)
	if err != nil {
		t.Fatal(err)
	}
	testCases := map[string]string{"a relative path": "out.puml", "an absolute path": abs}

	for name, path := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := coreio.FileLoader(base, coreio.NoLift)(path)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tools(t, want), tools(t, got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

// tools is d made canonical, as the product writes it.
func tools(t *testing.T, d *core.Diagram) string {
	t.Helper()
	canonical, err := coreio.Canonical(d)
	if err != nil {
		t.Fatal(err)
	}
	return glued(t, canonical)
}
