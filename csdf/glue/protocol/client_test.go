package protocol_test

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	bmcgluetest "github.com/Kuniwak/puml-parallel/v14/csdf/bmc/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/bmc/value"
	"github.com/Kuniwak/puml-parallel/v14/csdf/clause"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/gluetest"
	"github.com/Kuniwak/puml-parallel/v14/csdf/glue/protocol"
	"github.com/Kuniwak/puml-parallel/v14/internal/step2test"
	"github.com/google/go-cmp/cmp"
)

func wire(t *testing.T, source string) clause.AtomWire {
	t.Helper()
	f, err := step2test.Clause(source)
	if err != nil {
		t.Fatal(err)
	}
	w, _, err := clause.Wire(f.Conjuncts[0].(clause.Atom))
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestLintAsksTheGlueWhetherAnAtomIsOfItsLanguage(t *testing.T) {
	type testCase struct {
		Atom    string
		Role    string
		WantWhy string
	}
	testCases := map[string]testCase{
		"a guard of the language": {Atom: "$n > 0", Role: "guard", WantWhy: ""},
		"a post of the language":  {Atom: "$n' == $n + 1", Role: "post", WantWhy: ""},
		"an undefined name":       {Atom: "$n > LIMIT", Role: "guard", WantWhy: "LIMIT is neither a builtin nor a definition"},
		"a post of another shape": {Atom: "$n' > 0", Role: "post", WantWhy: "a post atom of this glue is"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.PythonGlue(t))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			why, err := c.Lint(wire(t, tc.Atom), tc.Role)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if tc.WantWhy == "" && why != "" || !strings.Contains(why, tc.WantWhy) {
				t.Errorf("want why holding %q, got %q", tc.WantWhy, why)
			}
		})
	}
}

func TestDefineAsksTheGlueForTheDefinitionOfAConstant(t *testing.T) {
	text := func(s string) *string { return &s }
	type testCase struct {
		Request protocol.DefineRequest
		Want    *string
		WantErr string
	}
	testCases := map[string]testCase{
		"an atom": {
			Request: protocol.DefineRequest{Target: "isabelle", Atom: &clause.AtomWire{Text: []string{"", " > ", ""}, Holes: []int{1, 0}, Primed: []bool{false, false}}, Name: "atom_gt", Params: []string{"p1", "p2"}},
			Want:    text("p2 > p1"),
		},
		"a type":           {Request: protocol.DefineRequest{Target: "isabelle", Type: "Nat", Name: "type_Nat", Params: []string{"p1"}}, Want: text("True")},
		"a function kept":  {Request: protocol.DefineRequest{Target: "isabelle", Function: "next", Name: "fn_next", Params: []string{"p1"}}, Want: nil},
		"no target":        {Request: protocol.DefineRequest{Type: "Nat", Name: "type_Nat", Params: []string{"p1"}}, Want: text("True")},
		"another language": {Request: protocol.DefineRequest{Target: "lean", Type: "Nat", Name: "type_Nat", Params: []string{"p1"}}, WantErr: "not lean"},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.StartCommandLine(gluetest.ProofGlue(t, "isabelle"), io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			got, err := c.Define(tc.Request)

			// Assert
			if tc.WantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.WantErr) {
					t.Fatalf("want an error holding %q, got %v", tc.WantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSupportsSaysWhatTheHelloListed(t *testing.T) {
	// Setup
	c, err := protocol.Start(bmcgluetest.PythonGlue(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute, Assert
	if !c.Supports("lint") || c.Supports("beyond") {
		t.Errorf("want lint supported and beyond not")
	}
}

func TestProvidesSaysTheServicesTheHelloListed(t *testing.T) {
	type testCase struct {
		Line string
		Want map[string]bool
	}
	testCases := map[string]testCase{
		"no provides is evaluation": {
			Line: `sh -c 'read line; echo "{\"language\": \"fake\", \"protocol\": 3}"; cat > /dev/null'`,
			Want: map[string]bool{"evaluation": true, "proof": false},
		},
		"a proof glue": {
			Line: gluetest.ProofGlue(t, "lean"),
			Want: map[string]bool{"evaluation": false, "proof": true},
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.StartCommandLine(tc.Line, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute, Assert
			for service, want := range tc.Want {
				if got := c.Provides(service); got != want {
					t.Errorf("Provides(%q) = %v, want %v", service, got, want)
				}
			}
		})
	}
}

func TestSplitCommandReadsWordsAsAShellDoes(t *testing.T) {
	type testCase struct {
		Line string
		Want []string
	}
	testCases := map[string]testCase{
		"words":                       {Line: "python3 -m csdfbmc.python_glue", Want: []string{"python3", "-m", "csdfbmc.python_glue"}},
		"single quotes":               {Line: "glue 'a b.py'", Want: []string{"glue", "a b.py"}},
		"double quotes":               {Line: `glue "a \"b\".py"`, Want: []string{"glue", `a "b".py`}},
		"a backslash":                 {Line: `glue a\ b.py`, Want: []string{"glue", "a b.py"}},
		"a carriage return":           {Line: "glue\r\na.py\r", Want: []string{"glue", "a.py"}},
		"an empty word":               {Line: `glue ''`, Want: []string{"glue", ""}},
		"runs of blanks":              {Line: "  plantuml \t -pipe  ", Want: []string{"plantuml", "-pipe"}},
		"quotes inside a word":        {Line: `-D"x y"z`, Want: []string{"-Dx yz"}},
		"escapes":                     {Line: `a\ b "c\"d" e\\f`, Want: []string{"a b", `c"d`, `e\f`}},
		"a double-quoted path":        {Line: `java -jar "my dir/plantuml.jar"`, Want: []string{"java", "-jar", "my dir/plantuml.jar"}},
		"a single-quoted path":        {Line: `java -jar 'a "b" c.jar'`, Want: []string{"java", "-jar", `a "b" c.jar`}},
		"an empty double-quoted word": {Line: `a ""`, Want: []string{"a", ""}},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := protocol.SplitCommand(tc.Line)

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tc.Want, got); diff != "" {
				t.Errorf("words mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSplitCommandRefusesWhatAShellCannotRead(t *testing.T) {
	testCases := map[string]string{
		"an unclosed single quote": `glue 'a`,
		"an unclosed double quote": `glue "a`,
		"a trailing backslash":     `glue a\`,
	}
	for name, line := range testCases {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := protocol.SplitCommand(line)

			// Assert
			if err == nil {
				t.Errorf("want an error for %q", line)
			}
		})
	}
}

// lintHello is the hello of a fake glue supporting lint.
const lintHello = `{"language": "fake", "protocol": 3, "supports": ["lint"]}`

func TestLintRefusesAnAnswerItCannotTrust(t *testing.T) {
	testCases := map[string]string{
		"ok false without why": `read line; echo '{"ok": false}'; cat > /dev/null`,
		"ok false, why empty":  `read line; echo '{"ok": false, "why": ""}'; cat > /dev/null`,
		"neither ok nor error": `read line; echo '{}'; cat > /dev/null`,
		"an error":             `read line; echo '{"error": "boom"}'; cat > /dev/null`,
		"no answer":            `exit 0`,
	}
	for name, script := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.FakeThen(lintHello, script))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			_, err = c.Lint(clause.AtomWire{Text: []string{"x"}, Holes: []int{}, Primed: []bool{}}, "guard")

			// Assert
			if err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestLintFunctionAsksTheGlueByTheLintFunctionRequest(t *testing.T) {
	testCases := map[string]struct {
		script  string
		wantWhy string
		wantErr bool
	}{
		"a post the glue reads (representative value)": {
			script: `read line; case "$line" in *'"op":"lint_function","role":"post"'*) echo '{"ok": true}';; *) echo '{"error": "another request"}';; esac; cat > /dev/null`,
		},
		"a post the glue does not read (representative value)": {
			script:  `read line; case "$line" in *'"op":"lint_function","role":"post"'*) echo '{"ok": false, "why": "Dec is not defined"}';; *) echo '{"error": "another request"}';; esac; cat > /dev/null`,
			wantWhy: "Dec is not defined",
		},
		"ok false without why (lower boundary value)": {
			script:  `read line; echo '{"ok": false}'; cat > /dev/null`,
			wantErr: true,
		},
		"an error (lower boundary value)": {
			script:  `read line; echo '{"error": "boom"}'; cat > /dev/null`,
			wantErr: true,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.FakeThen(lintHello, tc.script))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			why, err := c.LintFunction(clause.AtomWire{Text: []string{"Dec"}, Holes: []int{}, Primed: []bool{}}, "post")

			// Assert
			if (err != nil) != tc.wantErr {
				t.Fatalf("want an error %v, got %v", tc.wantErr, err)
			}
			if why != tc.wantWhy {
				t.Errorf("want why %q, got %q", tc.wantWhy, why)
			}
		})
	}
}

func TestLintSaysTheGlueEndedWithoutAnsweringWhenItStopsReadingFirst(t *testing.T) {
	// Setup: the glue closes its input before it answers the hello, so the
	// lint request after the hello cannot be written.
	c, err := protocol.Start(exec.Command("sh", "-c", `read line; exec <&-; echo '{"language": "fake", "protocol": 3, "supports": ["lint"]}'`))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	_, err = c.Lint(clause.AtomWire{Text: []string{"x"}, Holes: []int{}, Primed: []bool{}}, "guard")

	// Assert
	if err == nil || !strings.Contains(err.Error(), "the glue ended without answering") {
		t.Errorf("want the glue said to have ended without answering, got %v", err)
	}
}

func TestCloseReadsWhatTheGlueStillWritesAndSaysHowItEnded(t *testing.T) {
	type testCase struct {
		Script  string
		WantErr bool
	}
	testCases := map[string]testCase{
		"a glue writing more than a pipe holds after its input ends": {Script: `cat > /dev/null; head -c 1000000 /dev/zero`, WantErr: false},
		"a glue that fails": {Script: `cat > /dev/null; exit 3`, WantErr: true},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(bmcgluetest.FakeThen(lintHello, tc.Script))
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			done := make(chan error, 1)
			go func() { done <- c.Close() }()

			// Assert
			select {
			case err := <-done:
				if (err != nil) != tc.WantErr {
					t.Errorf("want an error %v, got %v", tc.WantErr, err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("Close did not return")
			}
		})
	}
}

func TestGuardAsksTheGlueWhetherAnAtomHoldsOfEachListOfValues(t *testing.T) {
	// Setup
	c, err := protocol.Start(bmcgluetest.PythonGlue(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.Guard(wire(t, "$n > 0"), [][]*value.Value{{value.Int(1)}, {value.Int(0)}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]bool{true, false}, got); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestPostAsksTheGlueForTheValuesAfterTheStepOfEachListOfValues(t *testing.T) {
	// Setup
	c, err := protocol.Start(bmcgluetest.PythonGlue(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.Post(wire(t, "$n' == $n + 1"), [][]*value.Value{{value.Int(1)}, {value.Int(5)}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := [][][]*value.Value{{{value.Int(2)}}, {{value.Int(6)}}}
	if d := cmp.Diff(want, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

func TestInputsAsksTheGlueForTheValuationsAnInputFunctionReturnsOfEachListOfValues(t *testing.T) {
	// Setup
	defs := filepath.Join(t.TempDir(), "defs.py")
	if err := os.WriteFile(defs, []byte("def Jobs(n):\n    return [(n + 1, 'a'), (n + 2, 'b')]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := bmcgluetest.PythonGlue(t)
	cmd.Args = append(cmd.Args, defs)
	c, err := protocol.Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.Inputs("Jobs", [][]*value.Value{{value.Int(1)}, {value.Int(5)}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	want := [][][]*value.Value{
		{{value.Int(2), value.String("a")}, {value.Int(3), value.String("b")}},
		{{value.Int(6), value.String("a")}, {value.Int(7), value.String("b")}},
	}
	if d := cmp.Diff(want, got, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("(-want +got):\n%s", d)
	}
}

// checksServe is csdfbmc.serve answering the requests about the checks
// module checks, a path from the repository root, alone.
func checksServe(t testing.TB, checks string) *exec.Cmd {
	t.Helper()
	return bmcgluetest.Python(t, "csdfbmc.serve", "--checks", checks)
}

func TestChecksGivesTheTypesGhostsInvariantsAndEnvironmentOfTheChecksModule(t *testing.T) {
	// Setup
	c, err := protocol.Start(checksServe(t, "examples/csdfirbmc/printer_retry_formal_checks.py"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.Checks()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	refill := []*value.Value{value.Int(1), value.Int(2)}
	if d := cmp.Diff(refill, *got.Types["RefillSize"].Domain.Values, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("RefillSize (-want +got):\n%s", d)
	}
	if len(got.Ghosts) != 4 || got.Ghosts[0].Name != "総補充" || !value.Equal(got.Ghosts[0].Initial, value.Int(0)) {
		t.Errorf("want 4 ghosts, 総補充 first from 0, got %+v", got.Ghosts)
	}
	if d := cmp.Diff([]string{"総補充", "補充数"}, *got.Ghosts[0].Updates["補充"]); d != "" {
		t.Errorf("the update of 総補充 on 補充 reads (-want +got):\n%s", d)
	}
	if len(got.Invariants) != 3 || !slices.Equal(*got.Invariants[2].Reads, []string{"印刷枚数"}) {
		t.Errorf("want 3 invariants, the last reading 印刷枚数, got %+v", got.Invariants)
	}
}

func TestGhostsAndInvariantsAskTheChecksModuleOfEachBinding(t *testing.T) {
	// Setup
	c, err := protocol.Start(checksServe(t, "examples/csdfirbmc/printer_retry_formal_checks.py"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	zero := value.Int(0)
	ghosts := map[string]*value.Value{"総補充": zero, "総印刷": zero, "総損紙": zero, "回収済み損紙": zero}
	step := map[string]*value.Value{"補充数": value.Int(2), "用紙": value.Int(4)}
	for k, v := range ghosts {
		step[k] = v
	}
	state := map[string]*value.Value{"用紙": value.Int(5), "未回収損紙": zero}
	for k, v := range ghosts {
		state[k] = v
	}

	// Execute
	after, err := c.Ghosts("補充", []protocol.Binding{step})
	if err != nil {
		t.Fatal(err)
	}
	broken, err := c.Invariants([]protocol.Binding{state})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([][]*value.Value{{value.Int(2), zero, zero, zero}}, after, cmp.Comparer(value.Equal)); d != "" {
		t.Errorf("ghosts (-want +got):\n%s", d)
	}
	if len(broken) != 1 || len(broken[0]) != 2 {
		t.Errorf("want the two invariants on 用紙 broken, got %v", broken)
	}
}

func TestDecideAndApplyAskWhatEnvironmentGivesEachFunction(t *testing.T) {
	// Setup
	checks := filepath.Join(t.TempDir(), "checks.py")
	source := "TYPES = {}\nENVIRONMENT = {\"$_0 is big\": lambda n: n > 1, \"open\": True, \"double\": lambda n: 2 * n}\n"
	if err := os.WriteFile(checks, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := protocol.Start(checksServe(t, checks))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	big, err := c.Decide("$_0 is big", [][]*value.Value{{value.Int(1)}, {value.Int(2)}})
	if err != nil {
		t.Fatal(err)
	}
	open, err := c.Decide("open", [][]*value.Value{{}})
	if err != nil {
		t.Fatal(err)
	}
	doubled, err := c.Apply("double", [][]*value.Value{{value.Int(3)}})

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if len(big) != 2 || big[0] == nil || *big[0] || big[1] == nil || !*big[1] {
		t.Errorf("want false and true, got %v", big)
	}
	if len(open) != 1 || open[0] == nil || !*open[0] {
		t.Errorf("want true, got %v", open)
	}
	if len(doubled) != 1 || !value.Equal(doubled[0], value.Int(6)) {
		t.Errorf("want 6, got %v", doubled)
	}
}

func TestSymmetricAsksTheGlueWhetherAnAtomTellsTheIDsApart(t *testing.T) {
	type testCase struct {
		Glue    func(t testing.TB) *exec.Cmd
		Atom    string
		WantWhy string
		WantErr string
	}
	testCases := map[string]testCase{
		"an atom comparing IDs":  {Glue: bmcgluetest.PythonGlue, Atom: "$i == $j"},
		"an atom ordering an ID": {Glue: bmcgluetest.PythonGlue, Atom: "$i < $j", WantWhy: "argument 0 is ordered by argument 0 < argument 1; argument 0 may be an ID, as nothing says not, so the IDs are not interchangeable"},
		"a glue that does not answer symmetric": {Glue: func(t testing.TB) *exec.Cmd { return checksServe(t, "examples/csdfirbmc/attempts/checks.py") },
			Atom: "$i == $j", WantErr: "protocol.Client.Symmetric: the glue, which names no language, does not answer symmetric"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			c, err := protocol.Start(tc.Glue(t))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			why, err := c.Symmetric(wire(t, tc.Atom), []int{0, 1}, []int{}, protocol.Holding[int]{}, [][]string{{"a", "b"}})

			// Assert
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if why != tc.WantWhy || gotErr != tc.WantErr {
				t.Errorf("got (%q, %q), want (%q, %q)", why, gotErr, tc.WantWhy, tc.WantErr)
			}
		})
	}
}

func TestModuleSymmetricAsksTheChecksModuleWhetherItTellsTheIDsApart(t *testing.T) {
	type testCase struct {
		Source  string
		WantWhy string // after the path of the module
	}
	testCases := map[string]testCase{
		"a module counting IDs":   {Source: "TYPES = {\"ID\": [\"a\", \"b\"]}\nSYMMETRIC = [\"ID\"]\nINVARIANTS = {\"few\": lambda ids: len(ids) < 2}\n"},
		"a module ordering an ID": {Source: "TYPES = {\"ID\": [\"a\", \"b\"]}\nSYMMETRIC = [\"ID\"]\nINVARIANTS = {\"low\": lambda ids: ids < 'c'}\n", WantWhy: ":3: ids is ordered by ids < 'c'; ids may hold an ID, so the IDs are not interchangeable"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			checks := filepath.Join(t.TempDir(), "checks.py")
			if err := os.WriteFile(checks, []byte(tc.Source), 0o644); err != nil {
				t.Fatal(err)
			}
			c, err := protocol.Start(checksServe(t, checks))
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			// Execute
			why, err := c.ModuleSymmetric([]string{"ids"}, []string{}, protocol.Holding[string]{Scalars: []string{}}, [][]string{{"a", "b"}})

			// Assert
			if err != nil {
				t.Fatal(err)
			}
			want := ""
			if tc.WantWhy != "" {
				want = checks + tc.WantWhy
			}
			if why != want {
				t.Errorf("got %q, want %q", why, want)
			}
		})
	}
}

func TestDefsAsksTheGlueForTheFilesOfItsDEFS(t *testing.T) {
	// Setup
	c, err := protocol.StartCommandLine(gluetest.ProofGlue(t, "isabelle"), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	// Execute
	got, err := c.Defs()

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(gluetest.Defs("isabelle"), got); diff != "" {
		t.Error(diff)
	}
}

func TestABindingReadsBackAsWritten(t *testing.T) {
	cases := map[string]protocol.Binding{
		"no names":        {},
		"names of values": {"n": value.Int(1), "s": value.Set(value.Bool(true))},
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			// Setup
			text, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			var got protocol.Binding

			// Execute
			err = json.Unmarshal(text, &got)

			// Assert
			if err != nil {
				t.Fatalf("json.Unmarshal(%s): %v", text, err)
			}
			if !maps.EqualFunc(got, b, value.Equal) {
				t.Errorf("json.Unmarshal(%s) = %v; want %v", text, got, b)
			}
		})
	}
}
