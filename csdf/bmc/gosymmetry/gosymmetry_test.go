package gosymmetry_test

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"os/exec"
	"testing"

	"github.com/Kuniwak/puml-parallel/v11/csdf/bmc/gosymmetry"
)

// judged is what a reader of a language says of an expression: whether it
// tells the IDs apart, and how.
type judged struct {
	Found bool   `json:"found"`
	How   string `json:"how"`
}

// tellsApartCases are expressions written in Python and in Go that mean
// the same, with the names that range over the IDs a and b and the maps
// keyed by them, and the definitions they may call, a module of each
// language.
var tellsApartCases = map[string]struct {
	Python, Go         string
	Params, Maps       []string
	PythonDefs, GoDefs string
}{
	"comparing IDs":                      {Python: "i == j", Go: "Eq(i, j)", Params: []string{"i", "j"}},
	"ordering an ID":                     {Python: "i < j", Go: "Lt(i, j)", Params: []string{"i", "j"}},
	"ordering a count":                   {Python: "len(i) < j", Go: "Lt(Int(Len(i)), j)", Params: []string{"i"}},
	"naming an ID":                       {Python: "i == 'a'", Go: `Eq(i, Str("a"))`, Params: []string{"i"}},
	"a tuple listing every ID":           {Python: "i in ('a', 'b')", Go: `In(i, Tup(Str("a"), Str("b")))`, Params: []string{"i"}},
	"a set listing every ID":             {Python: "i in {'b', 'a'}", Go: `In(i, SetOf(Str("b"), Str("a")))`, Params: []string{"i"}},
	"a tuple listing some IDs":           {Python: "i in ('a',)", Go: `In(i, Tup(Str("a")))`, Params: []string{"i"}},
	"a call of every ID":                 {Python: "f('a', 'b')", Go: `F(Str("a"), Str("b"))`},
	"the length of a constant":           {Python: "(len('a'), len('b'))", Go: `Tup(Int(Len(Str("a"))), Int(Len(Str("b"))))`},
	"the least key of a map":             {Python: "min(m) == i", Go: "Eq(Min(Keys(m)), i)", Params: []string{"i"}, Maps: []string{"m"}},
	"sorting the IDs":                    {Python: "sorted(i)", Go: "Sorted(i, nil, false)", Params: []string{"i"}},
	"ordering what a map holds of an ID": {Python: "m[i].x < 3", Go: `Lt(Field(Index(m, i), "x"), Int(3))`, Params: []string{"i"}, Maps: []string{"m"}},
	"a function ordering what it reads":  {Python: "lambda i: i < 'c'", Go: `func(b glue.Binding) bool { return Lt(b["i"], Str("c")) }`, Params: []string{"i"}},
	"the least of what a definition counts of an ID": {
		Python: "min((r['n'], Spare(m, i) - sum(y['n'] for y in m.values()))) == 0",
		Go:     `Eq(Min(Tup(Field(r, "n"), Sub(Spare(m, i), Sum(Each(Values(m), func(y *value.Value) *value.Value { return Field(y, "n") }))))), Int(0))`,
		Params: []string{"i", "r"}, Maps: []string{"m"},
		PythonDefs: "def Spare(m, i):\n    return 3 - sum(r['n'] for r in m.values() if i in m)\n",
		GoDefs: `func Spare(m, i *value.Value) *value.Value {
	return Sub(Int(3), Sum(Each(Where(Values(m), func(r *value.Value) bool { return In(i, m) }), func(r *value.Value) *value.Value { return Field(r, "n") })))
}`,
	},
	"a definition reading the code of an ID": {
		Python: "Code(i) == 97", Go: "Eq(Code(i), Int(97))", Params: []string{"i"},
		PythonDefs: "def Code(i):\n    return ord(i)\n",
		GoDefs:     "func Code(i *value.Value) *value.Value {\n\treturn Int(int64(i.Str()[0]))\n}",
	},
	"the least of a recursion that counts": {
		Python: "min((Down(i, 2), 1)) == 0", Go: "Eq(Min(Tup(Down(i, Int(2)), Int(1))), Int(0))", Params: []string{"i"},
		PythonDefs: "def Down(i, n):\n    return 0 if n == 0 else Down(i, n - 1)\n",
		GoDefs:     "func Down(i, n *value.Value) *value.Value {\n\tif Eq(n, Int(0)) {\n\t\treturn Int(0)\n\t}\n\treturn Down(i, Sub(n, Int(1)))\n}",
	},
	"the least of a recursion that gives the ID back": {
		Python: "min((Back(i, 2), j)) == i", Go: "Eq(Min(Tup(Back(i, Int(2)), j)), i)", Params: []string{"i", "j"},
		PythonDefs: "def Back(i, n):\n    return i if n == 0 else Back(i, n - 1)\n",
		GoDefs:     "func Back(i, n *value.Value) *value.Value {\n\tif Eq(n, Int(0)) {\n\t\treturn i\n\t}\n\treturn Back(i, Sub(n, Int(1)))\n}",
	},
	"a function no one defines given an ID":   {Python: "Ext(i) == 3", Go: "Eq(Ext(i), Int(3))", Params: []string{"i"}},
	"a function no one defines given a count": {Python: "Ext(len(i)) == 3", Go: "Eq(Ext(Int(Len(i))), Int(3))", Params: []string{"i"}},
}

var groups = [][]string{{"a", "b"}}

// pythonJudges is what csdfbmc.formal.tells_apart says of each case.
func pythonJudges(t *testing.T) map[string]judged {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	in, err := json.Marshal(tellsApartCases)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-c", `
import ast, json, sys
from csdfbmc.formal import definitions, tells_apart
groups = [frozenset(g) for g in json.loads(sys.argv[1])]
out = {}
for name, c in json.load(sys.stdin).items():
    defs = definitions([ast.parse(c["PythonDefs"])])
    found = tells_apart(ast.parse(c["Python"]), set(c["Params"] or []), set(c["Maps"] or []), groups, defs)
    out[name] = {"found": found is not None, "how": "" if found is None else found[1]}
json.dump(out, sys.stdout)
`, `[["a", "b"]]`)
	cmd.Dir = "../../.."
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var judges map[string]judged
	if err := json.Unmarshal(out, &judges); err != nil {
		t.Fatal(err)
	}
	return judges
}

func setOf(names []string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out
}

func TestTellsApartJudgesGoAsCsdfbmcJudgesPython(t *testing.T) {
	want := pythonJudges(t)
	for name, tc := range tellsApartCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			expr, err := parser.ParseExpr(tc.Go)
			if err != nil {
				t.Fatal(err)
			}
			defs, err := parser.ParseFile(token.NewFileSet(), "defs.go", "package defs\n"+tc.GoDefs, 0)
			if err != nil {
				t.Fatal(err)
			}

			// Execute
			_, how, found := gosymmetry.TellsApart(expr, setOf(tc.Params), setOf(tc.Maps), groups, gosymmetry.DefsOf(defs))

			// Assert
			if got := (judged{Found: found, How: how}); got != want[name] {
				t.Errorf("Go judged %+v, Python %+v", got, want[name])
			}
		})
	}
}

func TestTellsApartJudgesTheNewCasesAsDecided(t *testing.T) {
	want := map[string]bool{
		"the least of what a definition counts of an ID":  false,
		"a definition reading the code of an ID":          true,
		"the least of a recursion that counts":            false,
		"the least of a recursion that gives the ID back": true,
		"a function no one defines given an ID":           true,
		"a function no one defines given a count":         false,
	}
	judges := pythonJudges(t)
	for name, found := range want {
		t.Run(name, func(t *testing.T) {
			// Assert
			if judges[name].Found != found {
				t.Errorf("judged %+v, want found %v", judges[name], found)
			}
		})
	}
}
