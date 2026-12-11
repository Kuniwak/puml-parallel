package csdflintcmd_test

import (
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflint/csdflintcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

// rewrite is what csdflint -rewrite prints of stdin with the glue args name,
// run in env, its exit status and standard error.
func rewrite(t *testing.T, env map[string]string, stdin string, args ...string) (int, string, string) {
	t.Helper()
	exit, spy := cli.RunSpied(t.Context(), command(), env, stdin, append([]string{"-rewrite"}, args...)...)
	return exit, spy.Stdout.String(), spy.Stderr.String()
}

// -rewrite spells every @ construct as the glue's marker, recording the
// glue's language, and leaves the rest of the file as it is written; the
// rewrite of its rewrite is the same.
func TestRewriteSpellsTheBuiltinsAsTheGluesMarkers(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"builtins, a ∃ and an escape (representative value)": {
			source: `@startuml
' a comment kept
state "Idle" as idle
idle : n ; Count
[*] --> idle : @eq(n', 0)
idle --> idle : tick ; @ne(n, 3) ∧ $n < 9 ; $n' == $n + 1 ∧ $s \@ 2
idle --> idle : tock ; ; @exists(m : Count) (@eq(n', m))
' CSDF-POST-MODE predicate
@enduml
`,
			want: `@startuml
' CSDF-LANGUAGE python 2
' a comment kept
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.eq($n', 0)
idle --> idle : tick ; csdfbuiltin.ne($n, 3) and $n < 9 ; $n' == $n + 1 and $s @ 2
idle --> idle : tock ; ; csdfbuiltin.exists("Count", ?m, csdfbuiltin.eq($n', ?m))
' CSDF-POST-MODE predicate
@enduml
`,
		},
		"no @ construct is the file as it is, the language recorded (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\n[*] --> a : $n' == 0\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)

			// Execute
			exit, got, stderr := rewrite(t, nil, tt.source, "-evaluator", gluetest.Evaluator(glueEnv, "python"))
			again, twice, stderr2 := rewrite(t, nil, got, "-evaluator", gluetest.Evaluator(glueEnv, "python"))

			// Assert
			if exit != 0 || again != 0 {
				t.Fatalf("want 0 and 0, got %d and %d: %s%s", exit, again, stderr, stderr2)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
			if d := cmp.Diff(got, twice); d != "" {
				t.Errorf("the rewrite of the rewrite differs (-once +twice):\n%s", d)
			}
		})
	}
}

// Reading what -rewrite prints warns of nothing, an escape of @ starting a
// conjunct, which this release requires, included.
func TestReadingARewriteWarnsOfNothing(t *testing.T) {
	// Setup
	pythontest.Require(t)
	source := "@startuml\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : @eq(n', 0)\nidle --> idle : tock ; \\@x\nidle --> idle : tick ; $s \\@ 2 ; @exists(m : Count) (@eq(n', m))\n' CSDF-POST-MODE predicate\n@enduml\n"
	exit, text, stderr := rewrite(t, nil, source, "-evaluator", gluetest.Evaluator(glueEnv, "python"))
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(text)

	// Execute
	exit = tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())(nil, spy.New(t.Context()))

	// Assert
	if strings.Contains(spy.Stderr.String(), "Warning: ") {
		t.Errorf("want no warning reading\n%s\ngot %s", text, spy.Stderr.String())
	}
}

// -rewrite writes a diagram recording a marker version the glue still
// reads in the version the glue renders, reading the older version only
// there.
func TestRewriteWritesAnOlderMarkerVersionInTheGluesVersion(t *testing.T) {
	// Setup
	pythontest.Require(t)
	source := "@startuml\n' CSDF-LANGUAGE ja 1\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : 〔$n' は0に等しい〕 ∧ $n は古い\n' CSDF-POST-MODE predicate\n@enduml\n"

	// Execute
	exit, got, stderr := rewrite(t, nil, source, "-evaluator", gluetest.Evaluator(glueEnv, "ja"))

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	want := "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : {|$n' は0に等しい|} かつ [|$n は古い|]\n' CSDF-POST-MODE predicate\n@enduml\n"
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// -rewrite writes the bound name of an exists of marker version 1, a hole
// $name, as the bound hole ?name of marker version 2, through each glue
// of a programming language.
func TestRewriteWritesTheBoundNameOfVersion1AsABoundHole(t *testing.T) {
	tests := map[string]struct {
		source string
		args   []string
		goGlue bool
		want   string
	}{
		"the Go glue (representative value)": {
			goGlue: true,
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", $k, csdfbuiltin.Eq($n', $k))\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "go")},
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", ?k, csdfbuiltin.Eq($n', ?k))\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"the Python glue": {
			source: "@startuml\n' CSDF-LANGUAGE python 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.exists(\"Nat\", $k, csdfbuiltin.eq($n', $k))\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.exists(\"Nat\", ?k, csdfbuiltin.eq($n', ?k))\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)

			// Execute
			exit, got, stderr := rewrite(t, gluetest.EnvIfGoGlue(tt.goGlue, glueEnv), tt.source, tt.args...)

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, stderr)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

// -rewrite needs a glue providing rendering, and refuses a diagram
// recording a language no glue is given for and whose default glue is not
// on the PATH, with exit 2.
func TestRewriteRefusesWhatItCannotRewrite(t *testing.T) {
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"no glue (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "not one glue is given to read it in",
		},
		"another language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")},
			want:   "csdfglue-go is not on the PATH",
		},
		"a ∃ whose body holds an atom the glue cannot parse (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; N\n[*] --> a : @exists(m : N) (@eq(n', m) ∧ $m は偶数である)\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")},
			want:   "carried only by a glue of that language",
		},
		"a marker version the glue no longer reads (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE python 0\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")},
			want:   "marker version 0",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)

			// Execute
			exit, _, stderr := rewrite(t, nil, tt.source, tt.args...)

			// Assert
			if exit != 2 {
				t.Errorf("want 2, got %d: %s", exit, stderr)
			}
			if !strings.Contains(stderr, tt.want) {
				t.Errorf("want %q in %q", tt.want, stderr)
			}
		})
	}
}

// -rewrite with csdfglue-go spells the constructs as the Go glue's
// markers.
func TestRewriteSpellsTheBuiltinsAsTheGoGluesMarkers(t *testing.T) {
	// Execute
	exit, out, stderr := rewrite(t, glueEnv, "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0)\n' CSDF-POST-MODE predicate\n@enduml\n", "-evaluator", gluetest.Evaluator(glueEnv, "go"))

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	want := "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n' CSDF-POST-MODE predicate\n@enduml\n"
	if d := cmp.Diff(want, out); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

// -rewrite keeps the parentheses of a disjunction standing as a conjunct
// beside a marker: without them the conjunction would read otherwise.
func TestRewriteKeepsTheParenthesesOfADisjunctBesideAMarker(t *testing.T) {
	tests := map[string]struct {
		source string
		glue   gluetest.Glue
		goGlue bool
		want   string
	}{
		"the Go glue (representative value)": {
			goGlue: true,
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0) ∧ ($n < 1 || $n > 2)\n' CSDF-POST-MODE predicate\n@enduml\n",
			glue:   gluetest.Glue{Args: []string{"-evaluator", gluetest.Evaluator(glueEnv, "go")}},
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && ($n < 1 || $n > 2)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"the Python glue": {
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0) ∧ ($n < 1 or $n > 2)\n' CSDF-POST-MODE predicate\n@enduml\n",
			glue:   gluetest.Glue{Args: []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")}, NeedsPython: true},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.eq($n', 0) and ($n < 1 or $n > 2)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			tt.glue.Require(t)
			env := gluetest.EnvIfGoGlue(tt.goGlue, glueEnv)

			// Execute
			exit, got, stderr := rewrite(t, env, tt.source, tt.glue.Args...)
			again, twice, stderr2 := rewrite(t, env, got, tt.glue.Args...)

			// Assert
			if exit != 0 || again != 0 {
				t.Fatalf("want 0 and 0, got %d and %d: %s%s", exit, again, stderr, stderr2)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
			if d := cmp.Diff(got, twice); d != "" {
				t.Errorf("the rewrite of the rewrite differs (-once +twice):\n%s", d)
			}
		})
	}
}

// -rewrite writes every escape \@ as @, those starting a conjunct included,
// in the one run that writes the constructs as markers.
func TestRewriteWritesEveryEscapeOfAtAsAt(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"escapes beside a construct (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0)\na --> a : e ; \\@x ; $n' \\@ 2\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\na --> a : e ; @x ; $n' @ 2\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"an escape alone, which needs no glue's marker (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@x\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\n[*] --> a : @x\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"an escape before a tool word and a parenthesis, which stays text (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@eq(x)\n' CSDF-POST-MODE predicate\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\n[*] --> a : @eq\\(x)\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, out, stderr := rewrite(t, glueEnv, tt.source, "-evaluator", gluetest.Evaluator(glueEnv, "go"))

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, stderr)
			}
			if d := cmp.Diff(tt.want, out); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

// -rewrite writes a conjunction written with ∧ as the glue's and, and an
// any_value of every variable a post leaves free, each in the glue's
// spelling.
func TestRewriteWritesTheAndAndTheAnyValueInTheGluesSpelling(t *testing.T) {
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"the Python glue (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 ∧ $m' == 0\na --> a : e ; ; $n' == $n + 1\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "python")},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 and $m' == 0\na --> a : e ; ; $n' == $n + 1 and csdfbuiltin.any_value($m', \"Nat\")\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
		"the Japanese glue (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' は0 ∧ $m' は0\na --> a : e ; ; $n' は $n の次\n' CSDF-POST-MODE predicate\n@enduml\n",
			args:   []string{"-evaluator", gluetest.Evaluator(glueEnv, "ja")},
			want:   "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : [|$n' は0|] かつ [|$m' は0|]\na --> a : e ; ; [|$n' は $n の次|] かつ {|$m' は<|Nat|>型の任意の値|}\n' CSDF-POST-MODE predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			pythontest.Require(t)

			// Execute
			exit, got, stderr := rewrite(t, nil, tt.source, tt.args...)

			// Assert
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, stderr)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

// -rewrite refuses with exit 2 a post leaving free a variable of no type,
// naming it.
func TestRewriteRefusesAFreeVariableOfNoType(t *testing.T) {
	// Execute
	exit, _, stderr := rewrite(t, glueEnv, "@startuml\nstate \"A\" as a\na : n\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n", "-evaluator", gluetest.Evaluator(glueEnv, "go"))

	// Assert
	if exit != 2 || !strings.Contains(stderr, "the variable n of a has no type") {
		t.Errorf("want 2 naming n, got %d: %s", exit, stderr)
	}
}

// -rewrite of a diagram declaring representations rewrites each through
// the glue of the language it records and writes it back into the file:
// its segments and directives, every other line as written.
func TestRewriteRewritesEachRepresentationThroughItsGlue(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"two representations of python (representative value)": {
			source: "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a python 2\n' CSDF-LANGUAGE b python 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @ne(n', 3)\n@enduml\n",
			want:   "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a python 2\n' CSDF-LANGUAGE b python 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.eq($n', $n) \\n ; ; csdfbuiltin.ne($n', 3)\n' CSDF-POST-MODE a predicate\n' CSDF-POST-MODE b predicate\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			pythontest.Require(t)
			exit, got, stderr := rewrite(t, nil, tt.source, "-evaluator", gluetest.Evaluator(glueEnv, "python"))

			// Assert
			if exit != 0 || got != tt.want {
				t.Errorf("exit %d: %s (-want +got):\n%s", exit, stderr, cmp.Diff(tt.want, got))
			}

			// Teardown: nothing to undo.
		})
	}
}

// -rewrite refuses a representation it cannot rewrite with 2, and a
// diagram that does not read with 1, as one of one representation.
func TestRewriteRefusesARepresentationItCannotRewrite(t *testing.T) {
	tests := map[string]struct {
		source, wantErr string
		wantExit        int
	}{
		"a representation recording no language": {
			source:   "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE b python 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @eq(n', n)\n@enduml\n",
			wantErr:  "the representation a records no language",
			wantExit: 2,
		},
		"a diagram declaring representations that does not read": {
			source:   "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE python 2\nstate \"S\" as s\n@enduml\n",
			wantErr:  "no representation the diagram declares",
			wantExit: 1,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			pythontest.Require(t)
			exit, _, stderr := rewrite(t, nil, tt.source, "-evaluator", gluetest.Evaluator(glueEnv, "python"))

			// Assert
			if exit != tt.wantExit || !strings.Contains(stderr, tt.wantErr) {
				t.Errorf("want %d and %q, got %d: %s", tt.wantExit, tt.wantErr, exit, stderr)
			}

			// Teardown: nothing to undo.
		})
	}
}

// -rewrite records the post mode -post-mode gives in a diagram recording
// none, and refuses with 2 a -post-mode other than the post mode the
// diagram records, naming both (docs/DIRECTIVES.md).
func TestRewriteRecordsThePostModeTheOptionGives(t *testing.T) {
	tests := map[string]struct {
		source   string
		wantExit int
		wantOut  string
		wantErr  string
	}{
		"a diagram recording none, given the option's (representative value)": {
			source:  "@startuml\nstate \"A\" as a\n[*] --> a : Start()\n@enduml\n",
			wantOut: "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\n[*] --> a : Start()\n' CSDF-POST-MODE next-state-func\n@enduml\n",
		},
		"a diagram recording another, refused (boundary value)": {
			source:   "@startuml\nstate \"A\" as a\n[*] --> a\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantExit: 2,
			wantErr:  "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, out, errOut := rewrite(t, glueEnv, tt.source, "-evaluator", gluetest.Evaluator(glueEnv, "go"), "-post-mode", "next-state-func")

			// Assert
			if exit != tt.wantExit || out != tt.wantOut || !strings.Contains(errOut, tt.wantErr) {
				t.Errorf("got %d, %q, %q; want %d, %q, an error saying %q", exit, out, errOut, tt.wantExit, tt.wantOut, tt.wantErr)
			}

			// Teardown: nothing to undo.
		})
	}
}
