package lint_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/core"
	"github.com/Kuniwak/puml-parallel/v14/csdf/coreio"
	"github.com/Kuniwak/puml-parallel/v14/csdf/lint"
	"github.com/google/go-cmp/cmp"
)

func TestDefaultRulesReportAPostThatLeavesAVariableFree(t *testing.T) {
	// Setup: an edge whose post never names n', which it then leaves free.
	source := strings.Join([]string{
		"@startuml",
		`state "s0" as s0`,
		"s0 : n ; Nat",
		`state "s1" as s1`,
		"s1 : n ; Nat",
		"[*] --> s0 : @eq(n', 0)",
		"s0 --> s1 : a",
		"@enduml",
		"",
	}, "\n")

	// Execute
	findings := lint.Run(lint.DefaultRules(core.AsWritten), step2Input("a.puml", []byte(source)))

	// Assert
	if !slices.ContainsFunc(findings, func(f lint.Finding) bool {
		return f.RuleID == "post-leaves-variable-free" && f.StartLine == 7
	}) {
		t.Errorf("want post-leaves-variable-free on line 7, got %+v", findings)
	}
}

func TestPostLeavesVariableFreeRule(t *testing.T) {
	type testCase struct {
		Source  string
		WantTSV string
	}

	header := "file\tstart_line\tend_line\trule\tseverity\tmessage\n"
	edgeFree := func(line, post, primed, plain, first, choice string) string {
		return "a.puml\t" + line + "\t" + line + "\tpost-leaves-variable-free\tHINT\tThe edge `s0` -> `s1` on `a` has the post `" + post + "`, which does not name " + primed + ", so after the step " + plain + " may be any value of its type. If it should not change, keep it in the post, such as `@eq(" + first + ", " + strings.TrimSuffix(first, "'") + ")`; if the choice is intended, say so by binding it, such as `" + choice + "`.\n"
	}
	startFree := func(line, post string) string {
		return "a.puml\t" + line + "\t" + line + "\tpost-leaves-variable-free\tHINT\tThe start edge to state `s0` has the post `" + post + "`, which does not name `n'`, so `n` may start as any value of its type. Give it a start value in the post, such as `@eq(n', …)`; if any start value is intended, say so by binding it, such as `@exists(x : Nat) (@eq(n', x))`.\n"
	}
	diagram := func(start string, lines ...string) string {
		return strings.Join(append(append([]string{
			"@startuml", `state "s0" as s0`, "s0 : n ; Nat", "s0 : m ; Nat", `state "s1" as s1`, "s1 : n ; Nat", "[*] --> s0" + start,
		}, lines...), "@enduml", ""), "\n")
	}
	mapDiagram := func(lines ...string) string {
		return strings.Join(append(append([]string{
			"@startuml", `state "s0" as s0`, "s0 : m ; K ⇸ V", "s0 : o ; K ⇸ V", `state "s1" as s1`, "s1 : m ; K ⇸ V", "s1 : o ; K ⇸ V", "[*] --> s0 : @empty(m') ∧ @empty(o')",
		}, lines...), "note as channels", "  channel put : K.V", "  channel drop : K", "end note", "@enduml", ""), "\n")
	}
	const started = " : @eq(n', 0) ∧ @eq(m', 0)"

	testCases := map[string]testCase{
		"an omitted post leaves the target's variable free (representative value)": {
			Source:  diagram(started, "s0 --> s1 : a"),
			WantTSV: header + edgeFree("8", "", "`n'`", "`n`", "n'", "@exists(x : Nat) (@eq(n', x))"),
		},
		"a post naming only the source's other variable leaves the target's free (representative value)": {
			Source:  diagram(started, "s0 --> s1 : a ; ; $m > 0"),
			WantTSV: header + edgeFree("8", "$m > 0", "`n'`", "`n`", "n'", "@exists(x : Nat) (@eq(n', x))"),
		},
		"a post that names none of several variables names them all (upper boundary value)": {
			Source:  diagram(started, "s0 --> s0 : a"),
			WantTSV: header + "a.puml\t8\t8\tpost-leaves-variable-free\tHINT\tThe edge `s0` -> `s0` on `a` has the post ``, which does not name `n'`, `m'`, so after the step `n`, `m` may be any value of its type. If it should not change, keep it in the post, such as `@eq(n', n)`; if the choice is intended, say so by binding it, such as `@exists(x : Nat) (@eq(n', x))`.\n",
		},
		"a start edge without a post leaves the start state's variable free (representative value)": {
			Source:  diagram(" : @eq(m', 0)"),
			WantTSV: header + startFree("7", "@eq(m', 0)"),
		},
		"@eq(v', v) keeps the variable (lower boundary value)": {
			Source:  diagram(started, "s0 --> s1 : a ; ; @eq(n', n)"),
			WantTSV: header,
		},
		"an atom reading v' constrains it (lower boundary value)": {
			Source:  diagram(started, "s0 --> s1 : a ; ; $n' = $n + 1"),
			WantTSV: header,
		},
		"an ∃ saying the choice is intended silences the rule (lower boundary value)": {
			Source:  diagram(started, "s0 --> s1 : a ; ; @exists(x : Nat) (@eq(n', x))"),
			WantTSV: header,
		},
		"the suggested ∃ binds a name apart from the edge's fields (upper boundary value)": {
			Source:  mapDiagram("s0 --> s1 : put?x?v ; ; @update(o', o, x, v)"),
			WantTSV: header + "a.puml\t9\t9\tpost-leaves-variable-free\tHINT\tThe edge `s0` -> `s1` on `put?x?v` has the post `@update(o', o, x, v)`, which does not name `m'`, so after the step `m` may be any value of its type. If it should not change, keep it in the post, such as `@eq(m', m)`; if the choice is intended, say so by binding it, such as `@exists(x2 : K ⇸ V) (@eq(m', x2))`.\n",
		},
		"a primed key or function argument names the variable (lower boundary value)": {
			Source:  diagram(started, "s0 --> s1 : a ; ; @eq(f(n'), 1)"),
			WantTSV: header,
		},
		"@update, @frame and @at name the map they write (lower boundary value)": {
			Source:  mapDiagram("s0 --> s1 : put?k?v ; ; @update(m', m, k, v) ∧ @frame(o', o)", "s1 --> s0 : drop?k ; ; @frame(m', m, k) ∧ @at(m'[k], shut) ∧ @eq(o', o)"),
			WantTSV: header,
		},
		"a frame of another map leaves the map free (upper boundary value)": {
			Source:  mapDiagram("s0 --> s1 : put?k?v ; ; @frame(o', m, k)"),
			WantTSV: header + "a.puml\t9\t9\tpost-leaves-variable-free\tHINT\tThe edge `s0` -> `s1` on `put?k?v` has the post `@frame(o', m, k)`, which does not name `m'`, so after the step `m` may be any value of its type. If it should not change, keep it in the post, such as `@eq(m', m)`; if the choice is intended, say so by binding it, such as `@exists(x : K ⇸ V) (@eq(m', x))`.\n",
		},
		"the suggested ∃ binds a name apart from the environment functions (upper boundary value)": {
			Source:  diagram(started, "s0 --> s1 : a ; @eq(m, x(m))"),
			WantTSV: header + edgeFree("8", "", "`n'`", "`n`", "n'", "@exists(x2 : Nat) (@eq(n', x2))"),
		},
		"a target without variables has nothing to leave free (lower boundary value)": {
			Source:  strings.Join([]string{"@startuml", `state "s0" as s0`, "[*] --> s0", "s0 --> s0 : a", "@enduml", ""}, "\n"),
			WantTSV: header,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := step2Input("a.puml", []byte(testCase.Source))
			if in.ParseErr != nil {
				t.Fatal(in.ParseErr)
			}

			// Execute
			findings := lint.Run([]lint.Rule{lint.PostLeavesVariableFreeRule{Spell: core.AsWritten}}, in)

			// Assert
			var sb strings.Builder
			if err := lint.WriteTSV(&sb, findings); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(testCase.WantTSV, sb.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestPostLeavesVariableFreeRuleReportsAPostItCannotPrintAsAnError(t *testing.T) {
	// Setup: a post with a variable bound by no ∃, which no reader produces
	// and Print refuses.
	in := &lint.Input{File: "a.puml", Diagram: &core.Diagram{
		States: []string{"s0"},
		Vars:   map[string][]string{"s0": {"n"}},
		Init:   "s0",
		InitPost: clause.And{Conjuncts: []clause.Formula{
			clause.Builtin{Op: clause.OpEq, Args: []clause.Term{clause.Free{Name: "m", Primed: true}, clause.Bound{Index: 0}}},
		}},
		InitLine: 3,
	}}

	// Execute
	findings := lint.PostLeavesVariableFreeRule{Spell: core.AsWritten}.Check(in)

	// Assert
	if len(findings) != 1 || findings[0].Severity != lint.SeverityError || findings[0].StartLine != 3 {
		t.Fatalf("want one ERROR on line 3, got %+v", findings)
	}
	if !strings.Contains(findings[0].Message, "the index 0 is under 0 binders") {
		t.Errorf("want the reason Print gave, got %q", findings[0].Message)
	}
}

func TestPostLeavesVariableFreeRuleSuggestsAPostTheReaderAcceptsAndTheRuleKeepsSilentOn(t *testing.T) {
	// Setup: an edge leaving n free, whose event receives x and whose guard
	// applies x2, so the suggestion must bind neither.
	source := func(post string) string {
		return strings.Join([]string{
			"@startuml", `state "s0" as s0`, "s0 : n ; Nat", "[*] --> s0 : @eq(n', 0)",
			"s0 --> s0 : c?x ; @eq(x, x2(n)) ; " + post,
			"note as channels", "  channel c : Nat", "end note", "@enduml", "",
		}, "\n")
	}
	findings := lint.Run([]lint.Rule{lint.PostLeavesVariableFreeRule{Spell: core.AsWritten}}, step2Input("a.puml", []byte(source(""))))
	if len(findings) != 1 {
		t.Fatalf("want one finding, got %+v", findings)
	}
	_, suggested, ok := strings.Cut(findings[0].Message, "say so by binding it, such as `")
	if !ok {
		t.Fatalf("no suggestion in %q", findings[0].Message)
	}
	suggested = strings.TrimSuffix(suggested, "`.")

	// Execute
	in := step2Input("a.puml", []byte(source(suggested)))

	// Assert
	if in.ParseErr != nil {
		t.Fatalf("the suggestion %q is refused: %v", suggested, in.ParseErr)
	}
	if got := lint.Run([]lint.Rule{lint.PostLeavesVariableFreeRule{Spell: core.AsWritten}}, in); len(got) != 0 {
		t.Errorf("the suggestion %q still gets %+v", suggested, got)
	}
}

func TestPostLeavesVariableFreeRuleUnderNextStateFunc(t *testing.T) {
	type testCase struct {
		Source  string
		WantTSV string
	}

	header := "file\tstart_line\tend_line\trule\tseverity\tmessage\n"
	diagram := func(start string, lines ...string) string {
		return strings.Join(append(append([]string{
			"@startuml", "' CSDF-POST-MODE next-state-func", `state "s0" as s0`, "s0 : n ; Nat", `state "s1" as s1`, "[*] --> s0" + start,
		}, lines...), "@enduml", ""), "\n")
	}

	testCases := map[string]testCase{
		"a next-state function gives every variable after the step, naming none of them primed (representative value)": {
			Source:  diagram(" : Init", "s0 --> s0 : a ; ; Inc"),
			WantTSV: header,
		},
		"an edge naming no next-state function gives its target no state (representative value)": {
			Source:  diagram(" : Init", "s0 --> s0 : a"),
			WantTSV: header + "a.puml\t7\t7\tpost-leaves-variable-free\tERROR\tThe edge `s0` -> `s0` on `a` names no next-state function, so it gives no value to `n` after the step: in the post mode next-state-func a post keeps nothing by default (docs/NEXT_STATE_FUNCTIONS.md). Name the function that returns the states after the step in the post.\n",
		},
		"a start edge naming no next-state function gives the start state no state (representative value)": {
			Source:  diagram(""),
			WantTSV: header + "a.puml\t6\t6\tpost-leaves-variable-free\tERROR\tThe start edge to state `s0` names no next-state function, so it gives no value to `n` at the start: in the post mode next-state-func a post keeps nothing by default (docs/NEXT_STATE_FUNCTIONS.md). Name the function that returns the start states in the post.\n",
		},
		"an edge to a state without variables needs no next-state function (lower boundary value)": {
			Source:  diagram(" : Init", "s0 --> s1 : a"),
			WantTSV: header,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			in := mustInput(t, "a.puml", []byte(testCase.Source), coreio.NoLift)

			// Execute
			findings := lint.Run([]lint.Rule{lint.PostLeavesVariableFreeRule{Spell: core.AsWritten}}, in)

			// Assert
			var sb strings.Builder
			if err := lint.WriteTSV(&sb, findings); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(testCase.WantTSV, sb.String()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestPostLeavesVariableFreeRuleQuotesAPostAsItsSpellWritesIt(t *testing.T) {
	// Setup: a post of the Go glue saying m takes any value, which the
	// tools' own syntax cannot print, leaving n free.
	in := mustInput(t, "a.puml", []byte(strings.Join([]string{
		"@startuml", "' CSDF-LANGUAGE go 2", `state "s0" as s0`, "s0 : n ; Nat", "s0 : m ; Nat",
		"[*] --> s0 : csdfbuiltin.Eq($n', csdfbuiltin.Int(0)) ∧ csdfbuiltin.Eq($m', csdfbuiltin.Int(0))",
		`s0 --> s0 : a ; ; csdfbuiltin.AnyValue($m', "Nat")`, "@enduml", "",
	}, "\n")), coreio.NoLift)

	// Execute
	findings := lint.PostLeavesVariableFreeRule{Spell: goSpell}.Check(in)

	// Assert
	want := "has the post `csdfbuiltin.AnyValue($m', \"Nat\")`, which does not name `n'`"
	if len(findings) != 1 || findings[0].Severity != lint.SeverityHint || !strings.Contains(findings[0].Message, want) {
		t.Errorf("want one HINT holding %q, got %+v", want, findings)
	}
}
