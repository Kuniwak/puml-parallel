package csdflintcmd_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflint/csdflintcmd"
	"github.com/google/go-cmp/cmp"
)

// rewrite is what csdflint -rewrite prints of stdin with the glue args name,
// its exit status and standard error.
func rewrite(stdin string, args ...string) (int, string, string) {
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(stdin)
	exit := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())(append([]string{"-rewrite"}, args...), spy.New())
	return exit, spy.Stdout.String(), spy.Stderr.String()
}

func requirePython(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
}

// -rewrite spells every @ construct as the glue's marker, recording the
// glue's language, and leaves the rest of the file as it is written; the
// rewrite of its rewrite is the same.
func TestRewriteSpellsTheBuiltinsAsTheGluesMarkers(t *testing.T) {
	requirePython(t)
	tests := map[string]struct{ source, want string }{
		"builtins, a ∃ and an escape (representative value)": {
			source: `@startuml
' a comment kept
state "Idle" as idle
idle : n ; Count
[*] --> idle : @eq(n', 0)
idle --> idle : tick ; @ne(n, 3) ∧ $n < 9 ; $n' == $n + 1 ∧ $s \@ 2
idle --> idle : tock ; ; @exists(m : Count) (@eq(n', m))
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
@enduml
`,
		},
		"no @ construct is the file as it is (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\n[*] --> a : $n' == 0\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, got, stderr := rewrite(tt.source, "-evaluator-module", "csdfbmc.python_glue")
			again, twice, stderr2 := rewrite(got, "-evaluator-module", "csdfbmc.python_glue")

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
	requirePython(t)
	// Setup
	source := "@startuml\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : @eq(n', 0)\nidle --> idle : tock ; \\@x\nidle --> idle : tick ; $s \\@ 2 ; @exists(m : Count) (@eq(n', m))\n@enduml\n"
	exit, text, stderr := rewrite(source, "-evaluator-module", "csdfbmc.python_glue")
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(text)

	// Execute
	exit = tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())(nil, spy.New())

	// Assert
	if strings.Contains(spy.Stderr.String(), "Warning: ") {
		t.Errorf("want no warning reading\n%s\ngot %s", text, spy.Stderr.String())
	}
}

// -rewrite writes a diagram recording a marker version the glue still
// reads in the version the glue renders, reading the older version only
// there.
func TestRewriteWritesAnOlderMarkerVersionInTheGluesVersion(t *testing.T) {
	requirePython(t)
	// Setup
	source := "@startuml\n' CSDF-LANGUAGE ja 1\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : 〔$n' は0に等しい〕 ∧ $n は古い\n@enduml\n"

	// Execute
	exit, got, stderr := rewrite(source, "-evaluator-module", "csdfbmc.nl_glue ja")

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	want := "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"Idle\" as idle\nidle : n ; Count\n[*] --> idle : {|$n' は0に等しい|} かつ [|$n は古い|]\n@enduml\n"
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

// -rewrite writes the bound name of an exists of marker version 1, a hole
// $name, as the bound hole ?name of marker version 2, through each glue
// of a programming language.
func TestRewriteWritesTheBoundNameOfVersion1AsABoundHole(t *testing.T) {
	requirePython(t)
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"the Go glue (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", $k, csdfbuiltin.Eq($n', $k))\n@enduml\n",
			args:   []string{"-evaluator-go"},
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", ?k, csdfbuiltin.Eq($n', ?k))\n@enduml\n",
		},
		"the Python glue": {
			source: "@startuml\n' CSDF-LANGUAGE python 1\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.exists(\"Nat\", $k, csdfbuiltin.eq($n', $k))\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.exists(\"Nat\", ?k, csdfbuiltin.eq($n', ?k))\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, got, stderr := rewrite(tt.source, tt.args...)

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
// recording another language with exit 2.
func TestRewriteRefusesWhatItCannotRewrite(t *testing.T) {
	requirePython(t)
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"no glue (lower boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a\n@enduml\n",
			want:   "-rewrite needs a glue",
		},
		"another language (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE go 1\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "records the language go",
		},
		"a ∃ whose body holds an atom the glue cannot parse (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; N\n[*] --> a : @exists(m : N) (@eq(n', m) ∧ $m は偶数である)\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "carried only by a glue of that language",
		},
		"a marker version the glue no longer reads (representative value)": {
			source: "@startuml\n' CSDF-LANGUAGE python 0\nstate \"A\" as a\n[*] --> a : @eq(n', 0)\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "marker version 0",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, _, stderr := rewrite(tt.source, tt.args...)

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

// -rewrite with -evaluator-go spells the constructs as the Go glue's
// markers, its table in-process.
func TestRewriteSpellsTheBuiltinsAsTheGoGluesMarkers(t *testing.T) {
	// Execute
	exit, out, stderr := rewrite("@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0)\n@enduml\n", "-evaluator-go")

	// Assert
	if exit != 0 {
		t.Fatalf("want 0, got %d: %s", exit, stderr)
	}
	want := "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\n@enduml\n"
	if d := cmp.Diff(want, out); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

// -rewrite keeps the parentheses of a disjunction standing as a conjunct
// beside a marker: without them the conjunction would read otherwise.
func TestRewriteKeepsTheParenthesesOfADisjunctBesideAMarker(t *testing.T) {
	requirePython(t)
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"the Go glue (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0) ∧ ($n < 1 || $n > 2)\n@enduml\n",
			args:   []string{"-evaluator-go"},
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && ($n < 1 || $n > 2)\n@enduml\n",
		},
		"the Python glue": {
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0) ∧ ($n < 1 or $n > 2)\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.eq($n', 0) and ($n < 1 or $n > 2)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, got, stderr := rewrite(tt.source, tt.args...)
			again, twice, stderr2 := rewrite(got, tt.args...)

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

// -evaluator-go names no glue of the protocol, so it is refused without
// -rewrite.
func TestEvaluatorGoIsRefusedWithoutRewrite(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader("@startuml\nstate \"A\" as a\n[*] --> a\n@enduml\n")

	// Execute
	exit := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())([]string{"-evaluator-go"}, spy.New())

	// Assert
	if exit == 0 || !strings.Contains(spy.Stderr.String(), "-evaluator-go") {
		t.Errorf("want -evaluator-go refused, got %d: %s", exit, spy.Stderr.String())
	}
}

// -rewrite writes every escape \@ as @, those starting a conjunct included,
// in the one run that writes the constructs as markers.
func TestRewriteWritesEveryEscapeOfAtAsAt(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"escapes beside a construct (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Count\n[*] --> a : @eq(n', 0)\na --> a : e ; \\@x ; $n' \\@ 2\n@enduml\n",
			want:   "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Count\n[*] --> a : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))\na --> a : e ; @x ; $n' @ 2\n@enduml\n",
		},
		"an escape alone, which needs no glue's marker (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@x\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\n[*] --> a : @x\n@enduml\n",
		},
		"an escape before a tool word and a parenthesis, which stays text (boundary value)": {
			source: "@startuml\nstate \"A\" as a\n[*] --> a : \\@eq(x)\n@enduml\n",
			want:   "@startuml\nstate \"A\" as a\n[*] --> a : @eq\\(x)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, out, stderr := rewrite(tt.source, "-evaluator-go")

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
	requirePython(t)
	tests := map[string]struct {
		source string
		args   []string
		want   string
	}{
		"the Python glue (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 ∧ $m' == 0\na --> a : e ; ; $n' == $n + 1\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.python_glue"},
			want:   "@startuml\n' CSDF-LANGUAGE python 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' == 0 and $m' == 0\na --> a : e ; ; $n' == $n + 1 and csdfbuiltin.any_value($m', \"Nat\")\n@enduml\n",
		},
		"the Japanese glue (representative value)": {
			source: "@startuml\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : $n' は0 ∧ $m' は0\na --> a : e ; ; $n' は $n の次\n@enduml\n",
			args:   []string{"-evaluator-module", "csdfbmc.nl_glue ja"},
			want:   "@startuml\n' CSDF-LANGUAGE ja 2\nstate \"A\" as a\na : n ; Nat\na : m ; Nat\n[*] --> a : [|$n' は0|] かつ [|$m' は0|]\na --> a : e ; ; [|$n' は $n の次|] かつ {|$m' は<|Nat|>型の任意の値|}\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, got, stderr := rewrite(tt.source, tt.args...)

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
	exit, _, stderr := rewrite("@startuml\nstate \"A\" as a\na : n\n[*] --> a\n@enduml\n", "-evaluator-go")

	// Assert
	if exit != 2 || !strings.Contains(stderr, "the variable n of a has no type") {
		t.Errorf("want 2 naming n, got %d: %s", exit, stderr)
	}
}

// -rewrite of a diagram declaring representations rewrites each through
// the glue of its language and leaves the others' segments as written.
func TestRewriteRewritesEachRepresentationThroughItsGlue(t *testing.T) {
	tests := map[string]struct{ source, want string }{
		"two representations of go (representative value)": {
			source: "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @eq(n', n)\n@enduml\n",
			want:   "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; csdfbuiltin.Eq($n', $n) \\n ; ; csdfbuiltin.Eq($n', $n)\n@enduml\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, got, stderr := rewrite(tt.source, "-")

			// Verify
			if exit != 0 {
				t.Fatalf("want 0, got %d: %s", exit, stderr)
			}
			if d := cmp.Diff(tt.want, got); d != "" {
				t.Errorf("(-want +got):\n%s", d)
			}
		})
	}
}

func TestRewriteRefusesARepresentationItCannotRewrite(t *testing.T) {
	tests := map[string]struct{ source, wantErr string }{
		"a representation of no language holding the tools' syntax": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE b go 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @eq(n', n)\n@enduml\n",
			wantErr: "the representation a records no language",
		},
		"a language no glue given reads": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE a go 2\n' CSDF-LANGUAGE b python 2\nstate \"S\" as s\ns : n ; N\ns --> s : e ; ; @eq(n', n) \\n ; ; @eq(n', n)\n@enduml\n",
			wantErr: "no glue given reads the language python of the representation b",
		},
		"a diagram declaring representations that does not read": {
			source:  "@startuml\n' CSDF-REPRESENTATIONS a b\n' CSDF-LANGUAGE go 2\nstate \"S\" as s\n@enduml\n",
			wantErr: "names go, which is no representation the diagram declares",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exit, _, stderr := rewrite(tt.source, "-")

			// Verify
			if exit != 2 || !strings.Contains(stderr, tt.wantErr) {
				t.Errorf("want 2 and %q, got %d: %s", tt.wantErr, exit, stderr)
			}
		})
	}
}
