package csdfpromotecmd

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/csdf"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

const membersPath = "../../../examples/promote/MEMBERS.puml"

var update = flag.Bool("update", false, "rewrite the recorded expansions")

// TestNewMainFuncExpandsTheRecordedExamples expands every worked example and
// compares it with the expansion recorded next to it, which makes a change
// in what csdfpromote prints visible in review. Run with -update to rewrite
// them.
func TestNewMainFuncExpandsTheRecordedExamples(t *testing.T) {
	const dir = "../../../examples/promote"
	paths, err := filepath.Glob(filepath.Join(dir, "*.puml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, ".expanded.puml") {
			continue
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Setup: an example is expanded through the glue of the
			// language its recorded expansion records.
			golden := strings.TrimSuffix(path, ".puml") + ".expanded.puml"
			glue := glueOfRecorded(t, golden)
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(resolvedTreeOf(t, path))

			// Execute
			exitStatus := cmdFunc(glue, spy.New())

			// Assert
			if exitStatus != 0 {
				t.Log(spy.Stderr.String())
				t.Fatalf("want 0, got %d", exitStatus)
			}
			// The recording leaves the title out, which the command fills
			// with the command line that produced it.
			got := tools.Untitled(spy.Stdout.String())
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			bs, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v; run the test with -update to record it", err)
			}
			if diff := cmp.Diff(string(bs), got); diff != "" {
				t.Errorf("mismatch (-recorded +got):\n%s", diff)
			}
		})
	}
}

// resolvedTreeOf is the JSON csdfinclude prints for the diagram at path.
func resolvedTreeOf(t *testing.T, path string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolvedTreeOfSource(t, path, string(src))
}

// resolvedTreeOfSource is the JSON csdfinclude prints for source, parsed
// as read from path.
func resolvedTreeOfSource(t *testing.T, path, source string) string {
	t.Helper()
	tree, err := csdf.Parse(path, source)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := coreio.ResolveFileIncludes(tree, csdf.BaseDirOfTree(tree))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := csdf.MarshalSyntaxTree(resolved)
	if err != nil {
		t.Fatal(err)
	}
	return string(bs)
}

// syntaxTreeOf is the JSON csdfparse prints for the diagram at path.
func syntaxTreeOf(t *testing.T, path string) string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tree, err := csdf.Parse(path, string(src))
	if err != nil {
		t.Fatal(err)
	}
	bs, err := csdf.MarshalSyntaxTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	return string(bs)
}

// The command's other runs differ only in what they print, so they are one
// table: the arguments, the exit status, and what standard output has to say.
func TestNewMainFunc(t *testing.T) {
	cases := map[string]struct {
		args            []string
		stdin           string
		stdinTreeOf     string // the path whose syntax tree is the standard input
		stdinResolvedOf string // the path whose resolved syntax tree is the standard input
		stdinSourceAt   string // the path stdin is parsed as read from, its tree resolved, when set
		wantExit        int
		wantStdoutEmpty bool
		wantStdout      []string
		wantNoStdout    []string
		wantStderr      string
	}{
		"-no-comments is refused as an unknown flag": {
			args:            []string{"-no-comments"},
			stdinResolvedOf: membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "flag provided but not defined: -no-comments",
		},
		"-lint-only prints nothing": {
			args:            []string{"-lint-only"},
			stdinResolvedOf: membersPath,
			wantStdoutEmpty: true,
		},
		"-json is refused as an unknown flag": {
			args:            []string{"-json"},
			stdinResolvedOf: membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "flag provided but not defined: -json",
		},
		"-format json prints the expansion as csdfparse prints a diagram": {
			args:            []string{"-format", "json"},
			stdinResolvedOf: membersPath,
			wantStdout:      []string{`"version":3`, `csdfbuiltin.Notin(`},
			wantNoStdout:    []string{"@startuml", `"origin"`},
		},
		"-format json prints a diagram with no directive as it is, its end edge included": {
			args:            []string{"-format", "json"},
			stdinResolvedOf: "../../../examples/valid/skip.puml",
			wantStdout:      []string{`"version":3`, `"ends":[{"src":"s0","guard":[]}]`},
		},
		"an input function of a local diagram is promoted by substitution into its inputs, in a CSDF recording its post mode": {
			args:            []string{"-evaluator-module", "csdfbmc.python_glue"},
			stdinResolvedOf: "testdata/INPUTS.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n",
				`running --> running : start?k?job ; csdfbuiltin.at(${cs[k]}, "idle") and ($job == ${cs[k].n} + 1 and $job <= 3) and csdfbuiltin.inputs("Jobs", (${cs[k].n},), ($job,)) ;`},
		},
		"an input function of a local diagram is promoted by substitution into its inputs, in the Go glue's spelling": {
			stdinResolvedOf: "testdata/INPUTS_GO.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n",
				`running --> running : start?k?job ; csdfbuiltin.At(${cs[k]}, "idle") && ($job == ${cs[k].n} + 1 && $job <= 3) && csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names(${cs[k].n}), csdfbuiltin.Names($job)) ;`},
		},
		"an input function of the global diagram is conjoined to every edge of its channel, given the global state variables": {
			args:            []string{"-evaluator-module", "csdfbmc.python_glue"},
			stdinResolvedOf: "testdata/GLOBAL.puml",
			wantStdout:      []string{"' CSDF-POST-MODE predicate\n", `running --> running : make?k ; csdfbuiltin.notin($k, $cs) and csdfbuiltin.inputs("Keys", ($cs,), ($k,)) ;`},
		},
		"an input function of the global diagram on a field a local edge sends is refused with exit 2": {
			stdinResolvedOf: "testdata/GLOBAL_SENT.puml",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "start?j?job: the input function Jobs gives the field job of the channel start, which another process sends",
		},
		"an input function on a field another instance of a sync sends is refused with exit 2": {
			stdinResolvedOf: "testdata/SYNC.puml",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "start?k?j?job: the input function Jobs gives the field job of the channel start, which another process sends",
		},
		"a diagram with no directive is printed as it is": {
			stdinResolvedOf: "../../../examples/valid/skip.puml",
			wantStdout:      []string{"s0 --> [*]"},
		},
		"an unknown -format is refused": {
			args:            []string{"-format", "tsv"},
			stdinResolvedOf: membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "unknown output",
		},
		"-template is refused with -format json": {
			args:            []string{"-template", "../../../examples/promote/templates/ja.tmpl", "-format", "json"},
			stdinResolvedOf: membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "-format json takes none",
		},
		"-only is refused as an unknown flag": {
			args:            []string{"-only", "receipts"},
			stdinResolvedOf: "../../../examples/promote/RECEIPTS.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "flag provided but not defined: -only",
		},
		"-v prints the version": {
			args:       []string{"-v"},
			wantStdout: []string{version.Version + "\n"},
		},
		// The sync names a map no block promotes.
		"an unsound promotion is refused, with the reason and no diagram": {
			stdinSourceAt: "../../../examples/promote/A.puml",
			stdin: `@startuml A
state "稼働中" as running {
  state "members : (会員ID : 会員ID) ⇸ Member" as runningMembers <<promote>> {
    !include local/MEMBER.puml
  }
}
[*] --> running
note as s
  sync OPEN : reviews(審査ID)
end note
@enduml
`,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "reviews",
		},
		"a syntax tree with no directive is read": {
			args:        []string{"-format", "json"},
			stdinTreeOf: "../../../examples/valid/skip.puml",
			wantStdout:  []string{`"ends":[{"src":"s0","guard":[]}]`},
		},
		// The file the !include names is there, but csdfinclude resolves it.
		"an unresolved !include is refused, naming csdfinclude": {
			args:            []string{"-format", "json"},
			stdinTreeOf:     membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "csdfinclude",
		},
		"a syntax tree with its !include resolved is expanded": {
			args:            []string{"-format", "json"},
			stdinResolvedOf: membersPath,
			wantStdout:      []string{`"version":3`, `csdfbuiltin.Notin(`},
		},
		"PlantUML is refused, naming csdfparse": {
			stdin:           "@startuml\nstate \"S\" as s0\n[*] --> s0\n@enduml\n",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "run csdfparse on the diagram first",
		},
		"a CSDF-INPUTS line gives every edge of its channel the input function on the fields at its positions": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS start = Jobs; 2, 1
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt: "../../../examples/valid/skip.puml",
			wantStdout:    []string{`{"args":[{"kind":"free","name":"n"},{"kind":"free","name":"prio"},{"kind":"free","name":"job"}],"function":"csdfbuiltin.Inputs(\"Jobs\", csdfbuiltin.Names($_0), csdfbuiltin.Names($_1, $_2))"`, `{"args":[{"kind":"free","name":"n"},{"kind":"free","name":"level"},{"kind":"free","name":"task"}],"function":"csdfbuiltin.Inputs(\"Jobs\", csdfbuiltin.Names($_0), csdfbuiltin.Names($_1, $_2))"`},
		},
		"a diagram with an input function is printed with its marker": {
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS start = Jobs; 1
idle --> idle : start?job
note as channels
  channel start : Job
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt: "../../../examples/valid/skip.puml",
			wantStdout:    []string{`idle --> idle : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job))`},
		},
		"a CSDF-INPUTS line naming a channel no edge carries is refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS begin = Jobs; 1
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of begin at line 7: no edge of the diagram is on begin",
		},
		"a CSDF-INPUTS line at a position no field is at is refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS start = Jobs; 3
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of start at line 7: the edge idle --> busy at line 8 has no received field at position 3",
		},
		"a CSDF-INPUTS line at the position of a sent field is refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS stop = Jobs; 1
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of stop at line 7: the edge busy --> idle at line 10 has no received field at position 1",
		},
		"a CSDF-INPUTS line listing a position twice is refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS start = Jobs; 1, 1
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of start at line 7 lists the position 1 twice",
		},
		"two CSDF-INPUTS lines for one channel are refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-INPUTS start = Jobs; 1
' CSDF-INPUTS start = Tasks; 2
idle --> busy : start?job?prio ; $prio > 0
busy --> idle : start?task?level
busy --> idle : stop!n
note as channels
  channel start : Job.Prio
  channel stop : Count
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of start at line 8: the channel start has one at line 7 already",
		},
		"an input function a tool wrote is read back": {
			args: []string{"-format", "json"},
			stdin: `@startuml
' CSDF-POST-MODE predicate
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
idle --> busy : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job))
note as channels
  channel start : Job
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt: "../../../examples/valid/skip.puml",
			wantStdout:    []string{`"function":"csdfbuiltin.Inputs(\"Jobs\", csdfbuiltin.Names($_0), csdfbuiltin.Names($_1))"`},
		},
		"an input function in a CSDF recording no post mode is refused": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
state "Busy" as busy
busy : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
idle --> busy : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job))
note as channels
  channel start : Job
end note
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "@inputs is written by the tools",
		},
		"the language a CSDF-LANGUAGE line records is in the JSON": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt: "../../../examples/valid/skip.puml",
			wantStdout:    []string{`"language":{"name":"go","version":"1"}`},
		},
		"an author-written exists marker binds its name, given the glue": {
			args: []string{"-evaluator-go", "-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.Exists("Count", $k, csdfbuiltin.Eq($n', $k))
' CSDF-LANGUAGE go 1
@enduml
`,
			stdinSourceAt: "../../../examples/valid/skip.puml",
			wantStdout:    []string{`"language":{"name":"go","version":"1"}`, `csdfbuiltin.Exists(\"Count\"`},
		},
		"the constructs of a promotion are markers, given the glue": {
			args:            []string{"-evaluator-go"},
			stdinResolvedOf: "../../../examples/promote/OPENCLOSE.puml",
			wantStdout:      []string{"' CSDF-LANGUAGE go 1\n", "csdfbuiltin.At(", "csdfbuiltin.Frame("},
			wantNoStdout:    []string{"@at", "@update", "@frame", "@in(", "@notin", "@eq"},
		},
		"-template glosses the constructs the markers spell, given the glue": {
			args:            []string{"-evaluator-module", "csdfbmc.nl_glue ja", "-template", "../../../examples/promote/templates/ja.tmpl"},
			stdinResolvedOf: "../../../examples/promote/MEMBERS.puml",
			wantStdout:      []string{"' members[会員ID] は〈memActive〉 ∧ members' は members の 会員ID 以外を変えない", `{|${members[会員ID]} は<|memActive|>のいずれかの状態にある|}`},
		},
		"a diagram recording another language is refused with exit 2, given the glue": {
			args: []string{"-evaluator-go"},
			stdin: `@startuml
' CSDF-LANGUAGE python 1
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.eq($n', 0)
@enduml
`,
			stdinSourceAt:   "../../../examples/valid/skip.puml",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "records the language python 1, but the go glue reads go, marker version 1",
		},
		"a warning is printed at its level": {
			args:            []string{"-evaluator-module", "csdfbmc.nl_glue ja"},
			stdinResolvedOf: "../../../examples/promote/MODES.puml",
			wantStderr:      "info: reviews: frozen in degraded",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			stdin := c.stdin
			if c.stdinTreeOf != "" {
				stdin = syntaxTreeOf(t, c.stdinTreeOf)
			}
			if c.stdinResolvedOf != "" {
				stdin = resolvedTreeOf(t, c.stdinResolvedOf)
			}
			if c.stdinSourceAt != "" {
				stdin = resolvedTreeOfSource(t, c.stdinSourceAt, c.stdin)
			}
			spy.Stdin = strings.NewReader(stdin)

			exitStatus := cmdFunc(withAGlue(c.args), spy.New())

			if exitStatus != c.wantExit {
				t.Log(spy.Stderr.String())
				t.Fatalf("want %d, got %d", c.wantExit, exitStatus)
			}

			stdout := spy.Stdout.String()
			if c.wantStdoutEmpty && stdout != "" {
				t.Errorf("want no output, got %q", stdout)
			}
			for _, want := range c.wantStdout {
				if !strings.Contains(stdout, want) {
					t.Errorf("want %q in the output, got:\n%s", want, stdout)
				}
			}
			for _, unwanted := range c.wantNoStdout {
				if strings.Contains(stdout, unwanted) {
					t.Errorf("want no %q in the output, got:\n%s", unwanted, stdout)
				}
			}
			if c.wantStderr != "" && !strings.Contains(spy.Stderr.String(), c.wantStderr) {
				t.Errorf("want %q on stderr, got %q", c.wantStderr, spy.Stderr.String())
			}
		})
	}
}

// glueOfRecorded is the options naming the glue of the language the
// CSDF at path records: the Go glue's table for go, else the module of the
// language's reference glue, skipping the test without python3.
func glueOfRecorded(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^' CSDF-LANGUAGE (\S+) `).FindSubmatch(data)
	if m == nil {
		t.Fatalf("%s records no language", path)
	}
	modules := map[string]string{"python": "csdfbmc.python_glue", "ja": "csdfbmc.nl_glue ja", "en": "csdfbmc.nl_glue en"}
	language := string(m[1])
	if language == "go" {
		return []string{"-evaluator-go"}
	}
	module, ok := modules[language]
	if !ok {
		t.Fatalf("%s records the language %s, which no reference glue reads", path, language)
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is not on the PATH")
	}
	return []string{"-evaluator-module", module}
}

// withAGlue is args naming the Go glue unless they name a glue.
func withAGlue(args []string) []string {
	for _, a := range args {
		if strings.HasPrefix(a, "-evaluator") {
			return args
		}
	}
	return append([]string{"-evaluator-go"}, args...)
}

// A clause the glue cannot write as one atom of its language, conjoining
// its constructs with an atom of another language, is refused with exit 2,
// naming the edge and the clause.
func TestNewMainFuncRefusesAClauseOfAnotherLanguageThanItsGlue(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Stdin = strings.NewReader(resolvedTreeOf(t, membersPath))

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator-go"}, spy.New())

	// Assert
	if exit != 2 {
		t.Errorf("want 2, got %d", exit)
	}
	for _, want := range []string{"running --> running", "${members[会員ID].checkouts} が 0"} {
		if !strings.Contains(spy.Stderr.String(), want) {
			t.Errorf("want %q in %q", want, spy.Stderr.String())
		}
	}
}
