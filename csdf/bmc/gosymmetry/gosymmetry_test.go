package gosymmetry_test

import (
	"bytes"
	"encoding/json"
	"go/parser"
	"go/token"
	"os/exec"
	"slices"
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
// keyed by them, the fields that may hold one and those that may be one
// (every field of Fields when nil), the maps whose values may and those
// whose values are records, the params that may be an ID itself (every
// param when nil), and the definitions they may call, a module of each
// language. Whether they tell the IDs apart is compared; how names the
// expression as each language writes it.
var tellsApartCases = map[string]struct {
	Python, Go               string
	Params, Maps             []string
	Fields, ScalarFields     []string
	Valued, Records, Scalars []string
	PythonDefs, GoDefs       string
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
	"a function no one defines given a count": {Python: "Ext(len(i)) == 3", Go: "Eq(Ext(Int(Len(i))), Int(3))", Params: []string{"i"}, Scalars: []string{}},
	"ordering a field holding an ID": {
		Python: "r['o'] < s['o']", Go: `Lt(Field(r, "o"), Field(s, "o"))`, Params: []string{"r", "s"}, Scalars: []string{}, Fields: []string{"o"}},
	"ordering a field holding a number": {
		Python: "r['n'] < s['n']", Go: `Lt(Field(r, "n"), Field(s, "n"))`, Params: []string{"r", "s"}, Scalars: []string{}, Fields: []string{"o"}},
	"ordering a value of a map whose values hold an ID": {
		Python: "m[i] < m[j]", Go: "Lt(Index(m, i), Index(m, j))", Params: []string{"i", "j"}, Maps: []string{"m"}, Valued: []string{"m"}},
	"ordering a value of a map whose values hold none": {
		Python: "m[i] < m[j]", Go: "Lt(Index(m, i), Index(m, j))", Params: []string{"i", "j"}, Maps: []string{"m"}},
	"the length of a set of IDs":     {Python: "len(s) < 3", Go: "Lt(Int(Len(s)), Int(3))", Params: []string{"s"}, Scalars: []string{}},
	"the length of an ID":            {Python: "len(i) < 3", Go: "Lt(Int(Len(i)), Int(3))", Params: []string{"i"}},
	"an ID plus one":                 {Python: "i + 1 == j", Go: "Eq(Add(i, Int(1)), j)", Params: []string{"i", "j"}},
	"the union of sets of IDs":       {Python: "s | t == t", Go: "Eq(Union(s, t), t)", Params: []string{"s", "t"}, Scalars: []string{}},
	"an ID in an ID":                 {Python: "'x' in i", Go: `In(Str("x"), i)`, Params: []string{"i"}},
	"any of the letters of an ID":    {Python: "any(i)", Go: "Any(i, func(c *value.Value) bool { return Truthy(c) })", Params: []string{"i"}},
	"any of a set of IDs":            {Python: "any(s)", Go: "Any(s, func(c *value.Value) bool { return Truthy(c) })", Params: []string{"s"}, Scalars: []string{}},
	"iterating the letters of an ID": {Python: "any(c == 'x' for c in i)", Go: `Any(i, func(c *value.Value) bool { return Eq(c, Str("x")) })`, Params: []string{"i"}},
	"a key in a map a conditional chooses": {
		Python: "k in (m1 if c == 1 else m2 if c == 2 else m3)",
		Go: `In(k, Cond(Eq(c, Int(1)), func() *value.Value { return m1 }, func() *value.Value {
			return Cond(Eq(c, Int(2)), func() *value.Value { return m2 }, func() *value.Value { return m3 })
		}))`,
		Params: []string{"k"}, Maps: []string{"m1", "m2", "m3"}, Valued: []string{"m3"}, Records: []string{"m3"}, Fields: []string{}},
	"a key in an ID or a map a conditional chooses": {
		Python: "'x' in (i if c == 1 else m)",
		Go:     `In(Str("x"), Cond(Eq(c, Int(1)), func() *value.Value { return i }, func() *value.Value { return m }))`,
		Params: []string{"i"}, Maps: []string{"m"}, Fields: []string{}},
	"the state of an entry of a map keyed by IDs": {
		Python: "at(m[k], 's1', 's2')", Go: `at(Index(m, k), "s1", "s2")`, Params: []string{"k"}, Maps: []string{"m"}, Valued: []string{"m"}, Records: []string{"m"}, Fields: []string{}},
	"the state of an entry, by csdf/bmc/spec": {
		Python: "at(m[k], 's1')", Go: `At(Index(m, k), "s1")`, Params: []string{"k"}, Maps: []string{"m"}, Valued: []string{"m"}, Records: []string{"m"}, Fields: []string{}},
	"a key in a record holding an ID": {Python: "'id' in r", Go: `In(Str("id"), r)`, Params: []string{"r"}, Scalars: []string{}},
	"a key in a field holding IDs": {
		Python: "'id' in r['u']", Go: `In(Str("id"), Field(r, "u"))`, Params: []string{"r"}, Scalars: []string{}, Fields: []string{"u"}, ScalarFields: []string{}},
	"a key in a field that may be an ID": {
		Python: "'id' in r['u']", Go: `In(Str("id"), Field(r, "u"))`, Params: []string{"r"}, Scalars: []string{}, Fields: []string{"u"}},
	"a definition reading the records a map holds": {
		Python: "Done(m, k)", Go: "Truthy(Done(m, k))", Params: []string{"k"}, Maps: []string{"m"}, Valued: []string{"m"}, Records: []string{"m"},
		Fields: []string{"from", "unsigned", "t"}, ScalarFields: []string{"from"},
		PythonDefs: `def Done(m, k):
    for e in m.values():
        v = e
        if v['t']['use'] == 'cancel' and 'id' in v['unsigned']:
            return m[v['from']] == m[k]
    return False
`,
		GoDefs: `func Done(m, k *value.Value) *value.Value {
	for _, e := range Iter(Values(m)) {
		v := e
		if Eq(Field(Field(v, "t"), "use"), Str("cancel")) && In(Str("id"), Field(v, "unsigned")) {
			return Bool(Eq(Index(m, Field(v, "from")), Index(m, k)))
		}
	}
	return Bool(false)
}`,
	},
	"a definition reading the values of a map that may be IDs": {
		Python: "Done(m, k)", Go: "Truthy(Done(m, k))", Params: []string{"k"}, Maps: []string{"m"}, Valued: []string{"m"},
		Fields: []string{}, PythonDefs: "def Done(m, k):\n    return any('id' in e for e in m.values())\n",
		GoDefs: "func Done(m, k *value.Value) *value.Value {\n\treturn Bool(Any(Values(m), func(e *value.Value) bool { return In(Str(\"id\"), e) }))\n}",
	},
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
    params = set(c["Params"] or [])
    found = tells_apart(ast.parse(c["Python"]), params, set(c["Maps"] or []), groups, defs, fields=c["Fields"] or [],
                        valued=set(c["Valued"] or []), scalars=params if c["Scalars"] is None else set(c["Scalars"]),
                        scalar_fields=c["ScalarFields"], records=set(c["Records"] or []))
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
			h := gosymmetry.Holding{Kinds: map[string]gosymmetry.Kind{}, Fields: setOf(tc.Fields)}
			if tc.ScalarFields != nil {
				h.ScalarFields = setOf(tc.ScalarFields)
			}
			for _, m := range tc.Maps {
				h.Kinds[m] = gosymmetry.Map
			}
			for _, m := range tc.Valued {
				h.Kinds[m] = gosymmetry.Valued
			}
			for _, m := range tc.Records {
				h.Kinds[m] = gosymmetry.RecordValued
			}
			for _, p := range tc.Params {
				h.Kinds[p] = gosymmetry.Scalar
				if tc.Scalars != nil && !slices.Contains(tc.Scalars, p) {
					h.Kinds[p] = gosymmetry.Carry
				}
			}
			_, how, found := gosymmetry.TellsApart(expr, h, groups, gosymmetry.DefsOf(defs))

			// Assert
			if found != want[name].Found || found && (how == "" || want[name].How == "") {
				t.Errorf("Go judged %v (%q), Python %+v", found, how, want[name])
			}
		})
	}
}

func TestTellsApartJudgesTheNewCasesAsDecided(t *testing.T) {
	want := map[string]bool{
		"the least of what a definition counts of an ID":           false,
		"a definition reading the code of an ID":                   true,
		"the least of a recursion that counts":                     false,
		"the least of a recursion that gives the ID back":          true,
		"a function no one defines given an ID":                    true,
		"a function no one defines given a count":                  false,
		"ordering a field holding an ID":                           true,
		"ordering a field holding a number":                        false,
		"ordering a value of a map whose values hold an ID":        true,
		"ordering a value of a map whose values hold none":         false,
		"the length of a set of IDs":                               false,
		"the length of an ID":                                      true,
		"an ID plus one":                                           true,
		"the union of sets of IDs":                                 false,
		"an ID in an ID":                                           true,
		"iterating the letters of an ID":                           true,
		"any of the letters of an ID":                              true,
		"any of a set of IDs":                                      false,
		"a key in a record holding an ID":                          false,
		"the state of an entry of a map keyed by IDs":              false,
		"a key in a map a conditional chooses":                     false,
		"a key in an ID or a map a conditional chooses":            true,
		"the state of an entry, by csdf/bmc/spec":                  false,
		"a key in a field holding IDs":                             false,
		"a key in a field that may be an ID":                       true,
		"a definition reading the records a map holds":             false,
		"a definition reading the values of a map that may be IDs": true,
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

// functionCases are functions of the environment written in Python and in
// Go that mean the same, with what each argument holds, as
// csdfbmc.formal names it ("scalar", "carry", "map", "valued" or ""), the
// definitions they may call, and whether they tell the IDs apart. A Go
// function reads its arguments as args[i], a Python one by its
// parameters, so only whether they tell is compared.
var functionCases = map[string]struct {
	Python, Go         string
	Kinds              []string
	PythonDefs, GoDefs string
	Tells              bool
}{
	"counting a map": {
		Python: "lambda m: len(m) < 3", Go: "func(args ...*value.Value) bool { return Lt(Int(Len(args[0])), Int(3)) }", Kinds: []string{"map"}},
	"summing a field of the values of a map": {
		Python: "lambda m: sum(r['n'] for r in m.values()) < 3",
		Go:     `func(args ...*value.Value) bool { return Lt(Sum(Each(Values(args[0]), func(r *value.Value) *value.Value { return Field(r, "n") })), Int(3)) }`,
		Kinds:  []string{"map"}},
	"looking an ID up in a map": {
		Python: "lambda m, k: k in m", Go: "func(args ...*value.Value) bool { return In(args[1], args[0]) }", Kinds: []string{"map", "scalar"}},
	"ordering an ID": {
		Python: "lambda k: k < 'c'", Go: `func(args ...*value.Value) bool { return Lt(args[0], Str("c")) }`, Kinds: []string{"scalar"}, Tells: true},
	"ordering what holds no ID": {
		Python: "lambda n, k: n < 3", Go: "func(args ...*value.Value) bool { return Lt(args[0], Int(3)) }", Kinds: []string{"", "scalar"}},
	"calling a definition that reads the code of an ID": {
		Python: "lambda k: Code(k) == 97", Go: "func(args ...*value.Value) bool { return Eq(Code(args[0]), Int(97)) }", Kinds: []string{"scalar"},
		PythonDefs: "def Code(i):\n    return ord(i)\n", GoDefs: "func Code(i *value.Value) *value.Value {\n\treturn Int(int64(i.Str()[0]))\n}", Tells: true},
}

func TestFuncTellsApartJudgesGoAsCsdfbmcJudgesPython(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is not on the PATH")
	}
	in, err := json.Marshal(functionCases)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(python, "-E", "-s", "-B", "-c", `
import ast, json, sys
from csdfbmc.formal import definitions, function_tells_apart
out = {}
for name, c in json.load(sys.stdin).items():
    fn = ast.parse(c["Python"]).body[0].value
    how = function_tells_apart(fn, [k or None for k in c["Kinds"]], [frozenset(["a", "b"])], definitions([ast.parse(c["PythonDefs"])]), fields=[], scalar_fields=[])
    out[name] = how is not None
json.dump(out, sys.stdout)
`)
	cmd.Dir = "../../.."
	cmd.Stdin = bytes.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var pythonTells map[string]bool
	if err := json.Unmarshal(out, &pythonTells); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]gosymmetry.Kind{"": gosymmetry.None, "scalar": gosymmetry.Scalar, "carry": gosymmetry.Carry, "map": gosymmetry.Map, "valued": gosymmetry.Valued}
	for name, tc := range functionCases {
		t.Run(name, func(t *testing.T) {
			// Setup
			fn, err := parser.ParseExpr(tc.Go)
			if err != nil {
				t.Fatal(err)
			}
			defs, err := parser.ParseFile(token.NewFileSet(), "defs.go", "package defs\n"+tc.GoDefs, 0)
			if err != nil {
				t.Fatal(err)
			}
			ks := make([]gosymmetry.Kind, len(tc.Kinds))
			for i, k := range tc.Kinds {
				ks[i] = kinds[k]
			}

			// Execute
			how := gosymmetry.FuncTellsApart(fn, ks, map[string]bool{}, map[string]bool{}, groups, gosymmetry.DefsOf(defs))

			// Assert
			if (how != "") != tc.Tells || pythonTells[name] != tc.Tells {
				t.Errorf("Go judged %q, Python tells %v, want tells %v", how, pythonTells[name], tc.Tells)
			}
		})
	}
}
