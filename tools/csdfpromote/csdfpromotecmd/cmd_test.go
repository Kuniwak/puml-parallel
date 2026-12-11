package csdfpromotecmd

import (
	"encoding/json"
	"flag"
	"github.com/Kuniwak/puml-parallel/v14/tools/gluetest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/cli"
	"github.com/Kuniwak/puml-parallel/v14/internal/diagramtest"
	"github.com/Kuniwak/puml-parallel/v14/internal/pythontest"
	"github.com/Kuniwak/puml-parallel/v14/tools"
	"github.com/Kuniwak/puml-parallel/v14/version"
	"github.com/google/go-cmp/cmp"
)

const (
	promoteDir  = "../../../examples/csdfpromote"
	membersPath = promoteDir + "/MEMBERS.puml"
)

var update = flag.Bool("update", false, "rewrite the recorded expansions")

// TestNewMainFuncExpandsTheRecordedExamples expands every worked example and
// every promoted diagram of the test data, and compares each with its
// recorded expansion, which makes a change in what csdfpromote prints visible
// in review. Run with -update to rewrite them.
func TestNewMainFuncExpandsTheRecordedExamples(t *testing.T) {
	for _, r := range diagramtest.RecordedExpansions {
		path, golden := filepath.Join("../../..", r.Diagram), filepath.Join("../../..", r.Expansion)
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Setup: an example is expanded through the glue of the
			// language its recorded expansion records.
			glue, env := glueOfRecorded(t, golden)
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Env = env

			// Execute
			exitStatus := cmdFunc(append(glue, path), spy.New(t.Context()))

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

// TestNewMainFuncReadsARecordedExpansionAsItsSource reads every recorded
// expansion back as JSON: it is the diagram the source expands to, its
// families included, but for where its lines come from and its name.
func TestNewMainFuncReadsARecordedExpansionAsItsSource(t *testing.T) {
	for _, r := range diagramtest.RecordedExpansions {
		source, expansion := filepath.Join("../../..", r.Diagram), filepath.Join("../../..", r.Expansion)
		t.Run(filepath.Base(expansion), func(t *testing.T) {
			// Setup
			glue, env := glueOfRecorded(t, expansion)

			// Execute
			want := jsonOfPromoted(t, env, append(glue, "-format", "json", source))
			got := jsonOfPromoted(t, env, append(glue, "-format", "json", expansion))

			// Assert
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("mismatch (-source +expansion):\n%s", diff)
			}
		})
	}
}

// jsonOfPromoted is the diagram JSON csdfpromote prints given args in env, without
// its name and where its edges were drawn, which a reading of the
// expansion tells apart from a reading of its source.
func jsonOfPromoted(t *testing.T, env map[string]string, args []string) map[string]any {
	t.Helper()
	cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
	spy := cli.SpyProcInout()
	spy.Env = env
	if status := cmdFunc(args, spy.New(t.Context())); status != 0 {
		t.Fatalf("exit %d: %s", status, spy.Stderr.String())
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(spy.Stdout.String()), &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "name")
	delete(doc, "init_drawn")
	for _, key := range []string{"edges", "ends"} {
		es, _ := doc[key].([]any)
		for _, e := range es {
			delete(e.(map[string]any), "drawn")
		}
	}
	return doc
}

// The command's other runs differ only in what they print, so they are one
// table: the arguments, the exit status, and what standard output has to say.
func TestNewMainFunc(t *testing.T) {
	cases := map[string]struct {
		args            []string
		stdin           string
		file            string // the diagram given as the argument, when set
		base            string // -base, for the diagram on standard input, when set
		wantExit        int
		wantStdoutEmpty bool
		wantStdout      []string
		wantNoStdout    []string
		wantStderr      string
	}{
		"-no-comments is refused as an unknown flag": {
			args:            []string{"-no-comments"},
			file:            membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "flag provided but not defined: -no-comments",
		},
		"-post-mode against the post mode the global diagram records is refused with exit 2": {
			args:            []string{"-post-mode", "next-state-func"},
			file:            membersPath,
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "the diagram gives ' CSDF-POST-MODE predicate, but -post-mode gives next-state-func",
		},
		"-post-mode agreeing with the global diagram writes its post mode": {
			args:       []string{"-post-mode", "predicate"},
			file:       "testdata/INPUTS_GO.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n@enduml\n"},
		},
		"-post-mode naming no post mode is refused": {
			args:            []string{"-post-mode", "relation"},
			file:            membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      `the post mode "relation" is neither predicate nor next-state-func`,
		},
		"a promotion of next-state functions writes each as the glue's marker of its term, with its local states": {
			file:       "testdata/NEXT.puml",
			wantStdout: []string{`running --> running : inc?k ; csdfbuiltin.At(csdfbuiltin.Index($cs, $k), "idle") && csdfbuiltin.Let($n < 3, $n, csdfbuiltin.Field(csdfbuiltin.Index($cs, $k), "n")) ; csdfbuiltin.Promote($cs, $k, "idle", "idle", Inc($n))`, `running --> running : make?k ; csdfbuiltin.Notin($k, $cs) ; csdfbuiltin.Create($cs, $k, "idle", Zero())`, `' CSDF-POST-MODE next-state-func`},
		},
		"a local edge's hints are kept as the lines of the edge its term is on": {
			file:       "testdata/NEXT_HINTED.puml",
			wantStdout: []string{"' CSDF-HINT-READS n: $n\nrunning --> running : inc?k ; "},
		},
		"a local tau edge in next-state-func mode is refused, naming the edge, why, that it is open, and the predicate mode to read it in meanwhile": {
			file:            "testdata/NEXT_TAU.puml",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the tau edge idle --> idle of cs: in next-state-func mode a promoted edge writes the entry of the instance its event's ID field names, and a tau names none; promoting a tau that keeps its instance is open (docs/NEXT_STATE_FUNCTIONS.md, Promotion); a promotion in CSDF-POST-MODE predicate promotes it",
		},
		"a local edge omitting its post is promoted into a term of no body, the identity, in the Go glue's spelling": {
			file:       "testdata/NEXT_KEEP.puml",
			wantStdout: []string{`running --> running : inc?k ; csdfbuiltin.At(csdfbuiltin.Index($cs, $k), "idle") && csdfbuiltin.Let($n < 3, $n, csdfbuiltin.Field(csdfbuiltin.Index($cs, $k), "n")) ; csdfbuiltin.Promote($cs, $k, "idle", "idle")`, `running --> running : make?k ; csdfbuiltin.Notin($k, $cs) ; csdfbuiltin.Create($cs, $k, "ready")`},
		},
		"a local edge omitting its post is promoted into a term of no body, in the Python glue's spelling": {
			args:       []string{"-evaluator-module", "csdfbmc.python_glue"},
			file:       "testdata/NEXT_KEEP.puml",
			wantStdout: []string{`csdfbuiltin.promote($cs, $k, "idle", "idle")`, `csdfbuiltin.create($cs, $k, "ready")`},
		},
		"a local edge omitting its post is promoted into a term of no body, in the English glue's phrase": {
			args:       []string{"-evaluator-module", "csdfbmc.nl_glue en"},
			file:       "testdata/NEXT_KEEP.puml",
			wantStdout: []string{`moves from <|idle|> to <|idle|>|}`, `is created in $cs at <|ready|>|}`},
		},
		"a promotion of next-state functions prints each term in JSON": {
			args:       []string{"-format", "json"},
			file:       "testdata/NEXT.puml",
			wantStdout: []string{`"post_mode":"next-state-func"`, `"key":{"kind":"free","name":"k"},"kind":"promote","locals":["n"],"map":{"kind":"free","name":"cs"},"source":"idle","target":"idle"`},
		},
		"-lint-only prints nothing": {
			args:            []string{"-lint-only"},
			file:            membersPath,
			wantStdoutEmpty: true,
		},
		"-json is refused as an unknown flag": {
			args:            []string{"-json"},
			file:            membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "flag provided but not defined: -json",
		},
		"-format json prints the expansion as csdfparse prints a diagram": {
			args:         []string{"-format", "json"},
			file:         membersPath,
			wantStdout:   []string{`"version":7`, `"op":"notin"`, `"hints":[`},
			wantNoStdout: []string{"@startuml", `"origin"`, `csdfbuiltin.Let(`},
		},
		"-format json prints a diagram with no directive as it is, its end edge included": {
			args:       []string{"-format", "json"},
			file:       "../../../csdf/testdata/valid/skip.puml",
			wantStdout: []string{`"version":7`, `"ends":[{"src":"s0","drawn":[{"file":"../../../csdf/testdata/valid/skip.puml","line":6}]}]`},
		},
		"an input function of a local diagram is promoted by substitution into its inputs, in a CSDF recording its post mode": {
			args: []string{"-evaluator-module", "csdfbmc.python_glue"},
			file: "testdata/INPUTS.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n",
				`running --> running : start?k?job ; csdfbuiltin.at(csdfbuiltin.index($cs, $k), "idle") and csdfbuiltin.let($job == $n + 1 and $job <= 3, $n, csdfbuiltin.field(csdfbuiltin.index($cs, $k), "n")) and csdfbuiltin.let(csdfbuiltin.inputs("Jobs", ($n,), ($job,)), $n, csdfbuiltin.field(csdfbuiltin.index($cs, $k), "n")) ;`},
		},
		"an input function of a local diagram is promoted by substitution into its inputs, in the Go glue's spelling": {
			file: "testdata/INPUTS_GO.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n",
				`running --> running : start?k?job ; csdfbuiltin.At(csdfbuiltin.Index($cs, $k), "idle") && csdfbuiltin.Let($job == $n + 1 && $job <= 3, $n, csdfbuiltin.Field(csdfbuiltin.Index($cs, $k), "n")) && csdfbuiltin.Let(csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job)), $n, csdfbuiltin.Field(csdfbuiltin.Index($cs, $k), "n")) ;`},
		},
		"an input function of the global diagram is conjoined to every edge of its channel, given the global state variables": {
			args:       []string{"-evaluator-module", "csdfbmc.python_glue"},
			file:       "testdata/GLOBAL.puml",
			wantStdout: []string{"' CSDF-POST-MODE predicate\n", `running --> running : make?k ; csdfbuiltin.notin($k, $cs) and csdfbuiltin.inputs("Keys", ($cs,), ($k,)) ;`},
		},
		"an input function of the global diagram on a field a local edge sends is refused with exit 2": {
			file:            "testdata/GLOBAL_SENT.puml",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "start?j?job: the input function Jobs gives the field job of the channel start, which another process sends",
		},
		"a bound hole read after the step inside its exists is refused with exit 2": {
			args:            []string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv)},
			stdin:           "@startuml\n' CSDF-LANGUAGE go 2\nstate \"A\" as a\na : n ; Nat\n[*] --> a : csdfbuiltin.Exists(\"Nat\", ?k, csdfbuiltin.Eq($n', ?k'))\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "?k' is bound by an exists, which has no value after the step",
		},
		"an input function on a field another instance of a sync sends is refused with exit 2": {
			file:            "testdata/SYNC.puml",
			wantExit:        2,
			wantStdoutEmpty: true,
			wantStderr:      "start?k?j?job: the input function Jobs gives the field job of the channel start, which another process sends",
		},
		"a diagram with no directive is printed as it is": {
			file:       "../../../csdf/testdata/valid/skip.puml",
			wantStdout: []string{"s0 --> [*]"},
		},
		"an unknown -format is refused": {
			args:            []string{"-format", "tsv"},
			file:            membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "unknown output",
		},
		"-template is refused with -format json": {
			args:            []string{"-template", "../../../examples/csdfpromote/templates/ja.tmpl", "-format", "json"},
			file:            membersPath,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "-format json takes none",
		},
		"-only is refused as an unknown flag": {
			args:            []string{"-only", "receipts"},
			file:            "../../../examples/csdfpromote/RECEIPTS.puml",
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
			base: "../../../examples/csdfpromote",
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
' CSDF-POST-MODE predicate
@enduml
`,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "reviews",
		},
		"the !include of a diagram file is resolved against its directory": {
			args:       []string{"-format", "json"},
			file:       membersPath,
			wantStdout: []string{`"version":7`, `"op":"notin"`},
		},
		"the !include of a diagram on standard input is resolved against -base": {
			args:       []string{"-format", "json"},
			stdin:      "@startuml G\nstate \"R\" as r {\n  state \"members : (会員ID : 会員ID) ⇸ Member\" as m <<promote>> {\n    !include local/MEMBER.puml\n  }\n}\n[*] --> r\n' CSDF-POST-MODE predicate\n@enduml\n",
			base:       "../../../examples/csdfpromote",
			wantStdout: []string{`"version":7`, `"families":[{`},
		},
		"the !include of a diagram on standard input is resolved against the current directory with no -base": {
			stdin:           "@startuml G\n!include local/MEMBER.puml\n@enduml\n",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "line 2: !include local/MEMBER.puml: no such file or directory",
		},
		"a .png with its PlantUML source embedded is read as its source": {
			file:       "../../../examples/csdfparallel/client.png",
			wantStdout: []string{"channel toolsCallReq : Tool\n"},
		},
		"an empty -base is refused, not taken for the default": {
			args:            []string{"-base", ""},
			stdin:           "@startuml G\n!include local/MEMBER.puml\n@enduml\n",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "no base directory",
		},
		"a syntax tree (JSON) is refused, wanting the diagram": {
			stdin:           `{"kind":"csdf-syntax-tree","version":6,"body":[]}`,
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "want the diagram (PlantUML or PNG), not JSON",
		},
		"a diagram with more than one representation is refused": {
			stdin:           "@startuml\nstate \"S\" as s0\n[*] --> s0 : $x == 1\\n$x == 1\n' CSDF-POST-MODE predicate\n@enduml\n",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "representation",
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:       "../../../examples/csdfparallel",
			wantStdout: []string{`{"args":[{"kind":"free","name":"n"},{"kind":"free","name":"prio"},{"kind":"free","name":"job"}],"function":"Jobs","inputs":1,"kind":"builtin","op":"inputs"}`, `{"args":[{"kind":"free","name":"n"},{"kind":"free","name":"level"},{"kind":"free","name":"task"}],"function":"Jobs","inputs":1,"kind":"builtin","op":"inputs"}`},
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:       "../../../examples/csdfparallel",
			wantStdout: []string{`idle --> idle : start?job ; csdfbuiltin.Inputs("Jobs", csdfbuiltin.Names($n), csdfbuiltin.Names($job))`},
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:            "../../../examples/csdfparallel",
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:            "../../../examples/csdfparallel",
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:            "../../../examples/csdfparallel",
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:            "../../../examples/csdfparallel",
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:            "../../../examples/csdfparallel",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the CSDF-INPUTS of start at line 8: the channel start has one at line 7 already",
		},
		"an input function a tool wrote is read back": {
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
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:       "../../../examples/csdfparallel",
			wantStdout: []string{`{"args":[{"kind":"free","name":"n"},{"kind":"free","name":"job"}],"function":"Jobs","inputs":1,"kind":"builtin","op":"inputs"}`},
		},
		"a CSDF recording no post mode is refused, in next-state-func mode": {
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
' CSDF-LANGUAGE go 2
@enduml
`,
			base:            "../../../examples/csdfparallel",
			wantExit:        1,
			wantStdoutEmpty: true,
			wantStderr:      "the diagram records no CSDF-POST-MODE, so it is in the post mode next-state-func",
		},
		"the language a CSDF-LANGUAGE line records is in the JSON": {
			args: []string{"-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.Eq($n', csdfbuiltin.Int(0))
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:       "../../../examples/csdfparallel",
			wantStdout: []string{`"language":{"name":"go","version":"2"}`},
		},
		"an author-written exists marker binds its name, given the glue": {
			args: []string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv), "-format", "json"},
			stdin: `@startuml
state "Idle" as idle
idle : n ; Count
[*] --> idle : csdfbuiltin.Exists("Count", ?k, csdfbuiltin.Eq($n', ?k))
' CSDF-LANGUAGE go 2
' CSDF-POST-MODE predicate
@enduml
`,
			base:       "../../../examples/csdfparallel",
			wantStdout: []string{`"language":{"name":"go","version":"2"}`, `"kind":"exists","type":"Count"`},
		},
		"the constructs of a promotion are markers, given the glue": {
			args:         []string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv)},
			file:         "../../../examples/csdfpromote/OPENCLOSE.puml",
			wantStdout:   []string{"' CSDF-LANGUAGE go 2\n", "csdfbuiltin.At(", "csdfbuiltin.Frame("},
			wantNoStdout: []string{"@at", "@update", "@frame", "@in(", "@notin", "@eq"},
		},
		"-template glosses the constructs the markers spell, given the glue": {
			args:       []string{"-evaluator-module", "csdfbmc.nl_glue ja", "-template", "../../../examples/csdfpromote/templates/ja.tmpl"},
			file:       "../../../examples/csdfpromote/MEMBERS.puml",
			wantStdout: []string{"' members[会員ID] は〈memActive〉 ∧ members' は members の 会員ID 以外を変えない", `{|$members の $会員ID 番目は<|memActive|>のいずれかの状態にある|}`},
		},
		"a warning is printed at its level": {
			args:       []string{"-evaluator-module", "csdfbmc.nl_glue ja"},
			file:       "../../../csdf/testdata/promote/MODES.puml",
			wantStderr: "info: reviews: frozen in degraded",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cmdFunc := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())
			spy := cli.SpyProcInout()
			spy.Stdin = strings.NewReader(c.stdin)
			args, env := withAGlue(t, c.args)
			spy.Env = env
			if c.base != "" {
				args = append(args, "-base", c.base)
			}
			if c.file != "" {
				args = append(args, c.file)
			}

			exitStatus := cmdFunc(args, spy.New(t.Context()))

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
// CSDF at path records, and the environment it runs in: csdfglue-go for
// go, in goGlueEnv, else the module of the
// language's reference glue, in none, skipping the test without python3.
func glueOfRecorded(t *testing.T, path string) ([]string, map[string]string) {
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
		return []string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv)}, goGlueEnv
	}
	module, ok := modules[language]
	if !ok {
		t.Fatalf("%s records the language %s, which no reference glue reads", path, language)
	}
	pythontest.Require(t)
	return []string{"-evaluator-module", module}, nil
}

// withAGlue is args naming the Go glue, in goGlueEnv,
// unless they name a glue, in none.
func withAGlue(t *testing.T, args []string) ([]string, map[string]string) {
	t.Helper()
	for _, a := range args {
		if strings.HasPrefix(a, "-evaluator") {
			return args, nil
		}
	}
	return append([]string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv)}, args...), goGlueEnv
}

// A clause the glue cannot write as one atom of its language, conjoining
// its constructs with an atom of another language, is refused with exit 2,
// naming the edge and the clause.
func TestNewMainFuncRefusesAClauseOfAnotherLanguageThanItsGlue(t *testing.T) {
	// Setup
	spy := cli.SpyProcInout()
	spy.Env = goGlueEnv

	// Execute
	exit := tools.NewCommandFunc(NewParseOptionsFunc(), NewMainFunc())([]string{"-evaluator", gluetest.GoGlueEvaluator(goGlueEnv), membersPath}, spy.New(t.Context()))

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
