package gosymmetry_test

import (
	"bytes"
	"encoding/json"
	"go/parser"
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
// keyed by them.
var tellsApartCases = map[string]struct {
	Python, Go   string
	Params, Maps []string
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
from csdfbmc.formal import tells_apart
groups = [frozenset(g) for g in json.loads(sys.argv[1])]
out = {}
for name, c in json.load(sys.stdin).items():
    found = tells_apart(ast.parse(c["Python"]), set(c["Params"] or []), set(c["Maps"] or []), groups)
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

			// Execute
			_, how, found := gosymmetry.TellsApart(expr, setOf(tc.Params), setOf(tc.Maps), groups)

			// Assert
			if got := (judged{Found: found, How: how}); got != want[name] {
				t.Errorf("Go judged %+v, Python %+v", got, want[name])
			}
		})
	}
}
