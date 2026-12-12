package csdflintcmd_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/lintreport"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/tools/csdflint/csdflintcmd"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"github.com/google/go-cmp/cmp"
)

func TestNewMainFuncWritesOnlyTheHeaderForACleanDiagram(t *testing.T) {
	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", filepath.Join("testdata", "clean.puml"))

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	want := "file\tstart_line\tend_line\trule\tseverity\tmessage\n"
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncLeavesATauSelfTransitionToCsdflivelockfree(t *testing.T) {
	// Setup: a reachable tau cycle is what csdflivelockfree's IR says by
	// structurally, so csdflint reports nothing of it.
	path := filepath.Join("testdata", "selfloop.puml")

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", path)

	// Assert: neither a warning nor a hint is a failure.
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	rows, err := lintreport.ReadTSV(strings.NewReader(spy.Stdout.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("want no finding, got %v", rows)
	}
}

func TestNewMainFuncFailsOnAnErrorButStillWritesTheFinding(t *testing.T) {
	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", filepath.Join("testdata", "syntaxerror.puml"))

	// Assert
	if exitStatus != 1 {
		t.Errorf("want 1, got %d", exitStatus)
	}
	out := spy.Stdout.String()
	if !strings.Contains(out, "\tERROR\t") || !strings.Contains(out, "syntax-error") {
		t.Errorf("want the ERROR finding, got %q", out)
	}
	if !strings.Contains(spy.Stderr.String(), "Error:") {
		t.Errorf("want the failure said on stderr, got %q", spy.Stderr.String())
	}
}

func TestNewMainFuncRefusesAConstructOfTheToolsOwnSyntaxAsASyntaxError(t *testing.T) {
	// Setup
	path := filepath.Join("testdata", "oldsyntax.puml")

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", path)

	// Assert
	if exitStatus != 1 {
		t.Errorf("want 1, got %d", exitStatus)
	}
	want := "file\tstart_line\tend_line\trule\tseverity\tmessage\n" +
		path + "\t4\t4\tsyntax-error\tERROR\tThe parser stopped here: the construct @eq at 0 is the tools' own syntax, which is no longer read: csdflint -rewrite writes it as a glue's marker (docs/NO_BUILTIN_SYNTAX.md). Fix the syntax before reading any other finding: every other rule is skipped while the file does not parse. The grammar is in docs/SYNTAX.md.\n"
	if diff := cmp.Diff(want, spy.Stdout.String()); diff != "" {
		t.Error(diff)
	}
}

func TestNewMainFuncLintsEveryFileGiven(t *testing.T) {
	// Setup
	clean := filepath.Join("testdata", "clean.puml")
	selfLoop := filepath.Join("testdata", "observableloop.puml")

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, "", clean, selfLoop)

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	if got := strings.Count(spy.Stdout.String(), selfLoop+"\t"); got != 1 {
		t.Errorf("want 1 finding of %s, got %d", selfLoop, got)
	}
}

func TestNewMainFuncNamesStandardInputAsDash(t *testing.T) {
	// Setup
	cmdFunc := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader("@startuml\nstate \"s0\" as s0\n[*] --> s0\ns0 --> s0 : a\n' CSDF-POST-MODE predicate\n@enduml\n")

	// Execute
	exitStatus := cmdFunc(nil, spy.New(t.Context()))

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	if !strings.Contains(spy.Stdout.String(), "-\t4\t4\tself-transition-repeatable\tHINT\t") {
		t.Errorf("want a finding about standard input, got %q", spy.Stdout.String())
	}
}

func TestNewMainFuncListsEveryRuleOfTheCatalog(t *testing.T) {
	type testCase struct {
		Args   []string
		Indent string
		Output func(spy *cli.ProcInoutSpy) string
	}
	testCases := map[string]testCase{
		"-list-rules": {Args: []string{"-list-rules"}, Indent: "", Output: func(spy *cli.ProcInoutSpy) string { return spy.Stdout.String() }},
		"the usage":   {Args: []string{"-h"}, Indent: "  ", Output: func(spy *cli.ProcInoutSpy) string { return spy.Stderr.String() }},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			catalog := lint.Catalog()

			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", tc.Args...)

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			for _, rule := range catalog {
				want := "\n" + tc.Indent + rule.ID + ": " + rule.Description + "\n"
				if !strings.Contains("\n"+tc.Output(spy), want) {
					t.Errorf("want %q, got %q", want, tc.Output(spy))
				}
			}
		})
	}
}

func TestNewMainFuncReportsTheAtomsTheGlueDoesNotRead(t *testing.T) {
	// Setup
	path := filepath.Join("testdata", "atoms.puml")

	// Execute
	pythontest.Require(t)
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", gluetest.Evaluator(glueEnv, "python"), path)

	// Assert
	if exitStatus != 1 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 1, got %d", exitStatus)
	}
	rows, err := lintreport.ReadTSV(strings.NewReader(spy.Stdout.String()))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, row := range rows {
		if row.RuleID == "atom-not-in-language" {
			got = append(got, fmt.Sprintf("%d %d %s %s", row.StartLine, row.EndLine, row.RuleID, row.Severity))
		}
	}
	want := []string{
		"6 6 atom-not-in-language ERROR",
		"7 7 atom-not-in-language ERROR",
	}
	if !slices.Equal(want, got) {
		t.Errorf("findings mismatch (-want +got):\n%s\n%s", cmp.Diff(want, got), spy.Stdout.String())
	}
	for _, said := range []string{"LIMIT is neither a builtin nor a definition", "a post atom of this glue is"} {
		if !strings.Contains(spy.Stdout.String(), said) {
			t.Errorf("want %q said, got %q", said, spy.Stdout.String())
		}
	}
}

// Of a glue that does not answer lint, such as a prover glue, the rules
// run and the atoms are said not to be checked.
func TestNewMainFuncSaysTheAtomsAreNotCheckedOfAGlueThatDoesNotAnswerLint(t *testing.T) {
	// Setup
	glue := gluetest.Built(t, "csdfglue-isabelle-noprover")

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", "isabelle="+glue, filepath.Join("testdata", "atoms_isabelle.puml"))

	// Assert
	if exitStatus != 0 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 0, got %d", exitStatus)
	}
	want := "testdata/atoms_isabelle.puml\t5\t5\tatom-language-unchecked\tHINT\tThe atoms are not checked against the isabelle language: the isabelle glue does not answer lint, so atom-not-in-language does not run on them.\n"
	if !strings.Contains(spy.Stdout.String(), want) {
		t.Errorf("want %q written, got %q", want, spy.Stdout.String())
	}
}

func TestNewMainFuncFailsWithTwoOnAGlueItCannotUse(t *testing.T) {
	type testCase struct {
		Evaluator string
		WantSaid  string
	}
	testCases := map[string]testCase{
		"a glue that ends at once": {Evaluator: "sh -c 'exit 0'", WantSaid: "the glue ended without answering"},
		"a glue that ends after its hello": {
			Evaluator: `sh -c 'read line; echo "{\"language\": \"fake\", \"protocol\": 3, \"supports\": [\"lint\"]}"'`,
			WantSaid:  "the fake glue does not provide rendering",
		},
		"a blank command line": {Evaluator: "  ", WantSaid: "the command line of a glue is empty"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", "fake="+tc.Evaluator, filepath.Join("testdata", "atoms_fake.puml"))

			// Assert
			if exitStatus != 2 {
				t.Errorf("want 2, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stderr.String(), tc.WantSaid) {
				t.Errorf("want %q said, got %q", tc.WantSaid, spy.Stderr.String())
			}
		})
	}
}

func TestNewMainFuncReadsTheAtomsThroughAGlueModule(t *testing.T) {
	// Setup: the embedded sources unpacked into a cache of the test's own.
	pythontest.Require(t)
	cmdFunc := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = map[string]string{"CSDFBMC_CACHE": t.TempDir()}

	// Execute
	exitStatus := cmdFunc([]string{"-evaluator", gluetest.Evaluator(glueEnv, "python"), filepath.Join("testdata", "atoms.puml")}, spy.New(t.Context()))

	// Assert
	if exitStatus != 1 {
		t.Log(spy.Stderr.String())
		t.Errorf("want 1, got %d", exitStatus)
	}
	if !strings.Contains(spy.Stdout.String(), "LIMIT is neither a builtin nor a definition") {
		t.Errorf("want the undefined name reported, got %q", spy.Stdout.String())
	}
}

func TestNewMainFuncSaysWhatItRefusesOrDoesNotLint(t *testing.T) {
	unknownDisable := filepath.Join("testdata", "unknowndisable.puml")
	promotion := filepath.Join("testdata", "promotion.puml")
	tests := map[string]struct {
		path       string
		wantExit   int
		wantStdout string
		wantStderr string
	}{
		"a malformed disable is refused with status 2, naming its line (representative value)": {
			path:       unknownDisable,
			wantExit:   2,
			wantStderr: "Error: " + unknownDisable + `:3: CSDF-LINT-DISABLE names the rule "no-such-rule", which csdflint does not have; csdflint -list-rules lists them` + "\n",
		},
		"a promotion source is said not to be linted, with no request to fix its syntax (representative value)": {
			path:       promotion,
			wantExit:   1,
			wantStdout: "file\tstart_line\tend_line\trule\tseverity\tmessage\n" + promotion + "\t5\t5\tsyntax-error\tERROR\tThis file holds promotion directives, and csdflint does not lint a promotion source: its edges are not the whole of its behaviour. Lint the local diagrams it includes instead.\n",
			wantStderr: "Error: csdflintcmd.NewMainFunc: the input has errors\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", tt.path)

			// Assert
			if exitStatus != tt.wantExit {
				t.Errorf("want %d, got %d", tt.wantExit, exitStatus)
			}
			if diff := cmp.Diff(tt.wantStdout, spy.Stdout.String()); diff != "" {
				t.Errorf("stdout (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(tt.wantStderr, spy.Stderr.String()); diff != "" {
				t.Errorf("stderr (-want +got):\n%s", diff)
			}
		})
	}
}

func TestUsageSpeaksOfConstructsNotBuiltins(t *testing.T) {
	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-h")

	// Assert: the tools' own syntax is gone but for what -rewrite reads.
	if exitStatus != 0 {
		t.Errorf("want 0, got %d", exitStatus)
	}
	usage := spy.Stderr.String()
	for _, stale := range []string{"builtin", "@opaque", "@[from := to]"} {
		if strings.Contains(usage, stale) {
			t.Errorf("want no %q in the usage, got %q", stale, usage)
		}
	}
}

func TestNewMainFuncWritesThePostAndItsAnyValueAsTheDiagramSpellsThem(t *testing.T) {
	type testCase struct {
		Edge string
		Want string // in the TSV, which quotes a message holding a double quote.
	}

	testCases := map[string]testCase{
		"a post holding the Go glue's any_value is quoted as written (representative value)": {
			Edge: `s0 --> s0 : a ; ; csdfbuiltin.AnyValue($m', "Nat")`,
			Want: "-\t7\t7\tpost-leaves-variable-free\tHINT\t\"The edge `s0` -> `s0` on `a` has the post `csdfbuiltin.AnyValue($m', \"\"Nat\"\")`, which does not name `n'`",
		},
		"the choice is suggested as the Go glue's any_value (representative value)": {
			Edge: "s0 --> s0 : a ; ; csdfbuiltin.Eq($m', $m)",
			Want: "if the choice is intended, say so with any_value, such as `csdfbuiltin.AnyValue($n', \"\"Nat\"\")`.",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup: a diagram of the Go glue whose edge leaves n free.
			cmdFunc := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = glueEnv
			spy.Stdin = strings.NewReader(strings.Join([]string{
				"@startuml",
				"' CSDF-LANGUAGE go 2",
				`state "s0" as s0`,
				"s0 : n ; Nat",
				"s0 : m ; Nat",
				"[*] --> s0 : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) && csdfbuiltin.Eq($m', csdfbuiltin.Int(0))",
				testCase.Edge,
				"' CSDF-POST-MODE predicate\n@enduml",
				"",
			}, "\n"))

			// Execute
			exitStatus := cmdFunc(nil, spy.New(t.Context()))

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Errorf("want 0, got %d", exitStatus)
			}
			if !strings.Contains(spy.Stdout.String(), testCase.Want) {
				t.Errorf("want %q in\n%s", testCase.Want, spy.Stdout.String())
			}
		})
	}
}

// With no glue given, the atoms are checked through the default glue of the
// language the file records, csdfglue-LANG on the PATH, which reads its
// markers; with none on the PATH the file is refused, naming the glue.
func TestNewMainFuncChecksTheAtomsThroughTheDefaultGlueOfTheLanguageRecorded(t *testing.T) {
	testCases := map[string]struct {
		Env        map[string]string
		WantExit   int
		WantStdout string
		WantStderr string
	}{
		"the default glue on the PATH": {
			Env:        glueEnv,
			WantExit:   1,
			WantStdout: "atom-not-in-language\tERROR\tThe post atom `$n' == 0` is not one the glue reads: is no post atom of the Go glue",
		},
		"none on the PATH": {
			Env:        map[string]string{"PATH": t.TempDir()},
			WantExit:   2,
			WantStderr: "csdfglue-go is not on the PATH",
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			exitStatus, spy := cli.RunSpied(t.Context(), command(), tc.Env, "", filepath.Join("testdata", "recorded.puml"))

			// Assert
			if exitStatus != tc.WantExit {
				t.Errorf("want %d, got %d; stderr %q", tc.WantExit, exitStatus, spy.Stderr.String())
			}
			if !strings.Contains(spy.Stdout.String(), tc.WantStdout) || !strings.Contains(spy.Stderr.String(), tc.WantStderr) {
				t.Errorf("want %q in stdout and %q in stderr, got %q and %q", tc.WantStdout, tc.WantStderr, spy.Stdout.String(), spy.Stderr.String())
			}
		})
	}
}

// A diagram declaring representations is linted in each, as csdfswitch
// prints it, a finding naming its file FILE#REPRESENTATION; a
// CSDF-LINT-DISABLE is unused only when its rule reports nothing on its
// edge in every representation.
func TestNewMainFuncLintsEveryRepresentationOfADiagram(t *testing.T) {
	tests := map[string]struct {
		fixture  string
		wantExit int
		want     []string
	}{
		"a finding of one representation": {fixture: "representations.puml", wantExit: 1, want: []string{"#b 9 atom-not-in-language"}},
		"a disable used in one only":      {fixture: "representations_disable.puml", wantExit: 0},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			path := filepath.Join("testdata", tc.fixture)

			// Execute
			pythontest.Require(t)
			exitStatus, spy := cli.RunSpied(t.Context(), command(), nil, "", "-evaluator", gluetest.Evaluator(glueEnv, "python"), path)

			// Assert
			rows, err := lintreport.ReadTSV(strings.NewReader(spy.Stdout.String()))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, row := range rows {
				got = append(got, fmt.Sprintf("%s %d %s", strings.TrimPrefix(row.File, path), row.StartLine, row.RuleID))
			}
			if exitStatus != tc.wantExit || !cmp.Equal(tc.want, got) {
				t.Errorf("exit %d, findings %v; want %d, %v\n%s", exitStatus, got, tc.wantExit, tc.want, spy.Stderr.String())
			}

			// Teardown: nothing to undo.
		})
	}
}

// command is the command under test.
func command() cli.CommandFunc {
	return tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())
}

// -post-mode gives the post mode of a diagram recording none, and one
// recording another is refused with 2, naming both
// (docs/DIRECTIVES.md).
func TestNewMainFuncReadsThePostModeTheOptionGives(t *testing.T) {
	const unrecorded = "@startuml\n' CSDF-LANGUAGE python 2\nstate \"s0\" as s0\ns0 : n ; Nat\n[*] --> s0 : $n' == 0\n@enduml\n"
	cases := map[string]struct {
		args       []string
		stdin      string
		wantStatus int
		wantOut    string
		wantErr    string
	}{
		"a predicate diagram recording none, read as predicates by the option (representative value)": {
			args: []string{"-post-mode", "predicate"}, stdin: unrecorded, wantOut: "file\tstart_line\tend_line\trule\tseverity\tmessage\n",
		},
		"a predicate diagram recording none, read as next-state functions by default (boundary value)": {
			stdin: unrecorded, wantStatus: 1, wantOut: "a next-state function of the start reads nothing",
		},
		"a diagram recording another mode, refused (boundary value)": {
			args: []string{"-post-mode", "next-state-func"}, stdin: strings.Replace(unrecorded, "@enduml", "' CSDF-POST-MODE predicate\n@enduml", 1),
			wantStatus: 2, wantErr: "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func",
		},
		"a mode the option does not know, refused (boundary value)": {
			args: []string{"-post-mode", "guess"}, stdin: unrecorded, wantStatus: 1, wantErr: `the post mode "guess" is neither predicate nor next-state-func`,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			cmdFunc := tools.NewCommandFunc(csdflintcmd.NewParseOptionsFunc(), csdflintcmd.NewMainFunc())
			spy := gluetest.Spy(glueEnv)
			spy.Stdin = strings.NewReader(c.stdin)

			// Execute
			exitStatus := cmdFunc(c.args, spy.New(t.Context()))

			// Assert
			if exitStatus != c.wantStatus {
				t.Errorf("want %d, got %d: %s", c.wantStatus, exitStatus, spy.Stderr.String())
			}
			if !strings.Contains(spy.Stdout.String(), c.wantOut) {
				t.Errorf("want %q in the output, got %q", c.wantOut, spy.Stdout.String())
			}
			if !strings.Contains(spy.Stderr.String(), c.wantErr) {
				t.Errorf("want %q in the error, got %q", c.wantErr, spy.Stderr.String())
			}
		})
	}
}

func TestNewMainFuncRefusesADiagramRecordingNoLanguage(t *testing.T) {
	// Setup: a diagram with no ' CSDF-LANGUAGE line, which no glue is
	// the glue of (docs/NO_BUILTIN_SYNTAX.md, The language of a CSDF).
	source := "@startuml\nstate \"A\" as a\na : n ; Nat\n[*] --> a : $n' is 0\n' CSDF-POST-MODE predicate\n@enduml\n"

	// Execute
	exitStatus, spy := cli.RunSpied(t.Context(), command(), glueEnv, source, "-")

	// Assert
	if exitStatus != 2 {
		t.Errorf("want 2, got %d", exitStatus)
	}
	want := "line 4, the post: \"$n' is 0\": the diagram holds a clause but records no language: record it by csdflint -rewrite -evaluator LANG=CMD"
	if !strings.Contains(spy.Stderr.String(), want) {
		t.Errorf("want %q said, got %q", want, spy.Stderr.String())
	}
}
